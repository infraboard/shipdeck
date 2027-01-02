// Package attestation 是 Artifact Security 的 Attestation 只读子域：提供 artifact 的
// provenance / signature 验证状态视图；本包不执行密码学验签。
package attestation

import (
	"context"

	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/shipdeck/server/artifact/artifact"
)

// APP_NAME 是 attestation 领域的 IoC 组件名；使用 artifact_ 前缀避免与其它领域重名。
const APP_NAME = "artifact_attestation"

// GetService 从 IoC 容器返回 attestation 领域的 Service 实现。
func GetService() Service { return ioc.Controller().Get(APP_NAME).(Service) }

// EvidenceReader 是读取 artifact 证据聚合的跨域端口。
type EvidenceReader interface {
	// ListArtifactEvidence 通过 Evidence 子域读取 artifact 证据聚合。
	ListArtifactEvidence(ctx context.Context, in *artifact.ListArtifactEvidenceRequest) (*artifact.ArtifactEvidenceBundle, error)
}

// AttestationView 是 artifact 最新 provenance / signature 验证状态视图。
type AttestationView struct {
	// ArtifactId：所属 artifact Id。
	ArtifactId string `json:"artifact_id"`
	// Digest：内容摘要 digest。
	Digest string `json:"digest,omitempty"`
	// Provenance：最新 provenance 证据摘要。
	Provenance *artifact.EvidenceSummary `json:"provenance,omitempty"`
	// Signature：最新 signature 证据摘要。
	Signature *artifact.EvidenceSummary `json:"signature,omitempty"`
	// ProvenanceVerified：provenance 是否验证通过。
	ProvenanceVerified bool `json:"provenance_verified"`
	// SignatureVerified：signature 是否验证通过。
	SignatureVerified bool `json:"signature_verified"`
}

// Service 定义 attestation 领域对外提供的业务能力。
type Service interface {
	// Query 查询 artifact 最新的 provenance / signature 验证状态。
	Query(ctx context.Context, in *QueryAttestationRequest) (*AttestationView, error)
}

// QueryAttestationRequest 是 Attestation 只读查询输入。
type QueryAttestationRequest struct {
	// ArtifactId：所属 artifact Id。
	ArtifactId string `json:"-"`
	// Namespace：所属空间 code。
	Namespace string `json:"-"`
}
