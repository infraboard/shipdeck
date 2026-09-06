package api

import (
	"net/http"
	"strings"
	"time"

	"github.com/infraboard/shipdeck/server/flow/pipeline"
	"github.com/infraboard/shipdeck/server/flow/pipeline/watch"
	"github.com/infraboard/shipdeck/server/pkg/sseutil"

	"github.com/emicklei/go-restful/v3"
	"github.com/gin-gonic/gin/binding"
	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/http/restful/response"
)

const (
	sseRefreshInterval = 4 * time.Second
	sseHeartbeat       = 25 * time.Second
	sseListRefresh     = 8 * time.Second
	maxWatchPipelineIDs = 30
)

func (h *PipelineRestfulApiHandler) StreamPipelineTaskEvents(r *restful.Request, w *restful.Response) {
	flusher, ok := w.ResponseWriter.(http.Flusher)
	if !ok {
		response.Failed(w, exception.NewInternalServerError("streaming not supported"))
		return
	}

	req := pipeline.NewDescribePipelineTask(r.PathParameter("id"))
	req.Namespace = namespaceFromToken(r)
	if err := binding.Query.Bind(r.Request, req); err != nil {
		response.Failed(w, err)
		return
	}
	if req.PipelineTaskId == "" {
		req.PipelineTaskId = r.PathParameter("id")
	}

	ctx := r.Request.Context()
	ins, err := h.svc.DescribePipelineTask(ctx, req)
	if err != nil {
		response.Failed(w, err)
		return
	}

	resp := w.ResponseWriter
	sseutil.SetupHeaders(resp)

	fingerprint := watch.Fingerprint(ins)
	if err := sseutil.WriteJSON(resp, flusher, "snapshot", ins); err != nil {
		return
	}
	if ins.IsComplete() {
		_ = sseutil.WriteJSON(resp, flusher, "done", map[string]string{"status": string(ins.Status)})
		return
	}

	sub := watch.GetHub().Subscribe(ins.Id)
	defer watch.GetHub().Unsubscribe(ins.Id, sub)

	refresh := time.NewTicker(sseRefreshInterval)
	defer refresh.Stop()
	heartbeat := time.NewTicker(sseHeartbeat)
	defer heartbeat.Stop()

	pushLatest := func() bool {
		fresh, err := h.svc.DescribePipelineTask(ctx, req)
		if err != nil {
			return false
		}
		fp := watch.Fingerprint(fresh)
		if fp == fingerprint {
			return true
		}
		fingerprint = fp
		if err := sseutil.WriteJSON(resp, flusher, "snapshot", fresh); err != nil {
			return false
		}
		if fresh.IsComplete() {
			_ = sseutil.WriteJSON(resp, flusher, "done", map[string]string{"status": string(fresh.Status)})
			return false
		}
		return true
	}

	for {
		select {
		case <-ctx.Done():
			return
		case <-sub:
			if !pushLatest() {
				return
			}
		case <-refresh.C:
			if !pushLatest() {
				return
			}
		case <-heartbeat.C:
			if err := sseutil.WriteHeartbeat(resp, flusher); err != nil {
				return
			}
		}
	}
}

// WatchPipelineTasks 列表页批量订阅（单连接 multiplex），query: ids=id1,id2
func (h *PipelineRestfulApiHandler) WatchPipelineTasks(r *restful.Request, w *restful.Response) {
	flusher, ok := w.ResponseWriter.(http.Flusher)
	if !ok {
		response.Failed(w, exception.NewInternalServerError("streaming not supported"))
		return
	}

	ids := parseWatchPipelineIDs(r.QueryParameter("ids"))
	if len(ids) == 0 {
		response.Failed(w, exception.NewBadRequest("ids required"))
		return
	}

	ns := namespaceFromToken(r)
	ctx := r.Request.Context()
	resp := w.ResponseWriter
	sseutil.SetupHeaders(resp)

	fingerprints := map[string]string{}
	active := map[string]struct{}{}
	for _, id := range ids {
		active[id] = struct{}{}
	}

	describe := func(id string) (*pipeline.PipelineTask, error) {
		req := pipeline.NewDescribePipelineTask(id)
		req.Namespace = ns
		req.WithTemplateName = true
		return h.svc.DescribePipelineTask(ctx, req)
	}

	pushOne := func(id string) bool {
		if _, ok := active[id]; !ok {
			return true
		}
		fresh, err := describe(id)
		if err != nil {
			delete(active, id)
			return true
		}
		fp := watch.Fingerprint(fresh)
		if fp == fingerprints[id] {
			if fresh.IsComplete() {
				delete(active, id)
				_ = sseutil.WriteJSON(resp, flusher, "done", map[string]string{
					"id":     id,
					"status": string(fresh.Status),
				})
			}
			return true
		}
		fingerprints[id] = fp
		if err := sseutil.WriteJSON(resp, flusher, "patch", fresh); err != nil {
			return false
		}
		if fresh.IsComplete() {
			delete(active, id)
			_ = sseutil.WriteJSON(resp, flusher, "done", map[string]string{
				"id":     id,
				"status": string(fresh.Status),
			})
		}
		return true
	}

	for _, id := range ids {
		if !pushOne(id) {
			return
		}
	}
	if len(active) == 0 {
		return
	}

	notifyCh, cancel := watch.GetHub().SubscribeMany(ids)
	defer cancel()

	refresh := time.NewTicker(sseListRefresh)
	defer refresh.Stop()
	heartbeat := time.NewTicker(sseHeartbeat)
	defer heartbeat.Stop()

	for len(active) > 0 {
		select {
		case <-ctx.Done():
			return
		case id, ok := <-notifyCh:
			if !ok {
				return
			}
			if !pushOne(id) {
				return
			}
		case <-refresh.C:
			for id := range active {
				if !pushOne(id) {
					return
				}
			}
		case <-heartbeat.C:
			if err := sseutil.WriteHeartbeat(resp, flusher); err != nil {
				return
			}
		}
	}
}

func parseWatchPipelineIDs(raw string) []string {
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	seen := map[string]struct{}{}
	for _, part := range parts {
		id := strings.TrimSpace(part)
		if id == "" {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		out = append(out, id)
		if len(out) >= maxWatchPipelineIDs {
			break
		}
	}
	return out
}
