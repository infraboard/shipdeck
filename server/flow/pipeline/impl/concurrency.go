package impl

import (
	"context"
	"strings"

	"github.com/infraboard/shipdeck/server/flow/pipeline"
	"github.com/infraboard/shipdeck/server/flow/task"
	"github.com/infraboard/shipdeck/server/mcenter/namespace"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"gorm.io/gorm"
)

var templateBusyStatuses = []pipeline.STATUS{
	pipeline.STATUS_PENDDING,
	pipeline.STATUS_RUNNING,
}

// errIfTemplateBusy 同 namespace 下，按并发组（有则跨模板）或 template_id 只允许一条未终态运行。
func (i *PipelineServiceImpl) errIfTemplateBusy(ctx context.Context, nsName, templateID, group, excludeID string) error {
	got, err := i.activeBusyRun(ctx, nsName, templateID, group, excludeID)
	if err != nil {
		return err
	}
	if got == nil {
		return nil
	}
	if g := strings.TrimSpace(group); g != "" {
		return exception.NewConflict("并发组 %s 已有未结束的运行 %s，请等待结束或先取消", g, got.Id)
	}
	return exception.NewConflict("该模板已有未结束的运行 %s，请等待结束或先取消", got.Id)
}

func (i *PipelineServiceImpl) activeBusyRun(ctx context.Context, nsName, templateID, group, excludeID string) (*pipeline.PipelineTask, error) {
	group = strings.TrimSpace(group)
	tid := strings.TrimSpace(templateID)
	if group == "" && tid == "" {
		return nil, nil
	}
	ns := strings.TrimSpace(nsName)
	if ns == "" {
		ns = namespace.DEFAULT_NS_NAME
	}
	query := datasource.DBFromCtx(ctx).Model(&pipeline.PipelineTask{}).
		Where("namespace = ? AND status IN ?", ns, templateBusyStatuses)
	if group != "" {
		query = query.Where("concurrency_group = ?", group)
	} else {
		query = query.Where("template_id = ?", tid)
	}
	if id := strings.TrimSpace(excludeID); id != "" {
		query = query.Where("id <> ?", id)
	}
	got := &pipeline.PipelineTask{}
	err := query.Order("start_at ASC").Take(got).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	got.InitEmbeddedFields()
	return got, nil
}

func (i *PipelineServiceImpl) rollbackNewRun(ctx context.Context, p *pipeline.PipelineTask) {
	if p == nil || strings.TrimSpace(p.Id) == "" {
		return
	}
	db := datasource.DBFromCtx(ctx)
	_ = db.Where("pipeline_task_id = ?", p.Id).Delete(&task.Task{}).Error
	_ = db.Where("id = ?", p.Id).Delete(&pipeline.PipelineTask{}).Error
}
