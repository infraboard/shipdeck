package impl

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"

	"github.com/infraboard/shipdeck/server/artifact/artifact"
	artifactsbom "github.com/infraboard/shipdeck/server/artifact/sbom"
)

// CreateSBOMDisposition 为当前 SBOM finding fingerprint 创建 pending 状态的人工安全评估。
func (i *ServiceImpl) CreateSBOMDisposition(ctx context.Context, in *artifact.CreateSBOMDispositionRequest) (*artifact.ArtifactSBOMFindingDisposition, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	in.Normalize()
	if err := in.Validate(); err != nil {
		return nil, err
	}
	svc := i.sbomSvc
	if svc == nil {
		svc = artifactsbom.GetService()
	}
	view, err := svc.QueryArtifactSBOMSecurity(ctx, &artifact.QueryArtifactSBOMSecurityRequest{
		ArtifactId: in.ArtifactId, Namespace: in.Namespace,
	})
	if err != nil {
		return nil, err
	}
	component, finding := findSBOMViewFinding(view, in.FindingFingerprint)
	if finding == nil || component == nil {
		return nil, exception.NewBadRequest("finding_fingerprint not found in current SCA/image_scan snapshot for this artifact")
	}
	db := datasource.DBFromCtx(ctx)
	now := time.Now()
	var count int64
	if err := db.Model(&artifact.ArtifactSBOMFindingDisposition{}).
		Where("namespace = ? AND artifact_id = ? AND finding_fingerprint = ? AND revoked_at IS NULL AND expires_at > ?",
			in.Namespace, in.ArtifactId, in.FindingFingerprint, now).
		Count(&count).Error; err != nil {
		return nil, err
	}
	if count > 0 {
		return nil, exception.NewBadRequest("a pending or active disposition already exists for this finding; revoke or wait for it to expire")
	}
	d := &artifact.ArtifactSBOMFindingDisposition{
		Id:                 uuid.NewString(),
		Namespace:          in.Namespace,
		ArtifactId:         in.ArtifactId,
		ArtifactDigest:     view.Digest,
		ComponentName:      component.Name,
		ComponentVersion:   component.Version,
		ComponentPurl:      component.Purl,
		FindingFingerprint: in.FindingFingerprint,
		VulnerabilityId:    findingVulnerability(finding.Finding),
		Severity:           strings.ToUpper(strings.TrimSpace(finding.Severity)),
		Decision:           in.Decision,
		Owner:              in.Owner,
		Reason:             in.Reason,
		Ticket:             in.Ticket,
		ExpiresAt:          in.ExpiresAt,
		ApprovalStatus:     artifact.SBOM_DISPOSITION_APPROVAL_PENDING,
		CreatedBy:          in.CreatedBy,
		CreateAt:           now,
	}
	if err := db.Create(d).Error; err != nil {
		return nil, err
	}
	d.FillStatus(now)
	return d, nil
}

func findSBOMViewFinding(view *artifact.ArtifactSBOMSecurityView, fingerprint string) (*artifact.ArtifactSBOMComponentSecurity, *artifact.ArtifactSBOMFindingView) {
	for _, c := range view.Components {
		for idx := range c.Findings {
			if c.Findings[idx].Fingerprint == fingerprint {
				return c, &c.Findings[idx]
			}
		}
	}
	return nil, nil
}

func findingVulnerability(f artifact.Finding) string {
	for _, id := range f.CveIds {
		if v := strings.TrimSpace(id); v != "" {
			return v
		}
	}
	return strings.TrimSpace(f.RuleId)
}

// QuerySBOMDispositions 查询 artifact 的人工安全评估记录。
func (i *ServiceImpl) QuerySBOMDispositions(ctx context.Context, in *artifact.QuerySBOMDispositionsRequest) (*artifact.ArtifactSBOMFindingDispositionSet, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	in.Normalize()
	if err := in.Validate(); err != nil {
		return nil, err
	}
	now := time.Now()
	db := datasource.DBFromCtx(ctx).Model(&artifact.ArtifactSBOMFindingDisposition{}).
		Where("namespace = ? AND artifact_id = ?", in.Namespace, in.ArtifactId)
	if in.ActiveOnly {
		db = db.Where("revoked_at IS NULL AND expires_at > ? AND approval_status = ?", now, artifact.SBOM_DISPOSITION_APPROVAL_APPROVED)
	}
	items := make([]*artifact.ArtifactSBOMFindingDisposition, 0)
	if err := db.Order("create_at DESC").Find(&items).Error; err != nil {
		return nil, err
	}
	for _, item := range items {
		item.FillStatus(now)
	}
	return &artifact.ArtifactSBOMFindingDispositionSet{Items: items}, nil
}

// ApproveSBOMDisposition 审批通过人工安全评估，使 active 评估生效。
func (i *ServiceImpl) ApproveSBOMDisposition(ctx context.Context, in *artifact.ApproveSBOMDispositionRequest) (*artifact.ArtifactSBOMFindingDisposition, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	in.Normalize()
	if err := in.Validate(); err != nil {
		return nil, err
	}
	db := datasource.DBFromCtx(ctx)
	var d artifact.ArtifactSBOMFindingDisposition
	if err := db.Where("id = ? AND namespace = ? AND artifact_id = ?", in.Id, in.Namespace, in.ArtifactId).First(&d).Error; err != nil {
		return nil, exception.NewNotFound("sbom disposition %s not found", in.Id)
	}
	now := time.Now()
	if d.RevokedAt != nil {
		return nil, exception.NewBadRequest("sbom disposition %s is revoked", in.Id)
	}
	if !d.ExpiresAt.After(now) {
		return nil, exception.NewBadRequest("sbom disposition %s is expired", in.Id)
	}
	if d.ApprovalStatus == artifact.SBOM_DISPOSITION_APPROVAL_APPROVED {
		d.FillStatus(now)
		return &d, nil
	}
	if strings.EqualFold(strings.TrimSpace(d.CreatedBy), strings.TrimSpace(in.ApprovedBy)) {
		return nil, exception.NewBadRequest("sbom disposition creator cannot self-approve; another namespace manager must approve")
	}
	d.ApprovalStatus = artifact.SBOM_DISPOSITION_APPROVAL_APPROVED
	d.ApprovedBy = in.ApprovedBy
	d.ApprovedAt = &now
	if err := db.Save(&d).Error; err != nil {
		return nil, err
	}
	d.FillStatus(now)
	return &d, nil
}

// RevokeSBOMDisposition 撤销一条人工安全评估。
func (i *ServiceImpl) RevokeSBOMDisposition(ctx context.Context, in *artifact.RevokeSBOMDispositionRequest) (*artifact.ArtifactSBOMFindingDisposition, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	in.Normalize()
	if err := in.Validate(); err != nil {
		return nil, err
	}
	db := datasource.DBFromCtx(ctx)
	var d artifact.ArtifactSBOMFindingDisposition
	if err := db.Where("id = ? AND namespace = ? AND artifact_id = ?", in.Id, in.Namespace, in.ArtifactId).First(&d).Error; err != nil {
		return nil, exception.NewNotFound("sbom disposition %s not found", in.Id)
	}
	if d.RevokedAt != nil {
		return nil, exception.NewBadRequest("sbom disposition %s is already revoked", in.Id)
	}
	now := time.Now()
	d.RevokedAt = &now
	d.RevokedBy = in.RevokedBy
	if err := db.Save(&d).Error; err != nil {
		return nil, err
	}
	d.FillStatus(now)
	return &d, nil
}
