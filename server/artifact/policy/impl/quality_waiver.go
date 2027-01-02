package impl

import (
	"context"
	"strings"
	"time"

	"github.com/infraboard/shipdeck/server/artifact/artifact"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
)

// CreateQualityWaiver 为质量门禁失败项创建 pending 的有时限 waiver。
func (i *ServiceImpl) CreateQualityWaiver(ctx context.Context, in *artifact.CreateArtifactQualityWaiverRequest) (*artifact.ArtifactQualityWaiver, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	in.Normalize()
	if err := in.Validate(); err != nil {
		return nil, err
	}

	db := datasource.DBFromCtx(ctx)
	if in.ArtifactId != "" {
		var art artifact.AppArtifact
		if err := db.Where("id = ? AND namespace = ?", in.ArtifactId, in.Namespace).First(&art).Error; err != nil {
			return nil, exception.NewBadRequest("artifact does not exist in this namespace")
		}
		if art.ServiceId != in.ServiceId || art.EnvironmentId != in.EnvironmentId {
			return nil, exception.NewBadRequest("artifact does not belong to this service and environment")
		}
	}

	now := time.Now()
	w := artifact.NewArtifactQualityWaiver(in)
	w.CreateAt = now
	w.FillStatus(now)
	if err := db.Create(w).Error; err != nil {
		return nil, err
	}
	return w, nil
}

// ListQualityWaivers 查询当前空间的质量门禁 waiver。
func (i *ServiceImpl) ListQualityWaivers(ctx context.Context, in *artifact.QueryArtifactQualityWaiversRequest) (*artifact.ArtifactQualityWaiverSet, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	in.Normalize()
	if err := in.Validate(); err != nil {
		return nil, err
	}

	now := time.Now()
	db := datasource.DBFromCtx(ctx).Model(&artifact.ArtifactQualityWaiver{}).
		Where("namespace = ?", in.Namespace)
	if in.ServiceId != "" {
		db = db.Where("service_id = ?", in.ServiceId)
	}
	if in.EnvironmentId != "" {
		db = db.Where("environment_id = ?", in.EnvironmentId)
	}
	if in.Kind != "" {
		db = db.Where("kind = ?", string(in.Kind))
	}
	if in.ActiveOnly {
		db = db.Where("revoked_at IS NULL AND expires_at > ? AND (approval_status = '' OR approval_status = 'approved')", now)
	}

	items := make([]*artifact.ArtifactQualityWaiver, 0)
	if err := db.Order("create_at DESC").Find(&items).Error; err != nil {
		return nil, err
	}
	for _, item := range items {
		item.FillStatus(now)
	}
	return &artifact.ArtifactQualityWaiverSet{Items: items}, nil
}

// ApproveQualityWaiver 审批 waiver，使 active waiver 生效。
func (i *ServiceImpl) ApproveQualityWaiver(ctx context.Context, in *artifact.ApproveArtifactQualityWaiverRequest) (*artifact.ArtifactQualityWaiver, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	in.Normalize()
	if err := in.Validate(); err != nil {
		return nil, err
	}
	db := datasource.DBFromCtx(ctx)
	var w artifact.ArtifactQualityWaiver
	if err := db.Where("id = ? AND namespace = ?", in.Id, in.Namespace).First(&w).Error; err != nil {
		return nil, exception.NewNotFound("quality waiver %s not found", in.Id)
	}
	if w.RevokedAt != nil {
		return nil, exception.NewBadRequest("quality waiver %s is already revoked", in.Id)
	}
	if !w.ExpiresAt.After(time.Now()) {
		return nil, exception.NewBadRequest("quality waiver %s is expired", in.Id)
	}
	if w.IsApproved() && w.ApprovalStatus != "" {
		return &w, nil
	}
	if strings.EqualFold(strings.TrimSpace(w.CreatedBy), strings.TrimSpace(in.ApprovedBy)) {
		return nil, exception.NewBadRequest("quality waiver creator cannot self-approve; another namespace manager must approve")
	}
	now := time.Now()
	w.ApprovalStatus = artifact.QUALITY_WAIVER_APPROVAL_APPROVED
	w.ApprovedBy = in.ApprovedBy
	w.ApprovedAt = &now
	w.FillStatus(now)
	if err := db.Save(&w).Error; err != nil {
		return nil, err
	}
	return &w, nil
}

// RevokeQualityWaiver 撤销 waiver。
func (i *ServiceImpl) RevokeQualityWaiver(ctx context.Context, in *artifact.RevokeArtifactQualityWaiverRequest) (*artifact.ArtifactQualityWaiver, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	in.Normalize()
	if err := in.Validate(); err != nil {
		return nil, err
	}

	db := datasource.DBFromCtx(ctx)
	var w artifact.ArtifactQualityWaiver
	if err := db.Where("id = ? AND namespace = ?", in.Id, in.Namespace).First(&w).Error; err != nil {
		return nil, exception.NewNotFound("quality waiver %s not found", in.Id)
	}
	if w.RevokedAt != nil {
		return nil, exception.NewBadRequest("quality waiver %s is already revoked", in.Id)
	}
	now := time.Now()
	w.RevokedAt = &now
	w.RevokedBy = in.RevokedBy
	w.FillStatus(now)
	if err := db.Save(&w).Error; err != nil {
		return nil, err
	}
	return &w, nil
}

// ListActiveQualityWaiversForEval 读取当前服务×环境下仍生效的例外。
// 结果在 Go 侧按 kind 与可选 artifact_id 匹配，避免把规则判断写进 SQL。
func (i *ServiceImpl) ListActiveQualityWaiversForEval(ctx context.Context, namespace, serviceID, environmentID string, now time.Time) ([]*artifact.ArtifactQualityWaiver, error) {
	if strings.TrimSpace(serviceID) == "" || strings.TrimSpace(environmentID) == "" {
		return nil, nil
	}
	items := make([]*artifact.ArtifactQualityWaiver, 0)
	err := datasource.DBFromCtx(ctx).Model(&artifact.ArtifactQualityWaiver{}).
		Where("namespace = ? AND service_id = ? AND environment_id = ? AND revoked_at IS NULL AND expires_at > ?",
			namespace, serviceID, environmentID, now).
		Order("create_at DESC").Find(&items).Error
	if err != nil {
		return nil, err
	}
	return items, nil
}
