package api

import (
	"github.com/infraboard/shipdeck/server/mcenter/permission"
	"github.com/infraboard/shipdeck/server/mcenter/token/middleware"
	"github.com/infraboard/shipdeck/server/mdeploy/apprelease"

	restfulspec "github.com/emicklei/go-restful-openapi/v2"
	"github.com/emicklei/go-restful/v3"
	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/ioc/config/gorestful"
)

func init() {
	ioc.Api().Registry(&ApplicationReleaseRestfulApiHandler{})
}

type ApplicationReleaseRestfulApiHandler struct {
	ioc.ObjectImpl
	svc apprelease.Service
}

func (h *ApplicationReleaseRestfulApiHandler) Name() string { return apprelease.APP_NAME }

type ApplicationReleaseSet struct {
	Total int64                            `json:"total"`
	Items []*apprelease.ApplicationRelease `json:"items"`
}

type ApprovalTicketSet struct {
	Total int64                        `json:"total"`
	Items []*apprelease.ApprovalTicket `json:"items"`
}

func (h *ApplicationReleaseRestfulApiHandler) Init() error {
	h.svc = apprelease.GetService()
	tags := []string{"应用发布"}
	ws := gorestful.ObjectRouter(h)

	ws.Route(ws.POST("/track-runs/report").To(h.AttachTrackReport).
		Doc("套件插件把验证报告写回这一次运行").
		Notes("按 pipeline_task_id 找到进行中的发版单运行。报告属于该阶段，不写入制品证据。套件任务使用与证据上报相同的 CI Token。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowArtifactRead)).
		Metadata(middleware.OpenAPI(true)).
		Reads(apprelease.AttachTrackReportRequest{}).
		Writes(apprelease.ApplicationRelease{}).
		Returns(200, "OK", apprelease.ApplicationRelease{}))

	ws.Route(ws.GET("/{id}/track-runs/report-file").To(h.TrackReportFileURL).
		Doc("打开这一次验证运行的报告文件").
		Notes("按 pipeline_task_id 找到该发版单上的运行。osf:// 返回短时地址，http(s) 原样返回。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployReleaseRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.PathParameter("id", "发版单 Id")).
		Param(restful.QueryParameter("pipeline_task_id", "这一次运行的任务 Id").DataType("string").Required(true)).
		Writes(apprelease.TrackReportFileURLResponse{}).
		Returns(200, "OK", apprelease.TrackReportFileURLResponse{}))

	ws.Route(ws.GET("/catalog").To(h.GetCatalog).
		Doc("应用发布字典").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployReleaseRead)).
		Metadata(middleware.OpenAPI(true)).
		Writes(apprelease.ApplicationReleaseCatalog{}).
		Returns(200, "OK", apprelease.ApplicationReleaseCatalog{}))

	ws.Route(ws.GET("/suggest-path").To(h.SuggestPath).
		Doc("按路径档软建议环境序（HotfixPathPolicy；不强制）").
		Param(ws.QueryParameter("path_profile", "standard|hotfix").DataType("string")).
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployReleaseRead)).
		Metadata(middleware.OpenAPI(true)).
		Writes(apprelease.SuggestTargetPathResult{}).
		Returns(200, "OK", apprelease.SuggestTargetPathResult{}))

	ws.Route(ws.GET("/visible-environments").To(h.VisibleEnvironments).
		Doc("发版可见环境列表").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployReleaseRead)).
		Metadata(middleware.OpenAPI(true)).
		Writes(apprelease.VisibleEnvironmentSet{}).
		Returns(200, "OK", apprelease.VisibleEnvironmentSet{}))

	ws.Route(ws.GET("/cd-readiness").To(h.CDReadiness).
		Doc("CD 就绪（Hub 与 AI 同源）").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployReleaseRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(ws.QueryParameter("application_id", "应用 Id").DataType("string").Required(true)).
		Param(ws.QueryParameter("environment_id", "环境 Id（可选）").DataType("string")).
		Param(ws.QueryParameter("service_id", "服务 Id（可选）").DataType("string")).
		Writes(apprelease.CDReadinessSet{}).
		Returns(200, "OK", apprelease.CDReadinessSet{}))

	ws.Route(ws.GET("").To(h.Query).
		Doc("发版单列表").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployReleaseRead)).
		Metadata(middleware.OpenAPI(true)).
		Writes(ApplicationReleaseSet{}).
		Returns(200, "OK", ApplicationReleaseSet{}))

	ws.Route(ws.POST("").To(h.Create).
		Doc("创建发版单").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployReleaseWrite)).
		Metadata(middleware.OpenAPI(true)).
		Metadata(middleware.RequiredAudit(true)).
		Reads(apprelease.CreateApplicationReleaseRequest{}).
		Writes(apprelease.ApplicationRelease{}).
		Returns(200, "OK", apprelease.ApplicationRelease{}))

	ws.Route(ws.GET("/{id}/evidence-package").To(h.ExportComplianceEvidence).
		Doc("发版单合规证据包").
		Notes("按一次发版聚合只读证据：Release（含阶段 gate_snapshot / quality_eval / 验证轨 / 执行面）、审批单、绑定制品的当前证据摘要。不返回报告正文，不改变任何状态。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployReleaseRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.PathParameter("id", "发版单 Id")).
		Writes(apprelease.ComplianceEvidencePackage{}).
		Returns(200, "OK", apprelease.ComplianceEvidencePackage{}))

	ws.Route(ws.GET("/{id}").To(h.Describe).
		Doc("发版单详情（含水合执行面）").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployReleaseRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.PathParameter("id", "发版单 Id")).
		Writes(apprelease.ApplicationReleaseDetail{}).
		Returns(200, "OK", apprelease.ApplicationReleaseDetail{}))

	ws.Route(ws.PUT("/{id}").To(h.Update).
		Doc("更新发版单（draft 可改成员/路径；进行中仅展示字段）").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployReleaseWrite)).
		Metadata(middleware.OpenAPI(true)).
		Metadata(middleware.RequiredAudit(true)).
		Param(restful.PathParameter("id", "发版单 Id")).
		Reads(apprelease.UpdateApplicationReleaseRequest{}).
		Writes(apprelease.ApplicationRelease{}).
		Returns(200, "OK", apprelease.ApplicationRelease{}))

	ws.Route(ws.POST("/{id}/start").To(h.Start).
		Doc("开始发版单").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployReleaseWrite)).
		Metadata(middleware.OpenAPI(true)).
		Metadata(middleware.RequiredAudit(true)).
		Param(restful.PathParameter("id", "发版单 Id")).
		Writes(apprelease.ApplicationRelease{}).
		Returns(200, "OK", apprelease.ApplicationRelease{}))

	ws.Route(ws.POST("/{id}/stages/{stage_key}/init-pre-release").To(h.InitStagePreRelease).
		Doc("按正式槽一键初始化本环境会话要用的槽").
		Notes("环境 required_phases 含预发则克隆预发槽，含灰度则克隆持久灰度槽；正式槽必须已存在，只核对不新建。已有则跳过。不静默自动创建。会话里直接用这些槽。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployReleaseWrite)).
		Metadata(middleware.OpenAPI(true)).
		Metadata(middleware.RequiredAudit(true)).
		Param(restful.PathParameter("id", "发版单 Id")).
		Param(restful.PathParameter("stage_key", "阶段键")).
		Reads(apprelease.InitStagePreReleaseRequest{}).
		Writes(apprelease.InitStagePreReleaseResult{}).
		Returns(200, "OK", apprelease.InitStagePreReleaseResult{}))

	ws.Route(ws.POST("/{id}/stages/{stage_key}/bind-artifacts").To(h.BindArtifacts).
		Doc("绑定阶段制品").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployReleaseWrite)).
		Metadata(middleware.OpenAPI(true)).
		Metadata(middleware.RequiredAudit(true)).
		Param(restful.PathParameter("id", "发版单 Id")).
		Param(restful.PathParameter("stage_key", "阶段键")).
		Reads(apprelease.BindStageArtifactsRequest{}).
		Writes(apprelease.ApplicationRelease{}).
		Returns(200, "OK", apprelease.ApplicationRelease{}))

	ws.Route(ws.POST("/{id}/stages/{stage_key}/capture-baseline").To(h.CaptureBaseline).
		Doc("捕获回滚基线").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployReleaseWrite)).
		Metadata(middleware.OpenAPI(true)).
		Metadata(middleware.RequiredAudit(true)).
		Param(restful.PathParameter("id", "发版单 Id")).
		Param(restful.PathParameter("stage_key", "阶段键")).
		Reads(apprelease.CaptureBaselineRequest{}).
		Writes(apprelease.ApplicationRelease{}).
		Returns(200, "OK", apprelease.ApplicationRelease{}))

	ws.Route(ws.POST("/{id}/stages/{stage_key}/open-execution").To(h.OpenExecution).
		Doc("打开执行面（single Session / full_link Program）").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployReleaseWrite)).
		Metadata(middleware.OpenAPI(true)).
		Metadata(middleware.RequiredAudit(true)).
		Param(restful.PathParameter("id", "发版单 Id")).
		Param(restful.PathParameter("stage_key", "阶段键")).
		Reads(apprelease.OpenExecutionRequest{}).
		Writes(apprelease.ApplicationReleaseDetail{}).
		Returns(200, "OK", apprelease.ApplicationReleaseDetail{}))

	ws.Route(ws.POST("/{id}/stages/{stage_key}/request-promote").To(h.RequestPromote).
		Doc("触发制品晋升流水线（仅 RunPipeline；template_id 可省略并回落空间默认）").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployReleaseWrite)).
		Metadata(middleware.OpenAPI(true)).
		Metadata(middleware.RequiredAudit(true)).
		Param(restful.PathParameter("id", "发版单 Id")).
		Param(restful.PathParameter("stage_key", "源阶段键")).
		Reads(apprelease.RequestPromoteRequest{}).
		Writes(apprelease.ApplicationReleaseDetail{}).
		Returns(200, "OK", apprelease.ApplicationReleaseDetail{}))

	ws.Route(ws.POST("/{id}/stages/{stage_key}/advance").To(h.Advance).
		Doc("推进阶段（验证 / 通过）").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployReleaseWrite)).
		Metadata(middleware.OpenAPI(true)).
		Metadata(middleware.RequiredAudit(true)).
		Param(restful.PathParameter("id", "发版单 Id")).
		Param(restful.PathParameter("stage_key", "阶段键")).
		Reads(apprelease.AdvanceStageRequest{}).
		Writes(apprelease.ApplicationRelease{}).
		Returns(200, "OK", apprelease.ApplicationRelease{}))

	ws.Route(ws.POST("/{id}/stages/{stage_key}/retreat").To(h.Retreat).
		Doc("阶段打回").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployReleaseWrite)).
		Metadata(middleware.OpenAPI(true)).
		Metadata(middleware.RequiredAudit(true)).
		Param(restful.PathParameter("id", "发版单 Id")).
		Param(restful.PathParameter("stage_key", "阶段键")).
		Reads(apprelease.RetreatStageRequest{}).
		Writes(apprelease.ApplicationRelease{}).
		Returns(200, "OK", apprelease.ApplicationRelease{}))

	ws.Route(ws.GET("/{id}/stages/{stage_key}/tracks").To(h.ReadStageTracks).
		Doc("读某阶段验证轨（默认折叠为每主体最新一条；include_history=true 取完整运行记录）").
		Notes("详情首屏只下发焦点阶段的验证轨，且每条轨只留「每个主体最新一条未作废运行」（办结判据同源）。切焦点与「历次运行」回看都走这里按需取。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployReleaseRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.PathParameter("id", "发版单 Id")).
		Param(restful.PathParameter("stage_key", "阶段键")).
		Param(restful.QueryParameter("include_history", "true 时返回完整追加记录（含作废轮次）").DataType("boolean")).
		Writes(apprelease.StageTracksView{}).
		Returns(200, "OK", apprelease.StageTracksView{}))

	ws.Route(ws.PUT("/{id}/stages/{stage_key}/tracks").To(h.SetTracks).
		Doc("配置阶段验证轨（整表替换）").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployReleaseWrite)).
		Metadata(middleware.OpenAPI(true)).
		Metadata(middleware.RequiredAudit(true)).
		Param(restful.PathParameter("id", "发版单 Id")).
		Param(restful.PathParameter("stage_key", "阶段键")).
		Reads(apprelease.SetStageTracksRequest{}).
		Writes(apprelease.ApplicationRelease{}).
		Returns(200, "OK", apprelease.ApplicationRelease{}))

	ws.Route(ws.POST("/{id}/stages/{stage_key}/tracks/{track_key}/run").To(h.RunTrack).
		Doc("跑一条验证轨：已有证据则通过，否则启动套件验证").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployReleaseWrite)).
		Metadata(middleware.OpenAPI(true)).
		Metadata(middleware.RequiredAudit(true)).
		Param(restful.PathParameter("id", "发版单 Id")).
		Param(restful.PathParameter("stage_key", "阶段键")).
		Param(restful.PathParameter("track_key", "验证轨 key")).
		Reads(apprelease.RunStageTrackRequest{}).
		Writes(apprelease.ApplicationRelease{}).
		Returns(200, "OK", apprelease.ApplicationRelease{}))

	ws.Route(ws.POST("/{id}/stages/{stage_key}/tracks/{track_key}/decide").To(h.DecideTrack).
		Doc("决裁阶段验证轨（手工通过/跳过/失败）").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployReleaseWrite)).
		Metadata(middleware.OpenAPI(true)).
		Metadata(middleware.RequiredAudit(true)).
		Param(restful.PathParameter("id", "发版单 Id")).
		Param(restful.PathParameter("stage_key", "阶段键")).
		Param(restful.PathParameter("track_key", "验证轨 key")).
		Reads(apprelease.DecideStageTrackRequest{}).
		Writes(apprelease.ApplicationRelease{}).
		Returns(200, "OK", apprelease.ApplicationRelease{}))

	ws.Route(ws.POST("/{id}/stages/{stage_key}/admit").To(h.Admit).
		Doc("阶段准入通过（轻量审批）").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployReleaseWrite)).
		Metadata(middleware.RequiredAudit(true)).
		Param(restful.PathParameter("id", "发版单 Id")).
		Param(restful.PathParameter("stage_key", "阶段键")).
		Reads(apprelease.AdmitStageRequest{}).
		Writes(apprelease.ApplicationRelease{}).
		Returns(200, "OK", apprelease.ApplicationRelease{}))

	ws.Route(ws.POST("/{id}/stages/{stage_key}/reject-admission").To(h.RejectAdmission).
		Doc("阶段准入驳回").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployReleaseWrite)).
		Metadata(middleware.RequiredAudit(true)).
		Param(restful.PathParameter("id", "发版单 Id")).
		Param(restful.PathParameter("stage_key", "阶段键")).
		Reads(apprelease.RejectStageAdmissionRequest{}).
		Writes(apprelease.ApplicationRelease{}).
		Returns(200, "OK", apprelease.ApplicationRelease{}))

	ws.Route(ws.POST("/{id}/stages/{stage_key}/request-admission").To(h.RequestAdmission).
		Doc("申请阶段准入（确保 builtin ApprovalTicket pending）").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployReleaseWrite)).
		Metadata(middleware.OpenAPI(true)).
		Metadata(middleware.RequiredAudit(true)).
		Param(restful.PathParameter("id", "发版单 Id")).
		Param(restful.PathParameter("stage_key", "阶段键")).
		Writes(apprelease.ApplicationRelease{}).
		Returns(200, "OK", apprelease.ApplicationRelease{}))

	ws.Route(ws.GET("/approvals").To(h.QueryApprovals).
		Doc("发版准入审批单列表（待办/历史）").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployReleaseRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.QueryParameter("mine", "仅当前用户可批的待办（按环境 approver_roles；pending 排除禁自批创建人）").DataType("boolean")).
		Param(restful.QueryParameter("status", "状态过滤，可重复").DataType("string").AllowMultiple(true)).
		Writes(ApprovalTicketSet{}).
		Returns(200, "OK", ApprovalTicketSet{}))

	ws.Route(ws.POST("/approvals/{ticket_id}/admit").To(h.AdmitApproval).
		Doc("ApprovalTicket 通过（builtin）").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployReleaseWrite)).
		Metadata(middleware.RequiredAudit(true)).
		Param(restful.PathParameter("ticket_id", "审批单 Id")).
		Reads(apprelease.DecideApprovalTicketRequest{}).
		Writes(apprelease.ApplicationRelease{}).
		Returns(200, "OK", apprelease.ApplicationRelease{}))

	ws.Route(ws.POST("/approvals/{ticket_id}/reject").To(h.RejectApproval).
		Doc("ApprovalTicket 驳回（builtin）").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployReleaseWrite)).
		Metadata(middleware.RequiredAudit(true)).
		Param(restful.PathParameter("ticket_id", "审批单 Id")).
		Reads(apprelease.DecideApprovalTicketRequest{}).
		Writes(apprelease.ApplicationRelease{}).
		Returns(200, "OK", apprelease.ApplicationRelease{}))

	ws.Route(ws.POST("/approvals/webhook").To(h.WebhookDecideApproval).
		Doc("外部 Webhook 决裁 ApprovalTicket（免登录，靠空间 secret）").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(false)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.HeaderParameter("X-Approval-Webhook-Secret", "与空间 apprelease.approval_webhook_secret 一致").DataType("string")).
		Reads(apprelease.WebhookDecideApprovalRequest{}).
		Writes(apprelease.ApplicationRelease{}).
		Returns(200, "OK", apprelease.ApplicationRelease{}))

	ws.Route(ws.POST("/{id}/close").To(h.CloseRelease).
		Doc("关单").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployReleaseWrite)).
		Metadata(middleware.OpenAPI(true)).
		Metadata(middleware.RequiredAudit(true)).
		Param(restful.PathParameter("id", "发版单 Id")).
		Reads(apprelease.CloseApplicationReleaseRequest{}).
		Writes(apprelease.ApplicationRelease{}).
		Returns(200, "OK", apprelease.ApplicationRelease{}))

	ws.Route(ws.POST("/{id}/stages/{stage_key}/remediation").To(h.CreateRemediation).
		Doc("发起回滚补救").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployReleaseWrite)).
		Metadata(middleware.OpenAPI(true)).
		Metadata(middleware.RequiredAudit(true)).
		Param(restful.PathParameter("id", "发版单 Id")).
		Param(restful.PathParameter("stage_key", "阶段键")).
		Reads(apprelease.CreateRemediationRequest{}).
		Writes(apprelease.ReleaseRemediation{}).
		Returns(200, "OK", apprelease.ReleaseRemediation{}))

	ws.Route(ws.GET("/remediations/{rid}").To(h.DescribeRemediation).
		Doc("补救单详情").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployReleaseRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.PathParameter("rid", "补救单 Id")).
		Writes(apprelease.ReleaseRemediation{}).
		Returns(200, "OK", apprelease.ReleaseRemediation{}))

	ws.Route(ws.POST("/remediations/{rid}/members/{service_id}/rollback").To(h.RollbackMember).
		Doc("回滚补救成员").
		Notes("有制品/配置 Diff 时进程内调 RollbackDeployUnit；无 Diff 只恢复切流。须 mdeploy.deploy:rollback，不再第二张执行审批票。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployDeployRollback)).
		Metadata(middleware.OpenAPI(true)).
		Metadata(middleware.RequiredAudit(true)).
		Param(restful.PathParameter("rid", "补救单 Id")).
		Param(restful.PathParameter("service_id", "服务 Id")).
		Writes(apprelease.ReleaseRemediation{}).
		Returns(200, "OK", apprelease.ReleaseRemediation{}))

	ws.Route(ws.POST("/remediations/{rid}/complete").To(h.CompleteRemediation).
		Doc("办结补救").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployReleaseWrite)).
		Metadata(middleware.OpenAPI(true)).
		Metadata(middleware.RequiredAudit(true)).
		Param(restful.PathParameter("rid", "补救单 Id")).
		Writes(apprelease.ReleaseRemediation{}).
		Returns(200, "OK", apprelease.ReleaseRemediation{}))

	return nil
}
