package impl

import (
	"context"
	"strings"

	"github.com/infraboard/shipdeck/server/flow/trigger"
	"github.com/infraboard/shipdeck/server/mcenter/namespace"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"github.com/infraboard/mcube/v2/types"
	"gorm.io/gorm"
)

func (i *TriggerServiceImpl) DescribeTriggerRecord(ctx context.Context, req *trigger.DescribeTriggerRecordRequest) (*trigger.TriggerRecord, error) {
	if req == nil || strings.TrimSpace(req.Id) == "" {
		return nil, exception.NewBadRequest("id required")
	}
	ins := &trigger.TriggerRecord{}
	query := datasource.DBFromCtx(ctx).Where("id = ?", req.Id)
	if ns := strings.TrimSpace(req.Namespace); ns != "" {
		query = query.Where("namespace = ?", ns)
	}
	if err := query.First(ins).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, exception.NewNotFound("trigger record %s not found", req.Id)
		}
		return nil, err
	}
	ins.InitDefaults()
	return ins, nil
}

func (i *TriggerServiceImpl) QueryTriggerRecord(ctx context.Context, req *trigger.QueryTriggerRecordRequest) (*types.Set[*trigger.TriggerRecord], error) {
	if req == nil {
		req = trigger.NewQueryTriggerRecordRequest()
	}
	set := types.New[*trigger.TriggerRecord]()
	query := datasource.DBFromCtx(ctx).Model(&trigger.TriggerRecord{})
	ns := strings.TrimSpace(req.Namespace)
	if ns == "" {
		ns = namespace.DEFAULT_NS_NAME
	}
	query = query.Where("namespace = ?", ns)
	if pid := strings.TrimSpace(req.PolicyId); pid != "" {
		query = query.Where("match_policy_id = ?", pid)
	}
	if req.Status != "" {
		query = query.Where("status = ?", req.Status)
	}
	if req.EventProvider != "" {
		query = query.Where("event_provider = ?", req.EventProvider)
	}
	if app := strings.TrimSpace(req.AppId); app != "" {
		query = query.Where("app_id = ?", app)
	}
	if req.TriggerType != "" {
		query = query.Where("trigger_type = ?", req.TriggerType)
	}
	query = query.Order("trigger_at DESC")
	if err := query.Count(&set.Total).Error; err != nil {
		return nil, err
	}
	if req.PageRequest != nil {
		query = query.Offset(int(req.ComputeOffset())).Limit(int(req.PageSize))
	}
	if err := query.Find(&set.Items).Error; err != nil {
		return nil, err
	}
	for _, item := range set.Items {
		if item != nil {
			item.InitDefaults()
		}
	}
	return set, nil
}
