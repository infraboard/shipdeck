package impl

import (
	"context"
	"io"

	"github.com/infraboard/shipdeck/server/artifact/artifact"
	artifactevidence "github.com/infraboard/shipdeck/server/artifact/evidence"
)

func (i *ArtifactServiceImpl) evidenceService() artifactevidence.Service {
	return artifactevidence.GetService()
}

// ReportEvidence 幂等上报并存储一类制品证据。
func (i *ArtifactServiceImpl) ReportEvidence(ctx context.Context, in *artifact.ReportEvidenceRequest) (*artifact.EvidenceSummary, error) {
	return i.evidenceService().ReportEvidence(ctx, in)
}

// ListArtifactEvidence 返回 artifact 的最新证据摘要与可选历史。
func (i *ArtifactServiceImpl) ListArtifactEvidence(ctx context.Context, in *artifact.ListArtifactEvidenceRequest) (*artifact.ArtifactEvidenceBundle, error) {
	return i.evidenceService().ListArtifactEvidence(ctx, in)
}

// CreateEvidenceUploadURL 为证据报告对象生成上传预签名 URL。
func (i *ArtifactServiceImpl) CreateEvidenceUploadURL(ctx context.Context, in *artifact.CreateEvidenceUploadURLRequest) (*artifact.CreateEvidenceUploadURLResponse, error) {
	return i.evidenceService().CreateEvidenceUploadURL(ctx, in)
}

// GetEvidenceReportURL 返回证据报告的短时读取 URL。
func (i *ArtifactServiceImpl) GetEvidenceReportURL(ctx context.Context, in *artifact.GetEvidenceReportURLRequest) (*artifact.EvidenceReportURLResponse, error) {
	return i.evidenceService().GetEvidenceReportURL(ctx, in)
}

// OpenEvidenceReport 打开证据主报告的对象流。
func (i *ArtifactServiceImpl) OpenEvidenceReport(ctx context.Context, evidenceID string) (io.ReadCloser, string, int64, artifact.EvidenceMeta, error) {
	return i.evidenceService().OpenEvidenceReport(ctx, evidenceID)
}

// OpenEvidenceReportNamed 按报告名打开证据报告的对象流。
func (i *ArtifactServiceImpl) OpenEvidenceReportNamed(ctx context.Context, evidenceID, name string) (io.ReadCloser, string, int64, artifact.EvidenceMeta, error) {
	return i.evidenceService().OpenEvidenceReportNamed(ctx, evidenceID, name)
}

// RegisterPluginManifest 创建或更新插件 evidence 的 manifest 契约。
func (i *ArtifactServiceImpl) RegisterPluginManifest(ctx context.Context, in *artifact.RegisterPluginManifestRequest) (*artifact.PluginManifest, error) {
	return i.evidenceService().RegisterPluginManifest(ctx, in)
}

// QueryPluginManifests 按插件名、schema 等条件查询 manifest。
func (i *ArtifactServiceImpl) QueryPluginManifests(ctx context.Context, in *artifact.QueryPluginManifestsRequest) (*artifact.PluginManifestSet, error) {
	return i.evidenceService().QueryPluginManifests(ctx, in)
}

func (i *ArtifactServiceImpl) validatePluginEvidence(ctx context.Context, in *artifact.ReportEvidenceRequest) error {
	return i.evidenceService().ValidatePluginEvidence(ctx, in)
}

func (i *ArtifactServiceImpl) deleteEvidenceForArtifact(ctx context.Context, art *artifact.AppArtifact) {
	i.evidenceService().DeleteEvidenceForArtifact(ctx, art)
}

func (i *ArtifactServiceImpl) hardDeleteArtifactRow(ctx context.Context, art *artifact.AppArtifact) {
	i.evidenceService().HardDeleteArtifactRow(ctx, art)
}

func (i *ArtifactServiceImpl) gcOrphanEvidence(ctx context.Context, dryRun bool) (int, error) {
	return i.evidenceService().GCOrphanEvidence(ctx, dryRun)
}
