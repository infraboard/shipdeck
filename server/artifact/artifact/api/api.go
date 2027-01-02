package api

import (
	"github.com/infraboard/shipdeck/server/artifact/artifact"
	artifactattestation "github.com/infraboard/shipdeck/server/artifact/attestation"
	"github.com/infraboard/shipdeck/server/mcenter/permission"
	"github.com/infraboard/shipdeck/server/mcenter/token/middleware"
	artifactexposure "github.com/infraboard/shipdeck/server/mdeploy/artifact_exposure"

	restfulspec "github.com/emicklei/go-restful-openapi/v2"
	"github.com/emicklei/go-restful/v3"
	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/ioc/config/gorestful"
)

func init() {
	ioc.Api().Registry(&ArtifactRestfulApiHandler{})
}

// ArtifactRestfulApiHandler 是 `/artifact` 顶层 HTTP handler。
type ArtifactRestfulApiHandler struct {
	ioc.ObjectImpl
	svc      artifact.Service
	exposure artifactexposure.Service
}

// Name 返回当前组件在 IoC 容器中的名称。
func (h *ArtifactRestfulApiHandler) Name() string { return artifact.APP_NAME }

// Init 初始化 artifact 核心服务、数据库迁移与幂等种子。
func (h *ArtifactRestfulApiHandler) Init() error {
	h.svc = artifact.GetService()
	h.exposure = artifactexposure.GetService()
	tags := []string{"应用制品"}
	ws := gorestful.ObjectRouter(h)

	// 静态 batch 路由必须在 /{id}/runtime-exposures 之前注册；只读暴露面接口用专用权限。
	ws.Route(ws.POST("/runtime-exposures/batch").To(h.RuntimeExposuresBatch).
		Doc("批量查询制品运行时暴露面").
		Notes("按 artifact_ids 或 digests 批量查询当前运行实例与入口。需 artifact_exposure:read 专用权限；namespace 来自当前空间。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployArtifactExposureRead)).
		Metadata(middleware.OpenAPI(true)).
		Reads(artifactexposure.BatchQueryRequest{}).
		Writes(artifactexposure.QueryResponse{}).
		Returns(200, "OK", artifactexposure.QueryResponse{}))
	ws.Route(ws.POST("/runtime-exposures/security-impact").To(h.SecurityImpact).
		Doc("按漏洞或 SBOM 组件查询运行时暴露面").
		Notes("vulnerability_id 与 component_* 二选一；返回命中的 artifact/digest 与现有 exposure QueryResponse。只匹配已索引数据，空结果不代表不受影响。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployArtifactExposureRead)).
		Metadata(middleware.OpenAPI(true)).
		Reads(ArtifactSecurityImpactRequest{}).
		Writes(ArtifactSecurityImpactResponse{}).
		Returns(200, "OK", ArtifactSecurityImpactResponse{}))
	ws.Route(ws.GET("/{id}/runtime-exposures").To(h.RuntimeExposures).
		Doc("查询制品运行时暴露面").
		Notes("按制品 digest 聚合当前运行实例、部署单元和入口；默认只读当前状态，不带实例明细。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployArtifactExposureRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.PathParameter("id", "制品 Id")).
		Param(restful.QueryParameter("include_instances", "是否返回实例明细").DataType("boolean")).
		Param(restful.QueryParameter("include_inactive", "是否包含非当前实例").DataType("boolean")).
		Param(restful.QueryParameter("environment_ids", "环境 Id，可重复或逗号分隔").DataType("string")).
		Param(restful.QueryParameter("page_number", "页码").DataType("integer")).
		Param(restful.QueryParameter("page_size", "每页条数").DataType("integer")).
		Writes(artifactexposure.QueryResponse{}).
		Returns(200, "OK", artifactexposure.QueryResponse{}))

	ws.Route(ws.GET("/catalog").To(h.Catalog).
		Doc("制品字典").
		Notes("制品字典。无筛选参数；返回枚举/选项供前端与集成方使用。需鉴权；API Key / PAT 须具备本接口权限（见 x-perm）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowArtifactRead)).
		Metadata(middleware.OpenAPI(true)).
		Writes(artifact.CatalogResponse{}).
		Returns(200, "OK", artifact.CatalogResponse{}))

	ws.Route(ws.GET("/analytics").To(h.QueryAnalytics).
		Doc("制品质量分析").
		Notes("按当前空间 available 最新版聚合门禁构成、六项缺检与差服务排行。需鉴权；API Key / PAT 须具备本接口权限（见 x-perm）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowArtifactRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.QueryParameter("window", "时间窗 24h|7d|30d").DataType("string")).
		Writes(artifact.ArtifactAnalytics{}).
		Returns(200, "OK", artifact.ArtifactAnalytics{}))

	ws.Route(ws.GET("/retention").To(h.GetRetention).
		Doc("环境制品清理策略").
		Notes("环境制品清理策略。需鉴权；API Key / PAT 须具备本接口权限（见 x-perm）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowArtifactRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.QueryParameter("environment_id", "环境 Id").DataType("string").Required(true)).
		Writes(artifact.ArtifactRetentionPolicy{}).
		Returns(200, "OK", artifact.ArtifactRetentionPolicy{}))

	ws.Route(ws.PUT("/retention").To(h.UpdateRetention).
		Doc("保存环境制品清理策略").
		Notes("保存环境制品清理策略。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowArtifactManage)).
		Reads(artifact.UpdateRetentionPolicyRequest{}).
		Writes(artifact.ArtifactRetentionPolicy{}).
		Returns(200, "OK", artifact.ArtifactRetentionPolicy{}))

	ws.Route(ws.POST("/gc").To(h.RunGC).
		Doc("执行环境制品清理").
		Notes("执行环境制品清理。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowArtifactManage)).
		Reads(artifact.RunGCRequest{}).
		Writes(artifact.RunGCResult{}).
		Returns(200, "OK", artifact.RunGCResult{}))

	ws.Route(ws.POST("/register").To(h.Register).
		Doc("登记制品（幂等）").
		Notes("CI/CD 在构建完成后调用本接口写入制品元数据。幂等键优先使用 digest（同一 digest 重复登记返回已有记录）；也可配合 service_id + tag。\n\n"+
			"典型字段：service_id、environment_id、type（如 image）、repository、tag、digest、uri。\n\n"+
			"登记成功后可继续调用「上报制品证据」补充扫描/测试结果，再按质量门禁决定是否可部署。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowArtifactRead)).
		Metadata(middleware.OpenAPI(true)).
		Reads(artifact.RegisterArtifactRequest{}).
		Writes(artifact.AppArtifact{}).
		Returns(200, "OK", artifact.AppArtifact{}))

	ws.Route(ws.POST("/evidence/upload-url").To(h.CreateEvidenceUploadURL).
		Doc("申请证据报告上传预签名").
		Notes("Agent 上传全文报告前调用。environment_id 必须为制品/证据所属环境（非 Agent env_name）。返回 osf:// raw_ref 与 PUT 预签名（Host=设施内网 address）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowArtifactRead)).
		Metadata(middleware.OpenAPI(true)).
		Reads(artifact.CreateEvidenceUploadURLRequest{}).
		Writes(artifact.CreateEvidenceUploadURLResponse{}).
		Returns(200, "OK", artifact.CreateEvidenceUploadURLResponse{}))

	ws.Route(ws.GET("/evidence/{evidence_id}/report-url").To(h.GetEvidenceReportURL).
		Doc("获取证据报告短时 URL").
		Notes("按 raw_ref（osf://）解析源环境设施，返回预签名 GET（Host=presign_endpoint||address）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowArtifactRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.PathParameter("evidence_id", "证据 Id")).
		Writes(artifact.EvidenceReportURLResponse{}).
		Returns(200, "OK", artifact.EvidenceReportURLResponse{}))

	ws.Route(ws.GET("/evidence/{evidence_id}/report").To(h.GetEvidenceReport).
		Doc("打开证据报告（控制面反代）").
		Notes("鉴权后由控制面从对象存储拉取并反代对象流。Query name 指定其中一份报告，空则打开主报告。Query redirect=1 时 302 到短时预签名。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowArtifactRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.PathParameter("evidence_id", "证据 Id")).
		Param(restful.QueryParameter("name", "报告稳定键；空则打开主报告").DataType("string")).
		Param(restful.QueryParameter("redirect", "1 则 302 到预签名 URL").DataType("string")).
		Returns(200, "OK", nil))

	ws.Route(ws.POST("/evidence/{kind}").To(h.ReportEvidence).
		Doc("上报制品证据").
		Notes("按路径 kind 上报一类证据（单元测试、覆盖率、SAST、镜像扫描等）。body 需带 digest 或 artifact_id 关联到已登记制品；部分 kind 另有分型字段（如 unit_test 的 passed/failed）。\n\n"+
			"可用 idempotency_key 避免重复写入；上报后会刷新该制品的证据摘要与质量评估。可带 raw_ref（osf://）；服务端可回填平台 report_uri。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowArtifactRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.PathParameter("kind", "证据类型：unit_test|coverage|code_quality|sast|sca|image_scan|sbom|signature|provenance|iac_plan|plugin|misc")).
		Reads(artifact.ReportEvidenceRequest{}).
		Writes(artifact.EvidenceSummary{}).
		Returns(200, "OK", artifact.EvidenceSummary{}))

	ws.Route(ws.GET("/quality-profiles").To(h.ListQualityProfiles).
		Doc("质量门禁档位列表").
		Notes("质量门禁档位列表。支持分页与筛选（见 Query 参数）。需鉴权；API Key / PAT 须具备本接口权限（见 x-perm）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowArtifactRead)).
		Metadata(middleware.OpenAPI(true)).
		Writes(QualityProfileSet{}).
		Returns(200, "OK", QualityProfileSet{}))

	ws.Route(ws.GET("/quality-profiles/{criticality}").To(h.GetQualityProfile).
		Doc("质量门禁档位详情").
		Notes("质量门禁档位详情。路径参数见 Path；部分字段可能按 Query 展开装配。需鉴权；API Key / PAT 须具备本接口权限（见 x-perm）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowArtifactRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.PathParameter("criticality", "critical|high|medium|low")).
		Writes(artifact.ArtifactQualityProfile{}).
		Returns(200, "OK", artifact.ArtifactQualityProfile{}))

	ws.Route(ws.PUT("/quality-profiles/{criticality}").To(h.UpdateQualityProfile).
		Doc("更新质量门禁档位阈值").
		Notes("更新质量门禁档位阈值。请求体字段见 Schema；成功返回资源对象。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowArtifactManage)).
		Param(restful.PathParameter("criticality", "critical|high|medium|low")).
		Reads(artifact.UpdateQualityProfileRequest{}).
		Writes(artifact.ArtifactQualityProfile{}).
		Returns(200, "OK", artifact.ArtifactQualityProfile{}))

	ws.Route(ws.GET("/quality-env-settings").To(h.GetQualityEnvSettings).
		Doc("环境质量门禁模式").
		Notes("环境质量门禁模式。需鉴权；API Key / PAT 须具备本接口权限（见 x-perm）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowArtifactRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.QueryParameter("environment_id", "环境 Id").DataType("string").Required(true)).
		Writes(artifact.ArtifactQualityEnvSettings{}).
		Returns(200, "OK", artifact.ArtifactQualityEnvSettings{}))

	ws.Route(ws.PUT("/quality-env-settings").To(h.UpdateQualityEnvSettings).
		Doc("保存环境质量门禁模式").
		Notes("保存环境质量门禁模式。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowArtifactManage)).
		Reads(artifact.UpdateQualityEnvSettingsRequest{}).
		Writes(artifact.ArtifactQualityEnvSettings{}).
		Returns(200, "OK", artifact.ArtifactQualityEnvSettings{}))

	ws.Route(ws.GET("/space-quality-policy").To(h.DescribeSpaceQualityPolicy).
		Doc("查询空间质量门禁策略").
		Notes("按 namespace 查询；无记录返回 mode=inherit。响应含 system_baseline 与 effective 供 UI 对照。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowArtifactRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.QueryParameter("namespace", "空间编码").DataType("string").Required(true)).
		Writes(artifact.SpaceQualityPolicy{}).
		Returns(200, "OK", artifact.SpaceQualityPolicy{}))

	ws.Route(ws.PUT("/space-quality-policy").To(h.UpsertSpaceQualityPolicy).
		Doc("创建或更新空间质量门禁策略").
		Notes("mode=inherit 沿用系统四档；mode=custom 须提供 profiles，默认不允许比系统更松。需空间管理权限。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMcenterNamespaceManage)).
		Reads(artifact.UpsertSpaceQualityPolicyRequest{}).
		Writes(artifact.SpaceQualityPolicy{}).
		Returns(200, "OK", artifact.SpaceQualityPolicy{}))

	ws.Route(ws.POST("/quality-eval/batch").To(h.BatchEvaluateQuality).
		Doc("批量评估制品质量门禁（列表/选版徽章）").
		Notes("一次传入多个 artifact_ids，按环境门禁档位批量返回轻量结论（result/blocked），用于列表徽章或选版。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowArtifactRead)).
		Metadata(middleware.OpenAPI(true)).
		Reads(artifact.BatchEvaluateQualityRequest{}).
		Writes(artifact.BatchEvaluateQualityResponse{}).
		Returns(200, "OK", artifact.BatchEvaluateQualityResponse{}))

	ws.Route(ws.GET("/quality-waivers").To(h.ListQualityWaivers).
		Doc("当前空间的质量门禁例外").
		Notes("查询质量门禁例外。默认返回历史；active_only=1 时只返回已批准、未撤销且未过期的例外。namespace 由当前会话决定。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowArtifactRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.QueryParameter("service_id", "服务 Id").DataType("string")).
		Param(restful.QueryParameter("environment_id", "环境 Id").DataType("string")).
		Param(restful.QueryParameter("kind", "证据类型，如 sast / sca / coverage").DataType("string")).
		Param(restful.QueryParameter("active_only", "只看生效中的例外").DataType("boolean")).
		Writes(artifact.ArtifactQualityWaiverSet{}).
		Returns(200, "OK", artifact.ArtifactQualityWaiverSet{}))

	ws.Route(ws.POST("/quality-waivers").To(h.CreateQualityWaiver).
		Doc("创建质量门禁例外").
		Notes("申请指定服务×环境×证据类型的有时限质量门禁例外（先 pending，另一名空间管理员 approve 后生效）。必填 owner、reason、expires_at，最长 90 天；留痕审计，不修改证据或阈值。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMcenterNamespaceManage)).
		Metadata(middleware.RequiredAudit(true)).
		Reads(artifact.CreateArtifactQualityWaiverRequest{}).
		Writes(artifact.ArtifactQualityWaiver{}).
		Returns(200, "OK", artifact.ArtifactQualityWaiver{}))

	ws.Route(ws.POST("/quality-waivers/{id}/approve").To(h.ApproveQualityWaiver).
		Doc("批准质量门禁例外").
		Notes("由另一名空间管理员批准待审批的质量门禁例外；不能自批，需空间管理权限并留痕审计。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMcenterNamespaceManage)).
		Metadata(middleware.RequiredAudit(true)).
		Param(restful.PathParameter("id", "例外 Id")).
		Writes(artifact.ArtifactQualityWaiver{}).
		Returns(200, "OK", artifact.ArtifactQualityWaiver{}))

	ws.Route(ws.POST("/quality-waivers/{id}/revoke").To(h.RevokeQualityWaiver).
		Doc("撤销质量门禁例外").
		Notes("立即撤销一条质量门禁例外。需要空间管理权限；留痕审计。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMcenterNamespaceManage)).
		Metadata(middleware.RequiredAudit(true)).
		Param(restful.PathParameter("id", "例外 Id")).
		Writes(artifact.ArtifactQualityWaiver{}).
		Returns(200, "OK", artifact.ArtifactQualityWaiver{}))

	ws.Route(ws.GET("/finding-baselines").To(h.ListFindingBaselines).
		Doc("当前空间的 Finding baseline").
		Notes("查询 SAST / SCA 的 finding baseline。默认返回历史；active_only=1 时只返回未撤销且未过期的基线。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowArtifactRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.QueryParameter("service_id", "服务 Id").DataType("string")).
		Param(restful.QueryParameter("environment_id", "环境 Id").DataType("string")).
		Param(restful.QueryParameter("kind", "证据类型：sast|sca").DataType("string")).
		Param(restful.QueryParameter("active_only", "只看生效中的基线").DataType("boolean")).
		Writes(artifact.ArtifactFindingBaselineSet{}).
		Returns(200, "OK", artifact.ArtifactFindingBaselineSet{}))

	ws.Route(ws.POST("/finding-baselines").To(h.CreateFindingBaseline).
		Doc("接受当前 finding 为基线").
		Notes("从 source_artifact_id 的最新成功 SAST / SCA 证据生成 finding baseline。需要空间管理权限；owner、reason、expires_at 必填；同一服务×环境×kind 同时只允许一个生效基线。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMcenterNamespaceManage)).
		Metadata(middleware.RequiredAudit(true)).
		Reads(artifact.CreateFindingBaselineRequest{}).
		Writes(artifact.ArtifactFindingBaseline{}).
		Returns(200, "OK", artifact.ArtifactFindingBaseline{}))

	ws.Route(ws.POST("/finding-baselines/{id}/revoke").To(h.RevokeFindingBaseline).
		Doc("撤销 Finding baseline").
		Notes("立即撤销一条 finding baseline，后续评估恢复按全量 finding 计数。需要空间管理权限；留痕审计。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMcenterNamespaceManage)).
		Metadata(middleware.RequiredAudit(true)).
		Param(restful.PathParameter("id", "基线 Id")).
		Writes(artifact.ArtifactFindingBaseline{}).
		Returns(200, "OK", artifact.ArtifactFindingBaseline{}))

	ws.Route(ws.GET("/sbom-components").To(h.QuerySBOMComponents).
		Doc("按 SBOM 组件反查制品").
		Notes("按组件名 / 版本 / PURL / 服务 / 环境 / 制品筛选 SBOM 组件索引，返回所在制品的上下文。namespace 来自当前会话；结果按组件名、版本、制品排序，limit 最大 500。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowArtifactRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.QueryParameter("name", "组件名称（精确）").DataType("string")).
		Param(restful.QueryParameter("version", "组件版本（精确）").DataType("string")).
		Param(restful.QueryParameter("purl", "Package URL（精确）").DataType("string")).
		Param(restful.QueryParameter("service_id", "服务 Id").DataType("string")).
		Param(restful.QueryParameter("environment_id", "环境 Id").DataType("string")).
		Param(restful.QueryParameter("artifact_id", "制品 Id").DataType("string")).
		Param(restful.QueryParameter("limit", "最多返回条数，默认 100，最大 500").DataType("integer")).
		Writes(artifact.SBOMComponentHitSet{}).
		Returns(200, "OK", artifact.SBOMComponentHitSet{}))

	ws.Route(ws.GET("/{id}/sbom-dispositions").To(h.QuerySBOMDispositions).
		Doc("查询 SBOM finding 人工安全评估").
		Notes("列出当前 artifact 的 SBOM finding 人工安全评估标签（pending/active/expired/revoked）；active_only=true 只回 active。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowArtifactRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.PathParameter("id", "制品 Id")).
		Param(restful.QueryParameter("active_only", "仅生效处置").DataType("boolean")).
		Writes(artifact.ArtifactSBOMFindingDispositionSet{}).
		Returns(200, "OK", artifact.ArtifactSBOMFindingDispositionSet{}))
	ws.Route(ws.POST("/{id}/sbom-dispositions").To(h.CreateSBOMDisposition).
		Doc("提交 SBOM finding 人工安全评估标签").
		Notes("对具体 artifact × component × finding_fingerprint 记录安全团队人工评估标签（warn / not_affected）；需 owner/reason/expires_at，须另一名空间管理员审批后才生效。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowArtifactManage)).
		Metadata(middleware.OpenAPI(true)).
		Reads(artifact.CreateSBOMDispositionRequest{}).
		Writes(artifact.ArtifactSBOMFindingDisposition{}).
		Returns(200, "OK", artifact.ArtifactSBOMFindingDisposition{}))
	ws.Route(ws.POST("/{id}/sbom-dispositions/{disposition_id}/approve").To(h.ApproveSBOMDisposition).
		Doc("审批 SBOM finding 人工安全评估标签").
		Notes("仅另一名空间管理员可审批；审批后 active 人工评估标签才影响 effective_verdict。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMcenterNamespaceManage)).
		Metadata(middleware.OpenAPI(true)).
		Writes(artifact.ArtifactSBOMFindingDisposition{}).
		Returns(200, "OK", artifact.ArtifactSBOMFindingDisposition{}))
	ws.Route(ws.POST("/{id}/sbom-dispositions/{disposition_id}/revoke").To(h.RevokeSBOMDisposition).
		Doc("撤销 SBOM finding 人工安全评估标签").
		Notes("撤销后立即不再影响 effective_verdict。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMcenterNamespaceManage)).
		Metadata(middleware.OpenAPI(true)).
		Writes(artifact.ArtifactSBOMFindingDisposition{}).
		Returns(200, "OK", artifact.ArtifactSBOMFindingDisposition{}))
	ws.Route(ws.GET("/{id}/attestation").To(h.AttestationStatus).
		Doc("查询制品来源与签名验证状态").
		Notes("返回最新 provenance / signature evidence summary 与 verified 布尔值。这是只读 attestation 状态，不进行验签。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowArtifactRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.PathParameter("id", "制品 Id")).
		Writes(artifactattestation.AttestationView{}).
		Returns(200, "OK", artifactattestation.AttestationView{}))
	ws.Route(ws.GET("/{id}/sbom-security").To(h.SBOMSecurity).
		Doc("制品 SBOM 组件安全结论").
		Notes("返回当前 SBOM 组件列表、基于最新 SCA/image_scan finding snapshot 的组件级 verdict、finding 明细、sbom_sha256 与 components_sha256；没有 snapshot 的组件为 unassessed。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowArtifactRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.PathParameter("id", "制品 Id")).
		Writes(artifact.ArtifactSBOMSecurityView{}).
		Returns(200, "OK", artifact.ArtifactSBOMSecurityView{}))
	ws.Route(ws.POST("/{id}/sbom-index").To(h.IndexArtifactSBOM).
		Doc("重建制品 SBOM 组件索引").
		Notes("按最新成功的 SBOM components Job 插件证据（schema devsecops/sbom_components@v1）重建该制品组件索引。没有插件证据时返回 400；不读原报告解析。需制品管理权限。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowArtifactManage)).
		Param(restful.PathParameter("id", "制品 Id")).
		Writes(artifact.SBOMIndexResult{}).
		Returns(200, "OK", artifact.SBOMIndexResult{}))

	ws.Route(ws.POST("/{id}/iac-apply-check").To(h.CheckIACApply).
		Doc("IaC apply 前置预检").
		Notes("apply Job 启动前调用：要求最新成功的 devsecops/iac_plan@v1 plugin evidence、plan_digest 与本次 plan 一致且质量门禁未 blocked；只返回决策，不执行 apply。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowArtifactRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.PathParameter("id", "制品 Id")).
		Reads(artifact.CheckIACApplyRequest{}).
		Writes(artifact.CheckIACApplyResponse{}).
		Returns(200, "OK", artifact.CheckIACApplyResponse{}))

	ws.Route(ws.GET("/plugin-manifests").To(h.QueryPluginManifests).
		Doc("Job 插件 manifest 列表").
		Notes("列出已注册的外部 Job 插件输出契约；可按 plugin_name / schema / enabled 过滤。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowArtifactRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.QueryParameter("plugin_name", "插件名").DataType("string")).
		Param(restful.QueryParameter("schema", "输出 schema").DataType("string")).
		Param(restful.QueryParameter("enabled", "只看启用 / 停用").DataType("boolean")).
		Param(restful.QueryParameter("limit", "最多返回条数").DataType("integer")).
		Writes(artifact.PluginManifestSet{}).
		Returns(200, "OK", artifact.PluginManifestSet{}))

	ws.Route(ws.POST("/plugin-manifests").To(h.RegisterPluginManifest).
		Doc("注册 / 更新 Job 插件 manifest").
		Notes("按 plugin_name + schema 幂等 upsert；manifest 声明允许的 metrics 键，plugin evidence 上报时校验。属平台级元数据。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMcenterSysconfigManage)).
		Metadata(middleware.RequiredAudit(true)).
		Reads(artifact.RegisterPluginManifestRequest{}).
		Writes(artifact.PluginManifest{}).
		Returns(200, "OK", artifact.PluginManifest{}))

	ws.Route(ws.GET("").To(h.Query).
		Doc("制品列表").
		Notes("制品列表。支持分页与筛选（见 Query 参数）。需鉴权；API Key / PAT 须具备本接口权限（见 x-perm）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowArtifactRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.QueryParameter("page_size", "页大小").DataType("integer")).
		Param(restful.QueryParameter("page_number", "页码").DataType("integer")).
		Param(restful.QueryParameter("environment_id", "环境 Id").DataType("string")).
		Param(restful.QueryParameter("service_id", "服务 Id").DataType("string")).
		Param(restful.QueryParameter("application_id", "应用 Id").DataType("string")).
		Param(restful.QueryParameter("status", "状态").DataType("string")).
		Param(restful.QueryParameter("variant", "变体").DataType("string")).
		Param(restful.QueryParameter("platform", "平台架构").DataType("string")).
		Param(restful.QueryParameter("type", "制品类型").DataType("string")).
		Param(restful.QueryParameter("slot", "槽位").DataType("string")).
		Param(restful.QueryParameter("build_id", "构建 Id").DataType("string")).
		Param(restful.QueryParameter("deployable", "是否可部署").DataType("boolean")).
		Param(restful.QueryParameter("pinned", "是否钉住").DataType("boolean")).
		Param(restful.QueryParameter("keywords", "关键词").DataType("string")).
		Param(restful.QueryParameter("window", "登记时间窗 24h|7d|30d").DataType("string")).
		Param(restful.QueryParameter("eval", "门禁结论 pass|warn|fail|off").DataType("string")).
		Param(restful.QueryParameter("missing", "缺某类成功证据 kind").DataType("string")).
		Param(restful.QueryParameter("criticality", "服务关键级").DataType("string")).
		Param(restful.QueryParameter("min_critical", "SCA 或镜像扫描 critical 下限").DataType("integer")).
		Param(restful.QueryParameter("min_high", "SCA 或镜像扫描 high 下限").DataType("integer")).
		Writes(ArtifactSet{}).
		Returns(200, "OK", ArtifactSet{}))

	ws.Route(ws.POST("").To(h.Create).
		Doc("创建/补录制品").
		Notes("创建/补录制品。请求体字段见 Schema；成功返回资源对象。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowArtifactManage)).
		Reads(artifact.CreateArtifactRequest{}).
		Writes(artifact.AppArtifact{}).
		Returns(200, "OK", artifact.AppArtifact{}))

	ws.Route(ws.GET("/{id}/evidence").To(h.ListEvidence).
		Doc("制品证据聚合").
		Notes("制品证据聚合。需鉴权；API Key / PAT 须具备本接口权限（见 x-perm）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowArtifactRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.PathParameter("id", "制品 Id")).
		Param(restful.QueryParameter("history", "是否返回历史").DataType("boolean")).
		Writes(artifact.ArtifactEvidenceBundle{}).
		Returns(200, "OK", artifact.ArtifactEvidenceBundle{}))

	ws.Route(ws.POST("/{id}/quality-eval").To(h.EvaluateQuality).
		Doc("评估制品质量门禁").
		Notes("按制品已上报证据与环境质量档位即时计算门禁结论。environment_id 空则用制品所属环境；criticality 可临时覆盖档位做预览。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowArtifactRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.PathParameter("id", "制品 Id")).
		Reads(artifact.EvaluateQualityRequest{}).
		Writes(artifact.ArtifactQualityEval{}).
		Returns(200, "OK", artifact.ArtifactQualityEval{}))

	ws.Route(ws.GET("/{id}/quality-eval").To(h.EvaluateQualityGet).
		Doc("获取制品质量门禁评估（即时计算）").
		Notes("获取制品质量门禁评估（即时计算）。需鉴权；API Key / PAT 须具备本接口权限（见 x-perm）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowArtifactRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.PathParameter("id", "制品 Id")).
		Param(restful.QueryParameter("environment_id", "环境 Id（可选）").DataType("string")).
		Param(restful.QueryParameter("criticality", "可选覆盖档位：critical|high|medium|low").DataType("string")).
		Writes(artifact.ArtifactQualityEval{}).
		Returns(200, "OK", artifact.ArtifactQualityEval{}))

	ws.Route(ws.GET("/{id}").To(h.Describe).
		Doc("制品详情").
		Notes("制品详情。路径参数见 Path；部分字段可能按 Query 展开装配。需鉴权；API Key / PAT 须具备本接口权限（见 x-perm）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowArtifactRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.PathParameter("id", "制品 Id")).
		Writes(artifact.AppArtifact{}).
		Returns(200, "OK", artifact.AppArtifact{}))

	ws.Route(ws.PUT("/{id}").To(h.Update).
		Doc("更新制品元数据").
		Notes("更新制品元数据。请求体字段见 Schema；成功返回资源对象。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowArtifactManage)).
		Param(restful.PathParameter("id", "制品 Id")).
		Reads(artifact.UpdateArtifactRequest{}).
		Writes(artifact.AppArtifact{}).
		Returns(200, "OK", artifact.AppArtifact{}))

	ws.Route(ws.DELETE("/{id}").To(h.Delete).
		Doc("删除制品").
		Notes("删除制品。请求体字段见 Schema；成功返回资源对象。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowArtifactManage)).
		Param(restful.PathParameter("id", "制品 Id")).
		Writes(artifact.AppArtifact{}).
		Returns(200, "OK", artifact.AppArtifact{}))

	ws.Route(ws.POST("/{id}/deprecate").To(h.Deprecate).
		Doc("弃用制品").
		Notes("弃用制品。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowArtifactManage)).
		Param(restful.PathParameter("id", "制品 Id")).
		Writes(artifact.AppArtifact{}).
		Returns(200, "OK", artifact.AppArtifact{}))

	ws.Route(ws.POST("/{id}/yank").To(h.Yank).
		Doc("下架制品").
		Notes("下架制品。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowArtifactManage)).
		Param(restful.PathParameter("id", "制品 Id")).
		Writes(artifact.AppArtifact{}).
		Returns(200, "OK", artifact.AppArtifact{}))

	ws.Route(ws.POST("/{id}/pin").To(h.Pin).
		Doc("钉住/取消钉住").
		Notes("钉住/取消钉住。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowArtifactManage)).
		Param(restful.PathParameter("id", "制品 Id")).
		Reads(artifact.PinArtifactRequest{}).
		Writes(artifact.AppArtifact{}).
		Returns(200, "OK", artifact.AppArtifact{}))

	return nil
}

// ArtifactSet 是制品列表响应集合。
type ArtifactSet struct {
	// Total：总数。
	Total int64 `json:"total" description:"总数"`
	// Items：列表项。
	Items []*artifact.AppArtifact `json:"items" description:"列表项"`
}
