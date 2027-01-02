package api

import (
	"github.com/emicklei/go-restful/v3"

	artifactassessmentapi "github.com/infraboard/shipdeck/server/artifact/assessment/api"
	artifactattestation "github.com/infraboard/shipdeck/server/artifact/attestation"
	artifactattestationapi "github.com/infraboard/shipdeck/server/artifact/attestation/api"
	artifactevidenceapi "github.com/infraboard/shipdeck/server/artifact/evidence/api"
	artifactfindingapi "github.com/infraboard/shipdeck/server/artifact/finding/api"
	artifactpolicy "github.com/infraboard/shipdeck/server/artifact/policy"
	artifactpolicyapi "github.com/infraboard/shipdeck/server/artifact/policy/api"
)

// QualityProfileSet remains in core API docs for compatibility; ownership is
// the Policy module's interface type.
type QualityProfileSet = artifactpolicy.QualityProfileSet

// QuerySBOMDispositions 处理“查询 SBOM finding 人工安全评估”的 HTTP 请求，并委托给对应领域 api.Handler。
func (h *ArtifactRestfulApiHandler) QuerySBOMDispositions(r *restful.Request, w *restful.Response) {
	artifactassessmentapi.NewHandler(h.svc).QuerySBOMDispositions(r, w)
}

// CreateSBOMDisposition 处理“提交 SBOM finding 人工安全评估标签”的 HTTP 请求，并委托给对应领域 api.Handler。
func (h *ArtifactRestfulApiHandler) CreateSBOMDisposition(r *restful.Request, w *restful.Response) {
	artifactassessmentapi.NewHandler(h.svc).CreateSBOMDisposition(r, w)
}

// ApproveSBOMDisposition 处理“审批 SBOM finding 人工安全评估标签”的 HTTP 请求，并委托给对应领域 api.Handler。
func (h *ArtifactRestfulApiHandler) ApproveSBOMDisposition(r *restful.Request, w *restful.Response) {
	artifactassessmentapi.NewHandler(h.svc).ApproveSBOMDisposition(r, w)
}

// RevokeSBOMDisposition 处理“撤销 SBOM finding 人工安全评估标签”的 HTTP 请求，并委托给对应领域 api.Handler。
func (h *ArtifactRestfulApiHandler) RevokeSBOMDisposition(r *restful.Request, w *restful.Response) {
	artifactassessmentapi.NewHandler(h.svc).RevokeSBOMDisposition(r, w)
}

// ListFindingBaselines 处理“当前空间的 Finding baseline”的 HTTP 请求，并委托给对应领域 api.Handler。
func (h *ArtifactRestfulApiHandler) ListFindingBaselines(r *restful.Request, w *restful.Response) {
	artifactfindingapi.NewHandler(h.svc).ListFindingBaselines(r, w)
}

// CreateFindingBaseline 处理“接受当前 finding 为基线”的 HTTP 请求，并委托给对应领域 api.Handler。
func (h *ArtifactRestfulApiHandler) CreateFindingBaseline(r *restful.Request, w *restful.Response) {
	artifactfindingapi.NewHandler(h.svc).CreateFindingBaseline(r, w)
}

// RevokeFindingBaseline 处理“撤销 Finding baseline”的 HTTP 请求，并委托给对应领域 api.Handler。
func (h *ArtifactRestfulApiHandler) RevokeFindingBaseline(r *restful.Request, w *restful.Response) {
	artifactfindingapi.NewHandler(h.svc).RevokeFindingBaseline(r, w)
}

// ReportEvidence 处理“上报制品证据”的 HTTP 请求，并委托给对应领域 api.Handler。
func (h *ArtifactRestfulApiHandler) ReportEvidence(r *restful.Request, w *restful.Response) {
	artifactevidenceapi.NewHandler(h.svc).ReportEvidence(r, w)
}

// CreateEvidenceUploadURL 处理“申请证据报告上传预签名”的 HTTP 请求，并委托给对应领域 api.Handler。
func (h *ArtifactRestfulApiHandler) CreateEvidenceUploadURL(r *restful.Request, w *restful.Response) {
	artifactevidenceapi.NewHandler(h.svc).CreateEvidenceUploadURL(r, w)
}

// GetEvidenceReportURL 处理“获取证据报告短时 URL”的 HTTP 请求，并委托给对应领域 api.Handler。
func (h *ArtifactRestfulApiHandler) GetEvidenceReportURL(r *restful.Request, w *restful.Response) {
	artifactevidenceapi.NewHandler(h.svc).GetEvidenceReportURL(r, w)
}

// GetEvidenceReport 处理“打开证据报告（控制面反代）”的 HTTP 请求，并委托给对应领域 api.Handler。
func (h *ArtifactRestfulApiHandler) GetEvidenceReport(r *restful.Request, w *restful.Response) {
	artifactevidenceapi.NewHandler(h.svc).GetEvidenceReport(r, w)
}

// ListEvidence 处理“制品证据聚合”的 HTTP 请求，并委托给对应领域 api.Handler。
func (h *ArtifactRestfulApiHandler) ListEvidence(r *restful.Request, w *restful.Response) {
	artifactevidenceapi.NewHandler(h.svc).ListEvidence(r, w)
}

// QueryPluginManifests 处理“Job 插件 manifest 列表”的 HTTP 请求，并委托给对应领域 api.Handler。
func (h *ArtifactRestfulApiHandler) QueryPluginManifests(r *restful.Request, w *restful.Response) {
	artifactevidenceapi.NewHandler(h.svc).QueryPluginManifests(r, w)
}

// RegisterPluginManifest 处理“注册 / 更新 Job 插件 manifest”的 HTTP 请求，并委托给对应领域 api.Handler。
func (h *ArtifactRestfulApiHandler) RegisterPluginManifest(r *restful.Request, w *restful.Response) {
	artifactevidenceapi.NewHandler(h.svc).RegisterPluginManifest(r, w)
}

// ListQualityProfiles 处理“质量门禁档位列表”的 HTTP 请求，并委托给对应领域 api.Handler。
func (h *ArtifactRestfulApiHandler) ListQualityProfiles(r *restful.Request, w *restful.Response) {
	artifactpolicyapi.NewHandler(h.svc).ListQualityProfiles(r, w)
}

// GetQualityProfile 处理“质量门禁档位详情”的 HTTP 请求，并委托给对应领域 api.Handler。
func (h *ArtifactRestfulApiHandler) GetQualityProfile(r *restful.Request, w *restful.Response) {
	artifactpolicyapi.NewHandler(h.svc).GetQualityProfile(r, w)
}

// UpdateQualityProfile 处理“更新质量门禁档位阈值”的 HTTP 请求，并委托给对应领域 api.Handler。
func (h *ArtifactRestfulApiHandler) UpdateQualityProfile(r *restful.Request, w *restful.Response) {
	artifactpolicyapi.NewHandler(h.svc).UpdateQualityProfile(r, w)
}

// GetQualityEnvSettings 处理“环境质量门禁模式”的 HTTP 请求，并委托给对应领域 api.Handler。
func (h *ArtifactRestfulApiHandler) GetQualityEnvSettings(r *restful.Request, w *restful.Response) {
	artifactpolicyapi.NewHandler(h.svc).GetQualityEnvSettings(r, w)
}

// UpdateQualityEnvSettings 处理“保存环境质量门禁模式”的 HTTP 请求，并委托给对应领域 api.Handler。
func (h *ArtifactRestfulApiHandler) UpdateQualityEnvSettings(r *restful.Request, w *restful.Response) {
	artifactpolicyapi.NewHandler(h.svc).UpdateQualityEnvSettings(r, w)
}

// DescribeSpaceQualityPolicy 处理“查询空间质量门禁策略”的 HTTP 请求，并委托给对应领域 api.Handler。
func (h *ArtifactRestfulApiHandler) DescribeSpaceQualityPolicy(r *restful.Request, w *restful.Response) {
	artifactpolicyapi.NewHandler(h.svc).DescribeSpaceQualityPolicy(r, w)
}

// UpsertSpaceQualityPolicy 处理“创建或更新空间质量门禁策略”的 HTTP 请求，并委托给对应领域 api.Handler。
func (h *ArtifactRestfulApiHandler) UpsertSpaceQualityPolicy(r *restful.Request, w *restful.Response) {
	artifactpolicyapi.NewHandler(h.svc).UpsertSpaceQualityPolicy(r, w)
}

// EvaluateQuality 处理“评估制品质量门禁”的 HTTP 请求，并委托给对应领域 api.Handler。
func (h *ArtifactRestfulApiHandler) EvaluateQuality(r *restful.Request, w *restful.Response) {
	artifactpolicyapi.NewHandler(h.svc).EvaluateQuality(r, w)
}

// EvaluateQualityGet 处理“获取制品质量门禁评估（即时计算）”的 HTTP 请求，并委托给对应领域 api.Handler。
func (h *ArtifactRestfulApiHandler) EvaluateQualityGet(r *restful.Request, w *restful.Response) {
	artifactpolicyapi.NewHandler(h.svc).EvaluateQualityGet(r, w)
}

// BatchEvaluateQuality 处理“批量评估制品质量门禁（列表/选版徽章）”的 HTTP 请求，并委托给对应领域 api.Handler。
func (h *ArtifactRestfulApiHandler) BatchEvaluateQuality(r *restful.Request, w *restful.Response) {
	artifactpolicyapi.NewHandler(h.svc).BatchEvaluateQuality(r, w)
}

// ListQualityWaivers 处理“当前空间的质量门禁例外”的 HTTP 请求，并委托给对应领域 api.Handler。
func (h *ArtifactRestfulApiHandler) ListQualityWaivers(r *restful.Request, w *restful.Response) {
	artifactpolicyapi.NewHandler(h.svc).ListQualityWaivers(r, w)
}

// CreateQualityWaiver 处理“创建质量门禁例外”的 HTTP 请求，并委托给对应领域 api.Handler。
func (h *ArtifactRestfulApiHandler) CreateQualityWaiver(r *restful.Request, w *restful.Response) {
	artifactpolicyapi.NewHandler(h.svc).CreateQualityWaiver(r, w)
}

// ApproveQualityWaiver 处理“批准质量门禁例外”的 HTTP 请求，并委托给对应领域 api.Handler。
func (h *ArtifactRestfulApiHandler) ApproveQualityWaiver(r *restful.Request, w *restful.Response) {
	artifactpolicyapi.NewHandler(h.svc).ApproveQualityWaiver(r, w)
}

// RevokeQualityWaiver 处理“撤销质量门禁例外”的 HTTP 请求，并委托给对应领域 api.Handler。
func (h *ArtifactRestfulApiHandler) RevokeQualityWaiver(r *restful.Request, w *restful.Response) {
	artifactpolicyapi.NewHandler(h.svc).RevokeQualityWaiver(r, w)
}

// AttestationStatus 处理“查询制品来源与签名验证状态”的 HTTP 请求，并委托给对应领域 api.Handler。
func (h *ArtifactRestfulApiHandler) AttestationStatus(r *restful.Request, w *restful.Response) {
	artifactattestationapi.NewHandler(artifactattestation.GetService()).AttestationStatus(r, w)
}
