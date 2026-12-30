package impl

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/infraboard/shipdeck/server/mcenter/serviceaccount"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
)

func (i *ServiceAccountServiceImpl) CreateWorkloadIdentityBinding(ctx context.Context, in *serviceaccount.CreateWorkloadIdentityBindingRequest) (*serviceaccount.WorkloadIdentityBinding, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	in.Normalize()
	if err := in.Validate(); err != nil {
		return nil, err
	}
	db := datasource.DBFromCtx(ctx)
	var existing serviceaccount.WorkloadIdentityBinding
	err := db.Where("namespace = ? AND service_account_id = ? AND oidc_subject = ?", in.Namespace, in.ServiceAccountId, in.OIDCSubject).First(&existing).Error
	if err == nil {
		if in.Enabled != nil {
			existing.Enabled = *in.Enabled
		}
		existing.Description = in.Description
		if err := db.Save(&existing).Error; err != nil {
			return nil, err
		}
		return &existing, nil
	}
	enabled := true
	if in.Enabled != nil {
		enabled = *in.Enabled
	}
	b := &serviceaccount.WorkloadIdentityBinding{Id: uuid.NewString(), Namespace: in.Namespace, ServiceAccountId: in.ServiceAccountId, OIDCSubject: in.OIDCSubject, Description: in.Description, Enabled: enabled, CreatedBy: in.CreatedBy, CreatedAt: time.Now()}
	if err := db.Create(b).Error; err != nil {
		return nil, err
	}
	return b, nil
}

func (i *ServiceAccountServiceImpl) QueryWorkloadIdentityBindings(ctx context.Context, in *serviceaccount.QueryWorkloadIdentityBindingsRequest) (*serviceaccount.WorkloadIdentityBindingSet, error) {
	if err := in.Validate(); err != nil {
		return nil, err
	}
	items := make([]*serviceaccount.WorkloadIdentityBinding, 0)
	if err := datasource.DBFromCtx(ctx).Where("namespace = ? AND service_account_id = ?", in.Namespace, in.ServiceAccountId).Order("created_at DESC").Find(&items).Error; err != nil {
		return nil, err
	}
	return &serviceaccount.WorkloadIdentityBindingSet{Total: len(items), Items: items}, nil
}

func (i *ServiceAccountServiceImpl) DeleteWorkloadIdentityBinding(ctx context.Context, in *serviceaccount.DeleteWorkloadIdentityBindingRequest) error {
	if err := in.Validate(); err != nil {
		return err
	}
	res := datasource.DBFromCtx(ctx).Where("id = ? AND namespace = ? AND service_account_id = ?", in.Id, in.Namespace, in.ServiceAccountId).Delete(&serviceaccount.WorkloadIdentityBinding{})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return exception.NewNotFound("workload identity binding %s not found", in.Id)
	}
	return nil
}

func (i *ServiceAccountServiceImpl) hasWorkloadBinding(ctx context.Context, subject, namespace string, saID uint64) bool {
	var n int64
	_ = datasource.DBFromCtx(ctx).Model(&serviceaccount.WorkloadIdentityBinding{}).
		Where("namespace = ? AND service_account_id = ? AND oidc_subject = ? AND enabled = ?", namespace, saID, strings.TrimSpace(subject), true).Count(&n).Error
	if n > 0 {
		return true
	}
	ns, id := lookupWorkloadBinding(subject)
	return ns == namespace && id == saID
}
