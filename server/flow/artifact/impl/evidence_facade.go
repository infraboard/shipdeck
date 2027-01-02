package impl

import (
	"context"
	"io"

	"github.com/infraboard/shipdeck/server/flow/artifact"
	artifactevidence "github.com/infraboard/shipdeck/server/flow/artifact/evidence"
)

func (i *ArtifactServiceImpl) evidenceService() artifactevidence.Service {
	return artifactevidence.NewServiceWithArtifactReader(i)
}

func (i *ArtifactServiceImpl) ReportEvidence(ctx context.Context, in *artifact.ReportEvidenceRequest) (*artifact.EvidenceSummary, error) {
	return i.evidenceService().ReportEvidence(ctx, in)
}

func (i *ArtifactServiceImpl) ListArtifactEvidence(ctx context.Context, in *artifact.ListArtifactEvidenceRequest) (*artifact.ArtifactEvidenceBundle, error) {
	return i.evidenceService().ListArtifactEvidence(ctx, in)
}

func (i *ArtifactServiceImpl) CreateEvidenceUploadURL(ctx context.Context, in *artifact.CreateEvidenceUploadURLRequest) (*artifact.CreateEvidenceUploadURLResponse, error) {
	return i.evidenceService().CreateEvidenceUploadURL(ctx, in)
}

func (i *ArtifactServiceImpl) GetEvidenceReportURL(ctx context.Context, in *artifact.GetEvidenceReportURLRequest) (*artifact.EvidenceReportURLResponse, error) {
	return i.evidenceService().GetEvidenceReportURL(ctx, in)
}

func (i *ArtifactServiceImpl) OpenEvidenceReport(ctx context.Context, evidenceID string) (io.ReadCloser, string, int64, artifact.EvidenceMeta, error) {
	return i.evidenceService().OpenEvidenceReport(ctx, evidenceID)
}

func (i *ArtifactServiceImpl) OpenEvidenceReportNamed(ctx context.Context, evidenceID, name string) (io.ReadCloser, string, int64, artifact.EvidenceMeta, error) {
	return i.evidenceService().OpenEvidenceReportNamed(ctx, evidenceID, name)
}

func (i *ArtifactServiceImpl) RegisterPluginManifest(ctx context.Context, in *artifact.RegisterPluginManifestRequest) (*artifact.PluginManifest, error) {
	return i.evidenceService().RegisterPluginManifest(ctx, in)
}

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
