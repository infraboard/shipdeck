package impl

import (
	"context"
	"strings"
	"time"

	"github.com/infraboard/shipdeck/server/artifact/artifact"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"gorm.io/gorm"
)

// CreateFindingBaseline 基于来源 artifact 的证据创建有期限的存量 finding baseline。
func (i *ServiceImpl) CreateFindingBaseline(ctx context.Context, in *artifact.CreateFindingBaselineRequest) (*artifact.ArtifactFindingBaseline, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	in.Normalize()
	if err := in.Validate(); err != nil {
		return nil, err
	}
	now := time.Now()
	db := datasource.DBFromCtx(ctx)

	var activeCount int64
	if err := db.Model(&artifact.ArtifactFindingBaseline{}).
		Where("namespace = ? AND service_id = ? AND environment_id = ? AND kind = ? AND revoked_at IS NULL AND expires_at > ?",
			in.Namespace, in.ServiceId, in.EnvironmentId, string(in.Kind), now).
		Count(&activeCount).Error; err != nil {
		return nil, err
	}
	if activeCount > 0 {
		return nil, exception.NewBadRequest("an active finding baseline already exists for this scope; revoke it first")
	}

	var art artifact.AppArtifact
	if err := db.Where("id = ? AND namespace = ?", in.SourceArtifactId, in.Namespace).First(&art).Error; err != nil {
		return nil, exception.NewNotFound("artifact %s not found", in.SourceArtifactId)
	}
	if art.ServiceId != in.ServiceId || art.EnvironmentId != in.EnvironmentId {
		return nil, exception.NewBadRequest("source artifact does not belong to this service and environment")
	}

	bundle, err := i.evidenceReader().ListArtifactEvidence(ctx, &artifact.ListArtifactEvidenceRequest{
		ArtifactId: art.Id,
		Namespace:  art.Namespace,
	})
	if err != nil {
		return nil, err
	}
	latest := bundle.Latest[string(in.Kind)]
	if latest == nil || latest.Status != artifact.EVIDENCE_STATUS_SUCCEEDED {
		return nil, exception.NewBadRequest("source artifact has no successful %s evidence", in.Kind)
	}
	snap, err := i.EnsureFindingSnapshot(ctx, latest)
	if err != nil {
		return nil, err
	}
	if snap.Status != artifact.FINDING_SNAPSHOT_SUCCEEDED {
		msg := strings.TrimSpace(snap.Error)
		if msg == "" {
			msg = "finding snapshot is not available"
		}
		return nil, exception.NewBadRequest("cannot accept %s baseline: %s", in.Kind, msg)
	}
	entries := artifact.BuildFindingBaselineEntries(snap.Findings)
	if len(entries) == 0 {
		return nil, exception.NewBadRequest("source artifact has no %s findings to accept", in.Kind)
	}
	firstSeen, ferr := i.findingFirstSeenTimes(ctx, in.Namespace, in.ServiceId, in.EnvironmentId, in.Kind)
	if ferr != nil {
		return nil, ferr
	}
	for idx := range entries {
		entries[idx].FirstSeenAt = firstSeenForEntry(firstSeen, entries[idx])
	}
	b := artifact.NewFindingBaselineFromRequest(in, now)
	b.SourceEvidenceId = latest.Id
	b.Entries = entries
	b.FillStatus(now)
	if err := db.Create(b).Error; err != nil {
		if isUniqueViolation(err) {
			return nil, exception.NewBadRequest("an active finding baseline already exists for this scope; revoke it first")
		}
		return nil, err
	}
	return b, nil
}

// ListFindingBaselines 查询当前空间下的 finding baseline。
func (i *ServiceImpl) ListFindingBaselines(ctx context.Context, in *artifact.QueryFindingBaselinesRequest) (*artifact.ArtifactFindingBaselineSet, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	in.Normalize()
	if err := in.Validate(); err != nil {
		return nil, err
	}
	now := time.Now()
	db := datasource.DBFromCtx(ctx).Model(&artifact.ArtifactFindingBaseline{}).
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
		db = db.Where("revoked_at IS NULL AND expires_at > ?", now)
	}
	items := make([]*artifact.ArtifactFindingBaseline, 0)
	if err := db.Order("create_at DESC").Find(&items).Error; err != nil {
		return nil, err
	}
	for _, item := range items {
		item.FillStatus(now)
	}
	return &artifact.ArtifactFindingBaselineSet{Items: items}, nil
}

// RevokeFindingBaseline 撤销指定 finding baseline。
func (i *ServiceImpl) RevokeFindingBaseline(ctx context.Context, in *artifact.RevokeFindingBaselineRequest) (*artifact.ArtifactFindingBaseline, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	in.Normalize()
	if err := in.Validate(); err != nil {
		return nil, err
	}
	db := datasource.DBFromCtx(ctx)
	var b artifact.ArtifactFindingBaseline
	if err := db.Where("id = ? AND namespace = ?", in.Id, in.Namespace).First(&b).Error; err != nil {
		return nil, exception.NewNotFound("finding baseline %s not found", in.Id)
	}
	if b.RevokedAt != nil {
		return nil, exception.NewBadRequest("finding baseline %s is already revoked", in.Id)
	}
	now := time.Now()
	b.RevokedAt = &now
	b.RevokedBy = in.RevokedBy
	b.ActiveKey = nil
	b.FillStatus(now)
	if err := db.Save(&b).Error; err != nil {
		return nil, err
	}
	return &b, nil
}

func (i *ServiceImpl) activeFindingBaseline(ctx context.Context, namespace, serviceID, environmentID string, kind artifact.EVIDENCE_KIND, now time.Time) (*artifact.ArtifactFindingBaseline, error) {
	var b artifact.ArtifactFindingBaseline
	err := datasource.DBFromCtx(ctx).
		Where("namespace = ? AND service_id = ? AND environment_id = ? AND kind = ? AND revoked_at IS NULL AND expires_at > ?",
			namespace, serviceID, environmentID, string(kind), now).
		Order("create_at DESC").First(&b).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &b, nil
}

func isUniqueViolation(err error) bool {
	if err == nil {
		return false
	}
	s := strings.ToLower(err.Error())
	return strings.Contains(s, "duplicate") || strings.Contains(s, "unique")
}
