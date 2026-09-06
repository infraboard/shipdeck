package api

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/infraboard/shipdeck/server/flow/task"
	tasklog "github.com/infraboard/shipdeck/server/flow/task_log"
	"github.com/infraboard/shipdeck/server/flow/task_log/watch"
	"github.com/infraboard/shipdeck/server/mcenter/token"
	"github.com/infraboard/shipdeck/server/pkg/sseutil"

	"github.com/emicklei/go-restful/v3"
	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/http/request"
	"github.com/infraboard/mcube/v2/http/restful/response"
)

const (
	taskLogSSERefresh   = 2 * time.Second
	taskLogSSEHeartbeat = 25 * time.Second
	taskLogSnapshotSize = 500
)

type taskLogSnapshot struct {
	Items      []*tasklog.TaskLog `json:"items" description:"列表项"`
	Total      int64              `json:"total" description:"总数"`
	UploadDone bool               `json:"upload_done"`
}

type logCursor struct {
	time     time.Time
	sequence int64
	seen     map[string]struct{}
}

func namespaceFromToken(r *restful.Request) string {
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		return tk.CurrentNamespace()
	}
	return ""
}

func (h *TaskLogRestfulApiHandler) StreamTaskLogEvents(r *restful.Request, w *restful.Response) {
	flusher, ok := w.ResponseWriter.(http.Flusher)
	if !ok {
		response.Failed(w, exception.NewInternalServerError("streaming not supported"))
		return
	}

	taskID := r.PathParameter("task_id")
	ctx := r.Request.Context()
	ns := namespaceFromToken(r)

	tk, err := task.GetService().DescribeTask(ctx, describeTaskReq(taskID, ns))
	if err != nil {
		response.Failed(w, err)
		return
	}

	resp := w.ResponseWriter
	sseutil.SetupHeaders(resp)

	cursor, uploadDone, err := h.pushTaskLogSnapshot(ctx, resp, flusher, taskID, tk)
	if err != nil {
		return
	}
	if uploadDone || !shouldStreamTaskLogs(tk) {
		_ = sseutil.WriteJSON(resp, flusher, "done", map[string]string{"task_id": taskID})
		return
	}

	sub := watch.GetHub().Subscribe(taskID)
	defer watch.GetHub().Unsubscribe(taskID, sub)

	refresh := time.NewTicker(taskLogSSERefresh)
	defer refresh.Stop()
	heartbeat := time.NewTicker(taskLogSSEHeartbeat)
	defer heartbeat.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case ev := <-sub:
			if ev.Done {
				_ = h.flushIncremental(ctx, resp, flusher, taskID, &cursor)
				_ = sseutil.WriteJSON(resp, flusher, "done", map[string]string{"task_id": taskID})
				return
			}
			if ev.Log != nil && ev.Log.TaskId == taskID {
				if cursor.mark(ev.Log) {
					_ = sseutil.WriteJSON(resp, flusher, "append", ev.Log)
				}
			}
		case <-refresh.C:
			tk, err = task.GetService().DescribeTask(ctx, describeTaskReq(taskID, ns))
			if err != nil {
				return
			}
			if err := h.flushIncremental(ctx, resp, flusher, taskID, &cursor); err != nil {
				return
			}
			if tk.LogUploadDoneAt != nil || !shouldStreamTaskLogs(tk) {
				_ = sseutil.WriteJSON(resp, flusher, "done", map[string]string{"task_id": taskID})
				return
			}
		case <-heartbeat.C:
			if err := sseutil.WriteHeartbeat(resp, flusher); err != nil {
				return
			}
		}
	}
}

func describeTaskReq(taskID, ns string) *task.DescribeTaskRequest {
	req := task.NewDescribeTaskRequest(taskID)
	req.Namespace = ns
	return req
}

func shouldStreamTaskLogs(t *task.Task) bool {
	if t == nil {
		return false
	}
	if t.LogUploadDoneAt != nil {
		return false
	}
	switch t.Status {
	case task.STATUS_PENDDING, task.STATUS_QUEUED, task.STATUS_SCHEDULING, task.STATUS_DISPATCHED, task.STATUS_RUNNING:
		return true
	default:
		return t.LogUploadDoneAt == nil
	}
}

func (h *TaskLogRestfulApiHandler) pushTaskLogSnapshot(ctx context.Context, w http.ResponseWriter, flusher http.Flusher, taskID string, tk *task.Task) (logCursor, bool, error) {
	req := tasklog.NewQueryTaskLogRequest(taskID)
	req.PageRequest = *request.NewDefaultPageRequest()
	req.PageSize = taskLogSnapshotSize
	req.PageNumber = 1

	set, err := h.svc.QueryTaskLog(ctx, req)
	if err != nil {
		return logCursor{}, false, err
	}

	cursor := newLogCursor()
	for _, item := range set.Items {
		cursor.mark(item)
	}

	uploadDone := tk != nil && tk.LogUploadDoneAt != nil
	payload := taskLogSnapshot{
		Items:      set.Items,
		Total:      set.Total,
		UploadDone: uploadDone,
	}
	if err := sseutil.WriteJSON(w, flusher, "snapshot", payload); err != nil {
		return cursor, uploadDone, err
	}
	return cursor, uploadDone, nil
}

func (h *TaskLogRestfulApiHandler) flushIncremental(ctx context.Context, w http.ResponseWriter, flusher http.Flusher, taskID string, cursor *logCursor) error {
	req := tasklog.NewQueryTaskLogRequest(taskID)
	req.PageRequest = *request.NewDefaultPageRequest()
	req.PageSize = 200
	req.PageNumber = 1
	if !cursor.time.IsZero() {
		t := cursor.time
		req.StartAt = &t
		req.StartSequence = cursor.sequence
	}

	set, err := h.svc.QueryTaskLog(ctx, req)
	if err != nil {
		return err
	}
	for _, item := range set.Items {
		if cursor.mark(item) {
			if err := sseutil.WriteJSON(w, flusher, "append", item); err != nil {
				return err
			}
		}
	}
	return nil
}

func newLogCursor() logCursor {
	return logCursor{seen: map[string]struct{}{}}
}

func (c *logCursor) mark(l *tasklog.TaskLog) bool {
	if l == nil {
		return false
	}
	key := logKey(l)
	if _, ok := c.seen[key]; ok {
		return false
	}
	c.seen[key] = struct{}{}
	if l.Time.After(c.time) || (l.Time.Equal(c.time) && l.Sequence >= c.sequence) {
		c.time = l.Time
		c.sequence = l.Sequence
	}
	return true
}

func logKey(l *tasklog.TaskLog) string {
	if l.Id > 0 {
		return fmt.Sprintf("id:%d", l.Id)
	}
	return fmt.Sprintf("t:%d:s:%d:c:%d", l.Time.UnixNano(), l.Sequence, len(l.Content))
}
