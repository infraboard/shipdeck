// Package evidence is the Artifact Security evidence subdomain: evidence
// report ingestion, read/bundle queries, report object storage and the plugin
// manifest contract used to validate plugin evidence.
package evidence

import (
	"context"
	"io"

	"github.com/infraboard/shipdeck/server/artifact/artifact"
)

type ArtifactReader interface {
	DescribeArtifact(ctx context.Context, in *artifact.DescribeArtifactRequest) (*artifact.AppArtifact, error)
}

type Service interface {
	ReportEvidence(ctx context.Context, in *artifact.ReportEvidenceRequest) (*artifact.EvidenceSummary, error)
	ListArtifactEvidence(ctx context.Context, in *artifact.ListArtifactEvidenceRequest) (*artifact.ArtifactEvidenceBundle, error)
	CreateEvidenceUploadURL(ctx context.Context, in *artifact.CreateEvidenceUploadURLRequest) (*artifact.CreateEvidenceUploadURLResponse, error)
	GetEvidenceReportURL(ctx context.Context, in *artifact.GetEvidenceReportURLRequest) (*artifact.EvidenceReportURLResponse, error)
	OpenEvidenceReport(ctx context.Context, evidenceID string) (io.ReadCloser, string, int64, artifact.EvidenceMeta, error)
	OpenEvidenceReportNamed(ctx context.Context, evidenceID, name string) (io.ReadCloser, string, int64, artifact.EvidenceMeta, error)
	RegisterPluginManifest(ctx context.Context, in *artifact.RegisterPluginManifestRequest) (*artifact.PluginManifest, error)
	QueryPluginManifests(ctx context.Context, in *artifact.QueryPluginManifestsRequest) (*artifact.PluginManifestSet, error)
	ValidatePluginEvidence(ctx context.Context, in *artifact.ReportEvidenceRequest) error
	DeleteEvidenceForArtifact(ctx context.Context, art *artifact.AppArtifact)
	HardDeleteArtifactRow(ctx context.Context, art *artifact.AppArtifact)
	GCOrphanEvidence(ctx context.Context, dryRun bool) (int, error)
}

type ServiceImpl struct {
	artifactReader ArtifactReader
}

func NewService() Service { return &ServiceImpl{} }

func NewServiceWithArtifactReader(reader ArtifactReader) Service {
	return &ServiceImpl{artifactReader: reader}
}
