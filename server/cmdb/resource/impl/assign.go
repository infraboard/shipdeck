package impl

import (
	"context"
	"strings"
	"time"

	"github.com/infraboard/shipdeck/server/cmdb/resource"
	"github.com/infraboard/shipdeck/server/flow/event"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"gorm.io/gorm"
)

func (i *ResourceServiceImpl) AssignResource(ctx context.Context, in *resource.AssignResourceRequest) (*resource.Resource, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	in.Normalize()
	if err := in.Validate(); err != nil {
		return nil, exception.NewBadRequest("%s", err)
	}

	ins, err := i.getResource(ctx, in.Id, false, true)
	if err != nil {
		return nil, err
	}
	if _, err := i.requireVisibleEnvironment(ctx, ins.EnvironmentId, in.CallerNamespace); err != nil {
		return nil, err
	}

	now := time.Now()
	setManualAllocation(ins, in.Namespace, now, firstNonEmpty(in.Operator, "manual"))
	if err := datasource.DBFromCtx(ctx).Where("id = ?", ins.Id).Save(ins).Error; err != nil {
		return nil, err
	}

	if in.Usage == resource.USAGE_EXCLUSIVE || in.ApplicationId != "" {
		if err := i.applyUsage(ctx, ins, in.Usage, in.ApplicationId, in.Operator); err != nil {
			return nil, err
		}
	}

	event.Record(ctx, event.NewEventSpec().
		SetNamespace(event.GlobalAuditNamespace()).
		SetType(event.TypeResourceUpdated).
		SetResourceKind(event.ResourceKindResource).
		SetResourceName(displayName(ins)).
		SetMessage("手动分配资源到空间 "+ins.Namespace).
		SetOperator(in.Operator).
		SetLabel(event.LabelEnvironmentID, ins.EnvironmentId).
		SetLabel(event.LabelResourceID, ins.Id))

	return ins, nil
}

func (i *ResourceServiceImpl) UnassignResource(ctx context.Context, in *resource.UnassignResourceRequest) (*resource.Resource, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	if err := in.Validate(); err != nil {
		return nil, exception.NewBadRequest("%s", err)
	}

	ins, err := i.getResource(ctx, in.Id, false, true)
	if err != nil {
		return nil, err
	}
	if _, err := i.requireVisibleEnvironment(ctx, ins.EnvironmentId, in.CallerNamespace); err != nil {
		return nil, err
	}

	now := time.Now()
	clearAllocation(ins, now, firstNonEmpty(in.Operator, "unassign"))
	err = datasource.DBFromCtx(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("id = ?", ins.Id).Save(ins).Error; err != nil {
			return err
		}
		return replaceLabels(tx, ins.Id, ins.Labels)
	})
	if err != nil {
		return nil, err
	}

	event.Record(ctx, event.NewEventSpec().
		SetNamespace(event.GlobalAuditNamespace()).
		SetType(event.TypeResourceUpdated).
		SetResourceKind(event.ResourceKindResource).
		SetResourceName(displayName(ins)).
		SetMessage("取消资源空间分配").
		SetOperator(in.Operator).
		SetLabel(event.LabelEnvironmentID, ins.EnvironmentId).
		SetLabel(event.LabelResourceID, ins.Id))

	return ins, nil
}

func (i *ResourceServiceImpl) SetResourceUsage(ctx context.Context, in *resource.SetResourceUsageRequest) (*resource.Resource, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	if err := in.Validate(); err != nil {
		return nil, exception.NewBadRequest("%s", err)
	}

	ins, err := i.getResource(ctx, in.Id, false, true)
	if err != nil {
		return nil, err
	}
	if _, err := i.requireVisibleEnvironment(ctx, ins.EnvironmentId, in.Namespace); err != nil {
		return nil, err
	}
	if strings.TrimSpace(ins.Namespace) == "" {
		return nil, exception.NewBadRequest("资源尚未分配到空间")
	}
	if in.Namespace != "" && ins.Namespace != in.Namespace {
		return nil, exception.NewBadRequest("仅归属空间 %s 可二次分配，当前调用空间 %s", ins.Namespace, in.Namespace)
	}

	if err := i.applyUsage(ctx, ins, in.Usage, in.ApplicationId, in.Operator); err != nil {
		return nil, err
	}

	event.Record(ctx, event.NewEventSpec().
		SetNamespace(event.GlobalAuditNamespace()).
		SetType(event.TypeResourceUpdated).
		SetResourceKind(event.ResourceKindResource).
		SetResourceName(displayName(ins)).
		SetMessage("设置资源二次分配 "+string(ins.Usage)).
		SetOperator(in.Operator).
		SetLabel(event.LabelEnvironmentID, ins.EnvironmentId).
		SetLabel(event.LabelResourceID, ins.Id))

	return ins, nil
}

func (i *ResourceServiceImpl) ReallocateResource(ctx context.Context, in *resource.ReallocateResourceRequest) (*resource.Resource, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	if err := in.Validate(); err != nil {
		return nil, exception.NewBadRequest("%s", err)
	}

	ins, err := i.getResource(ctx, in.Id, false, true)
	if err != nil {
		return nil, err
	}
	if _, err := i.requireVisibleEnvironment(ctx, ins.EnvironmentId, in.CallerNamespace); err != nil {
		return nil, err
	}
	if ins.AllocMode == resource.ALLOC_MANUAL {
		return nil, exception.NewBadRequest("资源为手动分配，请先取消分配再重算")
	}

	if err := i.resolveAndPersistAllocation(ctx, ins, false); err != nil {
		return nil, err
	}

	event.Record(ctx, event.NewEventSpec().
		SetNamespace(event.GlobalAuditNamespace()).
		SetType(event.TypeResourceUpdated).
		SetResourceKind(event.ResourceKindResource).
		SetResourceName(displayName(ins)).
		SetMessage("重算资源自动分配").
		SetOperator(in.Operator).
		SetLabel(event.LabelEnvironmentID, ins.EnvironmentId).
		SetLabel(event.LabelResourceID, ins.Id))

	return ins, nil
}

func (i *ResourceServiceImpl) GetNamespaceSyncPolicy(ctx context.Context, in *resource.GetNamespaceSyncPolicyRequest) (*resource.NamespaceSyncPolicy, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	if err := in.Validate(); err != nil {
		return nil, exception.NewBadRequest("%s", err)
	}

	ins := &resource.NamespaceSyncPolicy{}
	err := datasource.DBFromCtx(ctx).Where("namespace = ?", in.Namespace).First(ins).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return resource.NewNamespaceSyncPolicy(in.Namespace), nil
		}
		return nil, err
	}
	return ins, nil
}

func (i *ResourceServiceImpl) PutNamespaceSyncPolicy(ctx context.Context, in *resource.PutNamespaceSyncPolicyRequest) (*resource.NamespaceSyncPolicy, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	in.Normalize()
	if err := in.Validate(); err != nil {
		return nil, exception.NewBadRequest("%s", err)
	}

	now := time.Now()
	ins := &resource.NamespaceSyncPolicy{
		Namespace:   in.Namespace,
		Enabled:     in.Enabled,
		MatchLabels: in.MatchLabels,
		UpdateAt:    now,
		UpdateBy:    in.UpdateBy,
	}
	if ins.MatchLabels == nil {
		ins.MatchLabels = []resource.LabelMatcher{}
	}

	db := datasource.DBFromCtx(ctx)
	var existing resource.NamespaceSyncPolicy
	err := db.Where("namespace = ?", in.Namespace).First(&existing).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			if err := db.Create(ins).Error; err != nil {
				return nil, err
			}
			return ins, nil
		}
		return nil, err
	}
	ins.Namespace = existing.Namespace
	if err := db.Where("namespace = ?", in.Namespace).Save(ins).Error; err != nil {
		return nil, err
	}
	return ins, nil
}
