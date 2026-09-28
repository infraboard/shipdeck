package impl

import (
	"context"
	"strings"
	"time"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"github.com/infraboard/shipdeck/server/ai/assistant"
	"gorm.io/gorm"
)

func (i *AssistantServiceImpl) GetAgentPolicy(ctx context.Context, namespace string) (*assistant.SpaceAgentPolicyView, error) {
	ns := strings.TrimSpace(namespace)
	if ns == "" {
		return nil, exception.NewBadRequest("namespace is required")
	}
	row, err := i.loadAgentPolicy(ctx, ns)
	if err != nil {
		return nil, err
	}
	return assistant.ViewFromAgentPolicy(ns, row), nil
}

func (i *AssistantServiceImpl) PutAgentPolicy(ctx context.Context, in *assistant.PutSpaceAgentPolicyRequest) (*assistant.SpaceAgentPolicyView, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	in.Normalize()
	if in.Namespace == "" {
		return nil, exception.NewBadRequest("namespace is required")
	}
	if err := assistant.ValidateAllowedPurposes(in.AllowedPurposes); err != nil {
		return nil, err
	}
	if len(in.AllowedPurposes) == 0 || assistant.IsAllPurposes(in.AllowedPurposes) {
		if err := i.DeleteAgentPolicy(ctx, in.Namespace); err != nil {
			return nil, err
		}
		return i.GetAgentPolicy(ctx, in.Namespace)
	}
	now := time.Now()
	row := &assistant.SpaceAgentPolicy{
		Namespace:       in.Namespace,
		AllowedPurposes: in.AllowedPurposes,
		UpdateAt:        &now,
		UpdateBy:        strings.TrimSpace(in.UpdateBy),
	}
	db := datasource.DB().WithContext(ctx)
	var existing assistant.SpaceAgentPolicy
	err := db.Where("namespace = ?", in.Namespace).First(&existing).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			if err := db.Create(row).Error; err != nil {
				return nil, exception.NewInternalServerError("save agent policy: %s", err.Error())
			}
			return assistant.ViewFromAgentPolicy(in.Namespace, row), nil
		}
		return nil, exception.NewInternalServerError("load agent policy: %s", err.Error())
	}
	row.Namespace = existing.Namespace
	if err := db.Model(&existing).Select("allowed_purposes", "update_at", "update_by").Updates(row).Error; err != nil {
		return nil, exception.NewInternalServerError("update agent policy: %s", err.Error())
	}
	return i.GetAgentPolicy(ctx, in.Namespace)
}

func (i *AssistantServiceImpl) DeleteAgentPolicy(ctx context.Context, namespace string) error {
	ns := strings.TrimSpace(namespace)
	if ns == "" {
		return exception.NewBadRequest("namespace is required")
	}
	if err := datasource.DB().WithContext(ctx).Where("namespace = ?", ns).Delete(&assistant.SpaceAgentPolicy{}).Error; err != nil {
		return exception.NewInternalServerError("delete agent policy: %s", err.Error())
	}
	return nil
}

func (i *AssistantServiceImpl) loadAgentPolicy(ctx context.Context, ns string) (*assistant.SpaceAgentPolicy, error) {
	var row assistant.SpaceAgentPolicy
	err := datasource.DB().WithContext(ctx).Where("namespace = ?", ns).First(&row).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, exception.NewInternalServerError("load agent policy: %s", err.Error())
	}
	return &row, nil
}
