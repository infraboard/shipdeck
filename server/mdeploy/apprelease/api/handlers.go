package api

import (
	"strconv"
	"strings"

	"github.com/infraboard/shipdeck/server/mcenter/token"
	"github.com/infraboard/shipdeck/server/mdeploy/apprelease"

	"github.com/emicklei/go-restful/v3"
	"github.com/gin-gonic/gin/binding"
	"github.com/infraboard/mcube/v2/http/restful/response"
)

// parseBoolQuery 解析布尔查询参数；缺省/无法识别时按 false（默认保守，不误开重读 ✓）。
func parseBoolQuery(raw string) bool {
	v, err := strconv.ParseBool(strings.TrimSpace(raw))
	return err == nil && v
}

// splitQueryList 兼容两种写法：`?service_ids=a,b` 与 `?service_ids=a&service_ids=b`。
func splitQueryList(values []string) []string {
	out := make([]string, 0, len(values))
	for _, raw := range values {
		for _, part := range strings.Split(raw, ",") {
			if v := strings.TrimSpace(part); v != "" {
				out = append(out, v)
			}
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func (h *ApplicationReleaseRestfulApiHandler) AttachTrackReport(r *restful.Request, w *restful.Response) {
	req := &apprelease.AttachTrackReportRequest{}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil && req.Namespace == "" {
		req.Namespace = tk.CurrentNamespace()
	}
	out, err := h.svc.AttachTrackReport(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *ApplicationReleaseRestfulApiHandler) TrackReportFileURL(r *restful.Request, w *restful.Response) {
	req := &apprelease.TrackReportFileURLRequest{
		ApplicationReleaseId: r.PathParameter("id"),
		PipelineTaskId:       r.QueryParameter("pipeline_task_id"),
	}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Namespace = tk.CurrentNamespace()
	}
	out, err := h.svc.TrackReportFileURL(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *ApplicationReleaseRestfulApiHandler) GetCatalog(r *restful.Request, w *restful.Response) {
	out, err := h.svc.Catalog(r.Request.Context())
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *ApplicationReleaseRestfulApiHandler) SuggestPath(r *restful.Request, w *restful.Response) {
	req := &apprelease.SuggestTargetPathRequest{
		PathProfile: apprelease.PATH_PROFILE(r.QueryParameter("path_profile")),
	}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Namespace = tk.CurrentNamespace()
	}
	out, err := h.svc.SuggestTargetPath(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *ApplicationReleaseRestfulApiHandler) VisibleEnvironments(r *restful.Request, w *restful.Response) {
	req := &apprelease.VisibleEnvironmentsRequest{}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Namespace = tk.CurrentNamespace()
	}
	out, err := h.svc.VisibleEnvironments(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *ApplicationReleaseRestfulApiHandler) CDReadiness(r *restful.Request, w *restful.Response) {
	req := &apprelease.CDReadinessRequest{
		ApplicationId:  r.QueryParameter("application_id"),
		EnvironmentId:  r.QueryParameter("environment_id"),
		ServiceId:      r.QueryParameter("service_id"),
		ServiceIds:     splitQueryList(r.QueryParameters("service_ids")),
		EnvironmentIds: splitQueryList(r.QueryParameters("environment_ids")),
	}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Namespace = tk.CurrentNamespace()
	}
	out, err := h.svc.CDReadiness(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *ApplicationReleaseRestfulApiHandler) Query(r *restful.Request, w *restful.Response) {
	req := apprelease.NewQueryApplicationReleaseRequest()
	if err := binding.Query.Bind(r.Request, req); err != nil {
		response.Failed(w, err)
		return
	}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Namespace = tk.CurrentNamespace()
	}
	set, err := h.svc.QueryApplicationRelease(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, &ApplicationReleaseSet{Total: set.Total, Items: set.Items})
}

func (h *ApplicationReleaseRestfulApiHandler) Create(r *restful.Request, w *restful.Response) {
	req := &apprelease.CreateApplicationReleaseRequest{}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.CreateBy = tk.UserName
		req.Namespace = tk.CurrentNamespace()
	}
	out, err := h.svc.CreateApplicationRelease(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *ApplicationReleaseRestfulApiHandler) Describe(r *restful.Request, w *restful.Response) {
	req := &apprelease.DescribeApplicationReleaseRequest{
		ApplicationReleaseId: r.PathParameter("id"),
		// 焦点阶段决定**只有哪个阶段**带验证轨（非焦点阶段点击时才走 StageTrackHistory 取）。
		StageKey: r.QueryParameter("stage_key"),
	}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Namespace = tk.CurrentNamespace()
	}
	out, err := h.svc.DescribeApplicationRelease(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *ApplicationReleaseRestfulApiHandler) ReadStageTracks(r *restful.Request, w *restful.Response) {
	req := &apprelease.StageTracksRequest{
		ApplicationReleaseId: r.PathParameter("id"),
		StageKey:             r.PathParameter("stage_key"),
		IncludeHistory:       parseBoolQuery(r.QueryParameter("include_history")),
	}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Namespace = tk.CurrentNamespace()
	}
	out, err := h.svc.ReadStageTracks(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *ApplicationReleaseRestfulApiHandler) Update(r *restful.Request, w *restful.Response) {
	req := &apprelease.UpdateApplicationReleaseRequest{}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	req.ApplicationReleaseId = r.PathParameter("id")
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Namespace = tk.CurrentNamespace()
		req.Operator = tk.UserName
	}
	out, err := h.svc.UpdateApplicationRelease(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *ApplicationReleaseRestfulApiHandler) Start(r *restful.Request, w *restful.Response) {
	req := &apprelease.StartApplicationReleaseRequest{ApplicationReleaseId: r.PathParameter("id")}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Namespace = tk.CurrentNamespace()
		req.Operator = tk.UserName
	}
	out, err := h.svc.StartApplicationRelease(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *ApplicationReleaseRestfulApiHandler) BindArtifacts(r *restful.Request, w *restful.Response) {
	req := &apprelease.BindStageArtifactsRequest{}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	req.ApplicationReleaseId = r.PathParameter("id")
	req.StageKey = r.PathParameter("stage_key")
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Namespace = tk.CurrentNamespace()
		req.Operator = tk.UserName
	}
	out, err := h.svc.BindStageArtifacts(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *ApplicationReleaseRestfulApiHandler) CaptureBaseline(r *restful.Request, w *restful.Response) {
	req := &apprelease.CaptureBaselineRequest{}
	_ = r.ReadEntity(req)
	req.ApplicationReleaseId = r.PathParameter("id")
	req.StageKey = r.PathParameter("stage_key")
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Namespace = tk.CurrentNamespace()
		req.Operator = tk.UserName
	}
	out, err := h.svc.CaptureBaseline(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *ApplicationReleaseRestfulApiHandler) InitStagePreRelease(r *restful.Request, w *restful.Response) {
	req := &apprelease.InitStagePreReleaseRequest{}
	_ = r.ReadEntity(req)
	req.ApplicationReleaseId = r.PathParameter("id")
	req.StageKey = r.PathParameter("stage_key")
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Namespace = tk.CurrentNamespace()
		req.Operator = tk.UserName
	}
	out, err := h.svc.InitStagePreRelease(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *ApplicationReleaseRestfulApiHandler) OpenExecution(r *restful.Request, w *restful.Response) {
	req := &apprelease.OpenExecutionRequest{}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	req.ApplicationReleaseId = r.PathParameter("id")
	req.StageKey = r.PathParameter("stage_key")
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Namespace = tk.CurrentNamespace()
		req.Operator = tk.UserName
	}
	if err := h.assertExecutorForStage(r.Request.Context(), req.ApplicationReleaseId, req.Namespace, req.StageKey); err != nil {
		response.Failed(w, err)
		return
	}
	out, err := h.svc.OpenExecution(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *ApplicationReleaseRestfulApiHandler) RequestPromote(r *restful.Request, w *restful.Response) {
	req := &apprelease.RequestPromoteRequest{}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	req.ApplicationReleaseId = r.PathParameter("id")
	req.StageKey = r.PathParameter("stage_key")
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Namespace = tk.CurrentNamespace()
		req.Operator = tk.UserName
	}
	out, err := h.svc.RequestPromote(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *ApplicationReleaseRestfulApiHandler) Advance(r *restful.Request, w *restful.Response) {
	req := &apprelease.AdvanceStageRequest{}
	_ = r.ReadEntity(req)
	req.ApplicationReleaseId = r.PathParameter("id")
	req.StageKey = r.PathParameter("stage_key")
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Namespace = tk.CurrentNamespace()
		req.Operator = tk.UserName
	}
	out, err := h.svc.AdvanceStage(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *ApplicationReleaseRestfulApiHandler) Retreat(r *restful.Request, w *restful.Response) {
	req := &apprelease.RetreatStageRequest{}
	_ = r.ReadEntity(req)
	req.ApplicationReleaseId = r.PathParameter("id")
	req.StageKey = r.PathParameter("stage_key")
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Namespace = tk.CurrentNamespace()
		req.Operator = tk.UserName
	}
	out, err := h.svc.RetreatStage(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *ApplicationReleaseRestfulApiHandler) SetTracks(r *restful.Request, w *restful.Response) {
	req := &apprelease.SetStageTracksRequest{}
	_ = r.ReadEntity(req)
	req.ApplicationReleaseId = r.PathParameter("id")
	req.StageKey = r.PathParameter("stage_key")
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Namespace = tk.CurrentNamespace()
		req.Operator = tk.UserName
	}
	out, err := h.svc.SetStageTracks(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *ApplicationReleaseRestfulApiHandler) RunTrack(r *restful.Request, w *restful.Response) {
	req := &apprelease.RunStageTrackRequest{}
	_ = r.ReadEntity(req)
	req.ApplicationReleaseId = r.PathParameter("id")
	req.StageKey = r.PathParameter("stage_key")
	req.TrackKey = r.PathParameter("track_key")
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Namespace = tk.CurrentNamespace()
		req.Operator = tk.UserName
	}
	out, err := h.svc.RunStageTrack(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *ApplicationReleaseRestfulApiHandler) DecideTrack(r *restful.Request, w *restful.Response) {
	req := &apprelease.DecideStageTrackRequest{}
	_ = r.ReadEntity(req)
	req.ApplicationReleaseId = r.PathParameter("id")
	req.StageKey = r.PathParameter("stage_key")
	req.TrackKey = r.PathParameter("track_key")
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Namespace = tk.CurrentNamespace()
		req.Operator = tk.UserName
	}
	out, err := h.svc.DecideStageTrack(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *ApplicationReleaseRestfulApiHandler) Admit(r *restful.Request, w *restful.Response) {
	req := &apprelease.AdmitStageRequest{}
	_ = r.ReadEntity(req)
	req.ApplicationReleaseId = r.PathParameter("id")
	req.StageKey = r.PathParameter("stage_key")
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Namespace = tk.CurrentNamespace()
		req.Operator = tk.UserName
	}
	if err := h.assertApproverForStage(r.Request.Context(), req.ApplicationReleaseId, req.Namespace, req.StageKey); err != nil {
		response.Failed(w, err)
		return
	}
	out, err := h.svc.AdmitStage(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *ApplicationReleaseRestfulApiHandler) RejectAdmission(r *restful.Request, w *restful.Response) {
	req := &apprelease.RejectStageAdmissionRequest{}
	_ = r.ReadEntity(req)
	req.ApplicationReleaseId = r.PathParameter("id")
	req.StageKey = r.PathParameter("stage_key")
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Namespace = tk.CurrentNamespace()
		req.Operator = tk.UserName
	}
	if err := h.assertApproverForStage(r.Request.Context(), req.ApplicationReleaseId, req.Namespace, req.StageKey); err != nil {
		response.Failed(w, err)
		return
	}
	out, err := h.svc.RejectStageAdmission(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *ApplicationReleaseRestfulApiHandler) RequestAdmission(r *restful.Request, w *restful.Response) {
	req := &apprelease.RequestAdmissionRequest{
		ApplicationReleaseId: r.PathParameter("id"),
		StageKey:             r.PathParameter("stage_key"),
	}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Namespace = tk.CurrentNamespace()
		req.Operator = tk.UserName
	}
	out, err := h.svc.RequestAdmission(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *ApplicationReleaseRestfulApiHandler) QueryApprovals(r *restful.Request, w *restful.Response) {
	req := apprelease.NewQueryApprovalTicketRequest()
	if err := binding.Query.Bind(r.Request, req); err != nil {
		response.Failed(w, err)
		return
	}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Namespace = tk.CurrentNamespace()
	}
	set, err := h.queryApprovalsMaybeMine(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, &ApprovalTicketSet{Total: set.Total, Items: set.Items})
}

func (h *ApplicationReleaseRestfulApiHandler) AdmitApproval(r *restful.Request, w *restful.Response) {
	req := &apprelease.DecideApprovalTicketRequest{}
	_ = r.ReadEntity(req)
	req.TicketId = r.PathParameter("ticket_id")
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Namespace = tk.CurrentNamespace()
		req.Operator = tk.UserName
	}
	if err := h.assertApproverForTicket(r.Request.Context(), req.TicketId, req.Namespace); err != nil {
		response.Failed(w, err)
		return
	}
	out, err := h.svc.AdmitApprovalTicket(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *ApplicationReleaseRestfulApiHandler) RejectApproval(r *restful.Request, w *restful.Response) {
	req := &apprelease.DecideApprovalTicketRequest{}
	_ = r.ReadEntity(req)
	req.TicketId = r.PathParameter("ticket_id")
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Namespace = tk.CurrentNamespace()
		req.Operator = tk.UserName
	}
	if err := h.assertApproverForTicket(r.Request.Context(), req.TicketId, req.Namespace); err != nil {
		response.Failed(w, err)
		return
	}
	out, err := h.svc.RejectApprovalTicket(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *ApplicationReleaseRestfulApiHandler) WebhookDecideApproval(r *restful.Request, w *restful.Response) {
	req := &apprelease.WebhookDecideApprovalRequest{}
	_ = r.ReadEntity(req)
	if secret := strings.TrimSpace(r.HeaderParameter("X-Approval-Webhook-Secret")); secret != "" {
		req.Secret = secret
	}
	out, err := h.svc.WebhookDecideApprovalTicket(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *ApplicationReleaseRestfulApiHandler) CloseRelease(r *restful.Request, w *restful.Response) {
	req := &apprelease.CloseApplicationReleaseRequest{}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	req.ApplicationReleaseId = r.PathParameter("id")
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Namespace = tk.CurrentNamespace()
		req.Operator = tk.UserName
	}
	out, err := h.svc.CloseApplicationRelease(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *ApplicationReleaseRestfulApiHandler) CreateRemediation(r *restful.Request, w *restful.Response) {
	req := &apprelease.CreateRemediationRequest{}
	_ = r.ReadEntity(req)
	req.ApplicationReleaseId = r.PathParameter("id")
	req.StageKey = r.PathParameter("stage_key")
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Namespace = tk.CurrentNamespace()
		req.CreateBy = tk.UserName
	}
	out, err := h.svc.CreateRemediation(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *ApplicationReleaseRestfulApiHandler) DescribeRemediation(r *restful.Request, w *restful.Response) {
	req := &apprelease.DescribeRemediationRequest{RemediationId: r.PathParameter("rid")}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Namespace = tk.CurrentNamespace()
	}
	out, err := h.svc.DescribeRemediation(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *ApplicationReleaseRestfulApiHandler) RollbackMember(r *restful.Request, w *restful.Response) {
	req := &apprelease.RollbackRemediationMemberRequest{
		RemediationId: r.PathParameter("rid"),
		ServiceId:     r.PathParameter("service_id"),
	}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Namespace = tk.CurrentNamespace()
		req.Operator = tk.UserName
	}
	out, err := h.svc.RollbackRemediationMember(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *ApplicationReleaseRestfulApiHandler) CompleteRemediation(r *restful.Request, w *restful.Response) {
	req := &apprelease.CompleteRemediationRequest{RemediationId: r.PathParameter("rid")}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Namespace = tk.CurrentNamespace()
		req.Operator = tk.UserName
	}
	out, err := h.svc.CompleteRemediation(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *ApplicationReleaseRestfulApiHandler) ExportComplianceEvidence(r *restful.Request, w *restful.Response) {
	req := &apprelease.ExportComplianceEvidenceRequest{ApplicationReleaseId: r.PathParameter("id")}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Namespace = tk.CurrentNamespace()
	}
	out, err := h.svc.ExportComplianceEvidence(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}
