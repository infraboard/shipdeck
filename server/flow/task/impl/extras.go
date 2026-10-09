package impl

import (
	"context"
	"strings"
	"sync"
	"time"

	"github.com/infraboard/shipdeck/server/flow/task"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
)

var statusExtrasGates sync.Map // taskID -> *sync.Mutex

// persistStatusExtras 用 struct + serializer:json 写 status_extras。
// Updates(map) 塞 Go map 时 serializer 可能不跑，足迹会写成非法 JSON。
func persistStatusExtras(ctx context.Context, taskID string, extras map[string]string) error {
	taskID = strings.TrimSpace(taskID)
	if taskID == "" {
		return nil
	}
	if extras == nil {
		extras = map[string]string{}
	}
	gate, _ := statusExtrasGates.LoadOrStore(taskID, &sync.Mutex{})
	mu := gate.(*sync.Mutex)
	mu.Lock()
	defer mu.Unlock()
	cur := &task.Task{}
	if err := datasource.DBFromCtx(ctx).Select("status_extras").Where("id = ?", taskID).Take(cur).Error; err == nil && cur.StatusExtras != nil {
		merged := make(map[string]string, len(cur.StatusExtras)+len(extras))
		for k, v := range cur.StatusExtras {
			if strings.TrimSpace(v) != "" {
				merged[k] = v
			}
		}
		for k, v := range extras {
			if strings.TrimSpace(v) == "" {
				continue
			}
			if k == task.StatusExtraDispatchTrace {
				merged[k] = task.MergeDispatchTraceJSON(merged[k], v)
				continue
			}
			merged[k] = v
		}
		extras = merged
	}
	return datasource.DBFromCtx(ctx).Model(&task.Task{}).
		Where("id = ?", taskID).
		Select("status_extras").
		Updates(&task.Task{TaskStatus: task.TaskStatus{StatusExtras: extras}}).Error
}

func mergeLoadedStatusExtras(ctx context.Context, ins *task.Task) {
	if ins == nil || strings.TrimSpace(ins.Id) == "" {
		return
	}
	ins.InitEmbeddedFields()
	cur := &task.Task{}
	if err := datasource.DBFromCtx(ctx).Select("status_extras").Where("id = ?", ins.Id).Take(cur).Error; err != nil || cur.StatusExtras == nil {
		return
	}
	ins.MergeDurableStatusExtras(cur.StatusExtras)
}

// CheckpointDispatch 在 TASK_RUN 写出前落库，避免 Confirm 打到「行还不存在」被丢。
func (i *TaskServiceImpl) CheckpointDispatch(ctx context.Context, in *task.Task) error {
	if in == nil || strings.TrimSpace(in.Id) == "" {
		return exception.NewBadRequest("task_id required")
	}
	in.InitEmbeddedFields()
	db := datasource.DBFromCtx(ctx)
	var count int64
	if err := db.Model(&task.Task{}).Where("id = ?", in.Id).Count(&count).Error; err != nil {
		return err
	}
	if count == 0 {
		snap := *in
		restoreSecretInputParamsTemplate(&snap)
		snap.ClearInputParamsSealed()
		return db.Create(&snap).Error
	}
	mergeLoadedStatusExtras(ctx, in)
	now := time.Now()
	updates := map[string]any{
		"status":              in.Status,
		"scheduled_agent":     in.GetScheduledAgentId(),
		"scheduled_at":        in.ScheduledAt,
		"scheduled_confirmed": false,
		"update_at":           now,
	}
	if in.ScheduledConfirmTTL > 0 {
		updates["scheduled_confirm_ttl"] = in.ScheduledConfirmTTL
	}
	if err := db.Model(&task.Task{}).Where("id = ?", in.Id).Updates(updates).Error; err != nil {
		return err
	}
	// extras 必须走 struct+serializer；Updates(map) 塞 map[string]string 会触发
	// "unsupported type map[string]string"（与 status_extras 同类问题）。
	extras := in.Extras
	if extras == nil {
		extras = map[string]string{}
	}
	if err := db.Model(&task.Task{}).Where("id = ?", in.Id).Select("extras").
		Updates(&task.Task{TaskSpec: task.TaskSpec{Extras: extras}}).Error; err != nil {
		return err
	}
	return persistStatusExtras(ctx, in.Id, in.StatusExtras)
}

func persistTaskUpdateMergingExtras(ctx context.Context, taskID string, upd *task.TaskUpdate) error {
	taskID = strings.TrimSpace(taskID)
	if taskID == "" || upd == nil {
		return nil
	}
	var extras map[string]string
	if upd.TaskStatus != nil {
		extras = upd.StatusExtras
		cp := *upd.TaskStatus
		cp.StatusExtras = nil
		cloned := *upd
		cloned.TaskStatus = &cp
		upd = &cloned
	}
	query := datasource.DBFromCtx(ctx).Model(&task.Task{}).Where("id = ?", taskID)
	// 状态机单调：非终态写入不得覆盖已落地的终态。
	//
	// 为什么必须在这里兜：下发路径（persistRunTask：status=已下发）与结果回写路径
	// （status=成功/失败）由不同 goroutine 并发落库，且都走本函数做整列 Updates。
	// 真实代价（2026-10-07 burst 复现）：http_call 这类 2ms 级任务在 Agent 侧
	// 先回结果 ⇒ `成功` 先落库，随后下发写把 status 覆盖回 `已下发`，紧接着带守卫的
	// Confirm 看到 `已下发` 便合法推进为 `运行中` ⇒ 任务被“复活”成运行中并永久占槽，
	// 表现为「结果回写缺失/队列锁死」。
	if upd.TaskStatus != nil && !upd.TaskStatus.Status.IsComplete() {
		query = query.Where("status IS NULL OR status NOT IN ?", task.CompleteStatuses())
	}
	if err := query.Updates(upd).Error; err != nil {
		return err
	}
	return persistStatusExtras(ctx, taskID, extras)
}
