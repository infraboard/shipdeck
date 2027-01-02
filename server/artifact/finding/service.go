// Package finding is the Artifact Security Findings read subdomain. It owns
// CVE/vulnerability-to-artifact lookup. Snapshot/baseline mutation is still
// being moved from artifact/impl in subsequent slices.
package finding

import (
	"context"
	"time"

	"github.com/infraboard/shipdeck/server/artifact/artifact"
)

type EvidenceReader interface {
	ListArtifactEvidence(ctx context.Context, in *artifact.ListArtifactEvidenceRequest) (*artifact.ArtifactEvidenceBundle, error)
}

type Service interface {
	QueryArtifactsByVulnerability(ctx context.Context, in *artifact.QueryArtifactsByVulnerabilityRequest) (*artifact.ArtifactVulnerabilityMatchSet, error)
	CreateFindingBaseline(ctx context.Context, in *artifact.CreateFindingBaselineRequest) (*artifact.ArtifactFindingBaseline, error)
	ListFindingBaselines(ctx context.Context, in *artifact.QueryFindingBaselinesRequest) (*artifact.ArtifactFindingBaselineSet, error)
	RevokeFindingBaseline(ctx context.Context, in *artifact.RevokeFindingBaselineRequest) (*artifact.ArtifactFindingBaseline, error)
	ApplyFindingBaselines(ctx context.Context, art *artifact.AppArtifact, envID string, latest map[string]*artifact.EvidenceSummary, now time.Time) (map[string]*artifact.EvidenceSummary, []artifact.FindingBaselineSummary, map[artifact.EVIDENCE_KIND]artifact.FindingBaselineSummary, error)
	EnsureFindingSnapshot(ctx context.Context, ev *artifact.EvidenceSummary) (*artifact.ArtifactFindingSnapshot, error)
	RecordFindingFirstSeen(ctx context.Context, snap *artifact.ArtifactFindingSnapshot, observedAt time.Time) error
}

type ServiceImpl struct {
	evidence EvidenceReader
}

func NewService() Service { return &ServiceImpl{} }

// NewServiceWithEvidence wires the evidence lookup port needed by baseline
// creation. Other finding operations do not require it.
func NewServiceWithEvidence(evidence EvidenceReader) Service {
	return &ServiceImpl{evidence: evidence}
}
