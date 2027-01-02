package impl

import (
	"context"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/shipdeck/server/artifact/artifact"
	"github.com/infraboard/shipdeck/server/artifact/attestation"
)

func init() {
	ioc.Controller().Registry(&ServiceImpl{})
}

var _ attestation.Service = (*ServiceImpl)(nil)

// ServiceImpl 是该领域的 IoC 控制器实现。
type ServiceImpl struct {
	ioc.ObjectImpl
	evidence attestation.EvidenceReader
}

// Name 返回当前组件在 IoC 容器中的名称。
func (i *ServiceImpl) Name() string { return attestation.APP_NAME }

// NewService 构造脱离 IoC 的领域实现，供测试或显式装配使用。
func NewService(evidence attestation.EvidenceReader) attestation.Service {
	return &ServiceImpl{evidence: evidence}
}

// Query 查询 artifact 最新的 provenance / signature 验证状态。
func (i *ServiceImpl) Query(ctx context.Context, in *attestation.QueryAttestationRequest) (*attestation.AttestationView, error) {
	if in == nil || in.ArtifactId == "" {
		return nil, exception.NewBadRequest("artifact_id is required")
	}
	reader := i.evidence
	if reader == nil {
		reader = artifact.GetService()
	}
	bundle, err := reader.ListArtifactEvidence(ctx, &artifact.ListArtifactEvidenceRequest{
		ArtifactId: in.ArtifactId, Namespace: in.Namespace,
	})
	if err != nil {
		return nil, err
	}
	view := &attestation.AttestationView{ArtifactId: bundle.ArtifactId, Digest: bundle.Digest}
	if ev := bundle.Latest[string(artifact.EVIDENCE_PROVENANCE)]; ev != nil {
		view.Provenance = ev
		view.ProvenanceVerified = metricBool(ev.Metrics, "verified")
	}
	if ev := bundle.Latest[string(artifact.EVIDENCE_SIGNATURE)]; ev != nil {
		view.Signature = ev
		view.SignatureVerified = metricBool(ev.Metrics, "verified")
	}
	return view, nil
}

func metricBool(metrics map[string]any, key string) bool {
	if metrics == nil {
		return false
	}
	v, ok := metrics[key].(bool)
	return ok && v
}
