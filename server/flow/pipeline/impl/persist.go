package impl

import (
	"context"
	"strings"
	"time"

	"github.com/infraboard/shipdeck/server/flow/pipeline"
	"github.com/infraboard/shipdeck/server/flow/pipeline/watch"
	"github.com/infraboard/shipdeck/server/flow/task"

	"github.com/infraboard/mcube/v2/ioc/config/datasource"
)

func (i *PipelineServiceImpl) SaveTask(ctx context.Context, t *task.Task) error {
	if t == nil {
		return nil
	}
	t.InitEmbeddedFields()
	now := time.Now()
	t.UpdateAt = &now
	if err := datasource.DBFromCtx(ctx).Save(t).Error; err != nil {
		return err
	}
	if pid := strings.TrimSpace(t.PipelineTaskId); pid != "" {
		watch.GetHub().Notify(pid)
	}
	return nil
}

// ClaimTaskRunning 仅当任务仍为 pending 时原子切换为 queued（防并发双调度）。
// 成功时才更新内存态；失败时保持调用方内存对象不变，避免误标 running。
func (i *PipelineServiceImpl) ClaimTaskRunning(ctx context.Context, t *task.Task) (bool, error) {
	if t == nil {
		return false, nil
	}
	t.InitEmbeddedFields()
	now := time.Now()
	res := datasource.DBFromCtx(ctx).
		Model(&task.Task{}).
		Where("id = ? AND status = ?", t.Id, task.STATUS_PENDDING).
		Updates(map[string]any{
			"status":    task.STATUS_QUEUED,
			"start_at":  now,
			"update_at": now,
		})
	if res.Error != nil {
		return false, res.Error
	}
	if res.RowsAffected == 0 {
		return false, nil
	}
	t.MarkQueued()
	t.UpdateAt = &now
	if pid := strings.TrimSpace(t.PipelineTaskId); pid != "" {
		watch.GetHub().Notify(pid)
	}
	return true, nil
}

func (i *PipelineServiceImpl) SavePipeline(ctx context.Context, p *pipeline.PipelineTask) error {
	if p == nil {
		return nil
	}
	p.InitEmbeddedFields()
	now := time.Now()
	p.UpdateAt = &now
	if err := datasource.DBFromCtx(ctx).
		Omit("Tasks").
		Save(p).Error; err != nil {
		return err
	}
	watch.GetHub().Notify(strings.TrimSpace(p.Id))
	return nil
}

// TrySetWorkspaceAnchor CAS 写入 workspace 锚点；仅当列为空时成功。
func (i *PipelineServiceImpl) TrySetWorkspaceAnchor(ctx context.Context, pipelineID, agentID string) (bool, error) {
	pipelineID = strings.TrimSpace(pipelineID)
	agentID = strings.TrimSpace(agentID)
	if pipelineID == "" || agentID == "" {
		return false, nil
	}
	now := time.Now()
	res := datasource.DBFromCtx(ctx).
		Model(&pipeline.PipelineTask{}).
		Where("id = ? AND (workspace_anchor_agent_id IS NULL OR workspace_anchor_agent_id = '')", pipelineID).
		Updates(map[string]any{
			"workspace_anchor_agent_id": agentID,
			"update_at":                 now,
		})
	if res.Error != nil {
		return false, res.Error
	}
	if res.RowsAffected > 0 {
		watch.GetHub().Notify(pipelineID)
		return true, nil
	}
	return false, nil
}

type taskRunnerAdapter struct{}

func (a *taskRunnerAdapter) RunTask(ctx context.Context, in *task.Task) (*task.Task, error) {
	return task.GetService().RunTask(ctx, in)
}
