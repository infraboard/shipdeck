package api

import (
	"io"
	"net/http"
	"strconv"

	"github.com/infraboard/shipdeck/server/artifact/artifact"
	"github.com/infraboard/shipdeck/server/mcenter/token"

	"github.com/emicklei/go-restful/v3"
	"github.com/gin-gonic/gin/binding"
	"github.com/infraboard/mcube/v2/http/restful/response"
)

func (h *ArtifactRestfulApiHandler) Catalog(r *restful.Request, w *restful.Response) {
	out, err := h.svc.Catalog(r.Request.Context())
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *ArtifactRestfulApiHandler) QueryAnalytics(r *restful.Request, w *restful.Response) {
	req := &artifact.QueryArtifactAnalyticsRequest{}
	if err := binding.Query.Bind(r.Request, req); err != nil {
		response.Failed(w, err)
		return
	}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Namespace = tk.CurrentNamespace()
	}
	ins, err := h.svc.QueryArtifactAnalytics(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *ArtifactRestfulApiHandler) Query(r *restful.Request, w *restful.Response) {
	req := artifact.NewQueryArtifactRequest()
	if err := binding.Query.Bind(r.Request, req); err != nil {
		response.Failed(w, err)
		return
	}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil && req.Namespace == "" {
		req.Namespace = tk.CurrentNamespace()
	}
	if v := r.QueryParameter("deployable"); v != "" {
		b, _ := strconv.ParseBool(v)
		req.Deployable = &b
	}
	if v := r.QueryParameter("pinned"); v != "" {
		b, _ := strconv.ParseBool(v)
		req.Pinned = &b
	}
	set, err := h.svc.QueryArtifact(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ArtifactSet{Total: set.Total, Items: set.Items})
}

func (h *ArtifactRestfulApiHandler) Create(r *restful.Request, w *restful.Response) {
	req := &artifact.CreateArtifactRequest{}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.CreateBy = tk.UserName
		if req.Namespace == "" {
			req.Namespace = tk.CurrentNamespace()
		}
	}
	out, err := h.svc.CreateArtifact(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *ArtifactRestfulApiHandler) Register(r *restful.Request, w *restful.Response) {
	req := &artifact.RegisterArtifactRequest{}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.CreateBy = tk.UserName
		if ns := tk.CurrentNamespace(); ns != "" {
			req.Namespace = ns
		}
	}
	out, err := h.svc.RegisterArtifact(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *ArtifactRestfulApiHandler) Describe(r *restful.Request, w *restful.Response) {
	req := artifact.NewDescribeArtifactRequest(r.PathParameter("id"))
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Namespace = tk.CurrentNamespace()
	}
	out, err := h.svc.DescribeArtifact(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *ArtifactRestfulApiHandler) Update(r *restful.Request, w *restful.Response) {
	req := &artifact.UpdateArtifactRequest{}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	req.ArtifactId = r.PathParameter("id")
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.UpdateBy = tk.UserName
		req.Namespace = tk.CurrentNamespace()
	}
	out, err := h.svc.UpdateArtifact(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *ArtifactRestfulApiHandler) Delete(r *restful.Request, w *restful.Response) {
	req := &artifact.DeleteArtifactRequest{ArtifactId: r.PathParameter("id")}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Namespace = tk.CurrentNamespace()
		req.Operator = tk.UserName
	}
	out, err := h.svc.DeleteArtifact(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *ArtifactRestfulApiHandler) Deprecate(r *restful.Request, w *restful.Response) {
	req := &artifact.ChangeStatusRequest{ArtifactId: r.PathParameter("id")}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Namespace = tk.CurrentNamespace()
		req.Operator = tk.UserName
	}
	out, err := h.svc.DeprecateArtifact(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *ArtifactRestfulApiHandler) Yank(r *restful.Request, w *restful.Response) {
	req := &artifact.ChangeStatusRequest{ArtifactId: r.PathParameter("id")}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Namespace = tk.CurrentNamespace()
		req.Operator = tk.UserName
	}
	out, err := h.svc.YankArtifact(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *ArtifactRestfulApiHandler) Pin(r *restful.Request, w *restful.Response) {
	req := &artifact.PinArtifactRequest{}
	_ = r.ReadEntity(req)
	req.ArtifactId = r.PathParameter("id")
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Namespace = tk.CurrentNamespace()
		req.Operator = tk.UserName
	}
	out, err := h.svc.PinArtifact(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *ArtifactRestfulApiHandler) GetRetention(r *restful.Request, w *restful.Response) {
	req := &artifact.GetRetentionPolicyRequest{
		EnvironmentId: r.QueryParameter("environment_id"),
	}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Namespace = tk.CurrentNamespace()
	}
	out, err := h.svc.GetRetentionPolicy(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *ArtifactRestfulApiHandler) UpdateRetention(r *restful.Request, w *restful.Response) {
	req := &artifact.UpdateRetentionPolicyRequest{}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.UpdateBy = tk.UserName
		if req.Namespace == "" {
			req.Namespace = tk.CurrentNamespace()
		}
	}
	out, err := h.svc.UpdateRetentionPolicy(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *ArtifactRestfulApiHandler) RunGC(r *restful.Request, w *restful.Response) {
	req := &artifact.RunGCRequest{}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Operator = tk.UserName
		if req.Namespace == "" {
			req.Namespace = tk.CurrentNamespace()
		}
	}
	out, err := h.svc.RunGC(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *ArtifactRestfulApiHandler) ReportEvidence(r *restful.Request, w *restful.Response) {
	kind := artifact.EVIDENCE_KIND(r.PathParameter("kind"))
	req := &artifact.ReportEvidenceRequest{}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	req.Kind = kind
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.CreateBy = tk.UserName
		// 强制使用 token 当前空间，禁止 body 伪造 namespace
		if ns := tk.CurrentNamespace(); ns != "" {
			req.Namespace = ns
		}
	}
	out, err := h.svc.ReportEvidence(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *ArtifactRestfulApiHandler) CreateEvidenceUploadURL(r *restful.Request, w *restful.Response) {
	req := &artifact.CreateEvidenceUploadURLRequest{}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		if ns := tk.CurrentNamespace(); ns != "" && req.Namespace == "" {
			req.Namespace = ns
		}
	}
	out, err := h.svc.CreateEvidenceUploadURL(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *ArtifactRestfulApiHandler) GetEvidenceReportURL(r *restful.Request, w *restful.Response) {
	req := &artifact.GetEvidenceReportURLRequest{
		EvidenceID: r.PathParameter("evidence_id"),
		Name:       r.QueryParameter("name"),
	}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Namespace = tk.CurrentNamespace()
	}
	out, err := h.svc.GetEvidenceReportURL(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *ArtifactRestfulApiHandler) GetEvidenceReport(r *restful.Request, w *restful.Response) {
	evidenceID := r.PathParameter("evidence_id")
	name := r.QueryParameter("name")
	redirect := r.QueryParameter("redirect") == "1" || r.QueryParameter("redirect") == "true"
	if redirect {
		out, err := h.svc.GetEvidenceReportURL(r.Request.Context(), &artifact.GetEvidenceReportURLRequest{
			EvidenceID: evidenceID,
			Name:       name,
		})
		if err != nil {
			response.Failed(w, err)
			return
		}
		http.Redirect(w.ResponseWriter, r.Request, out.URL, http.StatusFound)
		return
	}
	body, contentType, contentLength, _, err := h.svc.OpenEvidenceReportNamed(r.Request.Context(), evidenceID, name)
	if err != nil {
		response.Failed(w, err)
		return
	}
	defer body.Close()
	if contentType != "" {
		w.Header().Set("Content-Type", contentType)
	}
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Content-Security-Policy", "sandbox; default-src 'none'; style-src 'unsafe-inline'; img-src data: https: http:; script-src 'none'")
	if contentLength > 0 {
		w.Header().Set("Content-Length", strconv.FormatInt(contentLength, 10))
	}
	if _, err := io.Copy(w.ResponseWriter, body); err != nil {
		return
	}
}

func (h *ArtifactRestfulApiHandler) ListEvidence(r *restful.Request, w *restful.Response) {
	req := &artifact.ListArtifactEvidenceRequest{
		ArtifactId: r.PathParameter("id"),
		History:    r.QueryParameter("history") == "true" || r.QueryParameter("history") == "1",
	}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Namespace = tk.CurrentNamespace()
	}
	out, err := h.svc.ListArtifactEvidence(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *ArtifactRestfulApiHandler) ListQualityProfiles(r *restful.Request, w *restful.Response) {
	items, err := h.svc.ListQualityProfiles(r.Request.Context())
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, &QualityProfileSet{Items: items})
}

func (h *ArtifactRestfulApiHandler) GetQualityProfile(r *restful.Request, w *restful.Response) {
	out, err := h.svc.GetQualityProfile(r.Request.Context(), r.PathParameter("criticality"))
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *ArtifactRestfulApiHandler) UpdateQualityProfile(r *restful.Request, w *restful.Response) {
	req := &artifact.UpdateQualityProfileRequest{}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	req.Criticality = r.PathParameter("criticality")
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.UpdateBy = tk.UserName
	}
	out, err := h.svc.UpdateQualityProfile(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *ArtifactRestfulApiHandler) GetQualityEnvSettings(r *restful.Request, w *restful.Response) {
	req := &artifact.GetQualityEnvSettingsRequest{
		EnvironmentId: r.QueryParameter("environment_id"),
	}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Namespace = tk.CurrentNamespace()
	}
	out, err := h.svc.GetQualityEnvSettings(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *ArtifactRestfulApiHandler) UpdateQualityEnvSettings(r *restful.Request, w *restful.Response) {
	req := &artifact.UpdateQualityEnvSettingsRequest{}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.UpdateBy = tk.UserName
		if req.Namespace == "" {
			req.Namespace = tk.CurrentNamespace()
		}
	}
	out, err := h.svc.UpdateQualityEnvSettings(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *ArtifactRestfulApiHandler) DescribeSpaceQualityPolicy(r *restful.Request, w *restful.Response) {
	out, err := h.svc.DescribeSpaceQualityPolicy(r.Request.Context(), r.QueryParameter("namespace"))
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *ArtifactRestfulApiHandler) UpsertSpaceQualityPolicy(r *restful.Request, w *restful.Response) {
	req := &artifact.UpsertSpaceQualityPolicyRequest{}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.UpdateBy = tk.UserName
	}
	out, err := h.svc.UpsertSpaceQualityPolicy(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *ArtifactRestfulApiHandler) EvaluateQuality(r *restful.Request, w *restful.Response) {
	req := &artifact.EvaluateQualityRequest{}
	_ = r.ReadEntity(req)
	req.ArtifactId = r.PathParameter("id")
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		if req.Namespace == "" {
			req.Namespace = tk.CurrentNamespace()
		}
	}
	out, err := h.svc.EvaluateQuality(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *ArtifactRestfulApiHandler) EvaluateQualityGet(r *restful.Request, w *restful.Response) {
	req := &artifact.EvaluateQualityRequest{
		ArtifactId:    r.PathParameter("id"),
		EnvironmentId: r.QueryParameter("environment_id"),
		Criticality:   r.QueryParameter("criticality"),
	}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Namespace = tk.CurrentNamespace()
	}
	out, err := h.svc.EvaluateQuality(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *ArtifactRestfulApiHandler) BatchEvaluateQuality(r *restful.Request, w *restful.Response) {
	req := &artifact.BatchEvaluateQualityRequest{}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		if req.Namespace == "" {
			req.Namespace = tk.CurrentNamespace()
		}
	}
	out, err := h.svc.BatchEvaluateQuality(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *ArtifactRestfulApiHandler) ListQualityWaivers(r *restful.Request, w *restful.Response) {
	req := &artifact.QueryArtifactQualityWaiversRequest{
		ServiceId:     r.QueryParameter("service_id"),
		EnvironmentId: r.QueryParameter("environment_id"),
		Kind:          artifact.EVIDENCE_KIND(r.QueryParameter("kind")),
	}
	if v := r.QueryParameter("active_only"); v != "" {
		activeOnly, err := strconv.ParseBool(v)
		if err != nil {
			response.Failed(w, err)
			return
		}
		req.ActiveOnly = activeOnly
	}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Namespace = tk.CurrentNamespace()
	}
	out, err := h.svc.ListQualityWaivers(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *ArtifactRestfulApiHandler) CreateQualityWaiver(r *restful.Request, w *restful.Response) {
	req := &artifact.CreateArtifactQualityWaiverRequest{}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Namespace = tk.CurrentNamespace()
		req.CreatedBy = tk.UserName
	}
	out, err := h.svc.CreateQualityWaiver(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *ArtifactRestfulApiHandler) ApproveQualityWaiver(r *restful.Request, w *restful.Response) {
	req := &artifact.ApproveArtifactQualityWaiverRequest{Id: r.PathParameter("id")}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Namespace = tk.CurrentNamespace()
		req.ApprovedBy = tk.UserName
	}
	out, err := h.svc.ApproveQualityWaiver(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *ArtifactRestfulApiHandler) RevokeQualityWaiver(r *restful.Request, w *restful.Response) {
	req := &artifact.RevokeArtifactQualityWaiverRequest{Id: r.PathParameter("id")}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Namespace = tk.CurrentNamespace()
		req.RevokedBy = tk.UserName
	}
	out, err := h.svc.RevokeQualityWaiver(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *ArtifactRestfulApiHandler) ListFindingBaselines(r *restful.Request, w *restful.Response) {
	req := &artifact.QueryFindingBaselinesRequest{
		ServiceId:     r.QueryParameter("service_id"),
		EnvironmentId: r.QueryParameter("environment_id"),
		Kind:          artifact.EVIDENCE_KIND(r.QueryParameter("kind")),
	}
	if v := r.QueryParameter("active_only"); v != "" {
		activeOnly, err := strconv.ParseBool(v)
		if err != nil {
			response.Failed(w, err)
			return
		}
		req.ActiveOnly = activeOnly
	}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Namespace = tk.CurrentNamespace()
	}
	out, err := h.svc.ListFindingBaselines(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *ArtifactRestfulApiHandler) CreateFindingBaseline(r *restful.Request, w *restful.Response) {
	req := &artifact.CreateFindingBaselineRequest{}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Namespace = tk.CurrentNamespace()
		req.CreatedBy = tk.UserName
	}
	out, err := h.svc.CreateFindingBaseline(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *ArtifactRestfulApiHandler) RevokeFindingBaseline(r *restful.Request, w *restful.Response) {
	req := &artifact.RevokeFindingBaselineRequest{Id: r.PathParameter("id")}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Namespace = tk.CurrentNamespace()
		req.RevokedBy = tk.UserName
	}
	out, err := h.svc.RevokeFindingBaseline(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *ArtifactRestfulApiHandler) QuerySBOMComponents(r *restful.Request, w *restful.Response) {
	req := &artifact.QuerySBOMComponentsRequest{
		Name:          r.QueryParameter("name"),
		Version:       r.QueryParameter("version"),
		Purl:          r.QueryParameter("purl"),
		ServiceId:     r.QueryParameter("service_id"),
		EnvironmentId: r.QueryParameter("environment_id"),
		ArtifactId:    r.QueryParameter("artifact_id"),
	}
	if v := r.QueryParameter("limit"); v != "" {
		limit, err := strconv.Atoi(v)
		if err != nil {
			response.Failed(w, err)
			return
		}
		req.Limit = limit
	}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Namespace = tk.CurrentNamespace()
	}
	out, err := h.svc.QuerySBOMComponents(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *ArtifactRestfulApiHandler) IndexArtifactSBOM(r *restful.Request, w *restful.Response) {
	req := &artifact.IndexArtifactSBOMRequest{ArtifactId: r.PathParameter("id")}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Namespace = tk.CurrentNamespace()
	}
	out, err := h.svc.IndexArtifactSBOM(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *ArtifactRestfulApiHandler) CheckIACApply(r *restful.Request, w *restful.Response) {
	req := &artifact.CheckIACApplyRequest{ArtifactId: r.PathParameter("id")}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	req.ArtifactId = r.PathParameter("id")
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Namespace = tk.CurrentNamespace()
	}
	out, err := h.svc.CheckIACApply(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *ArtifactRestfulApiHandler) QueryPluginManifests(r *restful.Request, w *restful.Response) {
	req := &artifact.QueryPluginManifestsRequest{
		PluginName: r.QueryParameter("plugin_name"),
		Schema:     r.QueryParameter("schema"),
	}
	if v := r.QueryParameter("enabled"); v != "" {
		enabled, err := strconv.ParseBool(v)
		if err != nil {
			response.Failed(w, err)
			return
		}
		req.Enabled = &enabled
	}
	if v := r.QueryParameter("limit"); v != "" {
		limit, err := strconv.Atoi(v)
		if err != nil {
			response.Failed(w, err)
			return
		}
		req.Limit = limit
	}
	out, err := h.svc.QueryPluginManifests(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *ArtifactRestfulApiHandler) RegisterPluginManifest(r *restful.Request, w *restful.Response) {
	req := &artifact.RegisterPluginManifestRequest{}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.CreatedBy = tk.UserName
	}
	out, err := h.svc.RegisterPluginManifest(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}
