// Package assessment 是 Artifact Security 的人工安全评估子域：
// 记录安全团队绑定到具体 artifact finding fingerprint 的有时限评估。
package assessment

import (
	"context"

	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/shipdeck/server/artifact/artifact"
)

// APP_NAME 是 assessment 领域的 IoC 组件名；使用 artifact_ 前缀避免与其它领域重名。
const APP_NAME = "artifact_assessment"

// GetService 从 IoC 容器返回 assessment 领域的 Service 实现。
func GetService() Service { return ioc.Controller().Get(APP_NAME).(Service) }

// Service 定义 assessment 领域对外提供的业务能力。
type Service interface {
	// CreateSBOMDisposition 为当前 SBOM finding fingerprint 创建 pending 状态的人工安全评估。
	CreateSBOMDisposition(ctx context.Context, in *artifact.CreateSBOMDispositionRequest) (*artifact.ArtifactSBOMFindingDisposition, error)
	// QuerySBOMDispositions 查询 artifact 的人工安全评估记录。
	QuerySBOMDispositions(ctx context.Context, in *artifact.QuerySBOMDispositionsRequest) (*artifact.ArtifactSBOMFindingDispositionSet, error)
	// ApproveSBOMDisposition 审批通过人工安全评估，使 active 评估生效。
	ApproveSBOMDisposition(ctx context.Context, in *artifact.ApproveSBOMDispositionRequest) (*artifact.ArtifactSBOMFindingDisposition, error)
	// RevokeSBOMDisposition 撤销一条人工安全评估。
	RevokeSBOMDisposition(ctx context.Context, in *artifact.RevokeSBOMDispositionRequest) (*artifact.ArtifactSBOMFindingDisposition, error)
}
