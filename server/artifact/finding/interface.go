// Package finding 是 Artifact Security 的 Findings 子域：负责 finding 快照、首见记录、
// 存量 baseline 以及按漏洞反查受影响 artifact。
package finding

import (
	"context"
	"time"

	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/shipdeck/server/artifact/artifact"
)

// APP_NAME 是 finding 领域的 IoC 组件名；使用 artifact_ 前缀避免与其它领域重名。
const APP_NAME = "artifact_finding"

// GetService 从 IoC 容器返回 finding 领域的 Service 实现。
func GetService() Service { return ioc.Controller().Get(APP_NAME).(Service) }

// EvidenceReader 是读取 artifact 证据聚合的跨域端口。
type EvidenceReader interface {
	// ListArtifactEvidence 通过 Evidence 子域读取 artifact 证据聚合。
	ListArtifactEvidence(ctx context.Context, in *artifact.ListArtifactEvidenceRequest) (*artifact.ArtifactEvidenceBundle, error)
}

// Service 定义 finding 领域对外提供的业务能力。
type Service interface {
	// QueryArtifactsByVulnerability 按 CVE/OSV/GHSA 从成功的 finding snapshot 反查受影响 artifact。
	QueryArtifactsByVulnerability(ctx context.Context, in *artifact.QueryArtifactsByVulnerabilityRequest) (*artifact.ArtifactVulnerabilityMatchSet, error)
	// CreateFindingBaseline 基于来源 artifact 的证据创建有期限的存量 finding baseline。
	CreateFindingBaseline(ctx context.Context, in *artifact.CreateFindingBaselineRequest) (*artifact.ArtifactFindingBaseline, error)
	// ListFindingBaselines 查询当前空间下的 finding baseline。
	ListFindingBaselines(ctx context.Context, in *artifact.QueryFindingBaselinesRequest) (*artifact.ArtifactFindingBaselineSet, error)
	// RevokeFindingBaseline 撤销指定 finding baseline。
	RevokeFindingBaseline(ctx context.Context, in *artifact.RevokeFindingBaselineRequest) (*artifact.ArtifactFindingBaseline, error)
	// ApplyFindingBaselines 用 active baseline 扣除已接受的存量 finding，得到质量评估的有效计数。
	ApplyFindingBaselines(ctx context.Context, art *artifact.AppArtifact, envID string, latest map[string]*artifact.EvidenceSummary, now time.Time) (map[string]*artifact.EvidenceSummary, []artifact.FindingBaselineSummary, map[artifact.EVIDENCE_KIND]artifact.FindingBaselineSummary, error)
	// EnsureFindingSnapshot 按 evidence 懒加载 finding 快照；已有快照直接复用。
	EnsureFindingSnapshot(ctx context.Context, ev *artifact.EvidenceSummary) (*artifact.ArtifactFindingSnapshot, error)
	// RecordFindingFirstSeen 以 evidence recorded_at 记录 fingerprint 的首次/最近出现时间。
	RecordFindingFirstSeen(ctx context.Context, snap *artifact.ArtifactFindingSnapshot, observedAt time.Time) error
}
