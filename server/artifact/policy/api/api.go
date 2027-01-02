package api

import (
	"context"

	"strconv"

	"github.com/emicklei/go-restful/v3"
	"github.com/infraboard/mcube/v2/http/restful/response"

	"github.com/infraboard/shipdeck/server/artifact/artifact"
	"github.com/infraboard/shipdeck/server/artifact/policy"
	"github.com/infraboard/shipdeck/server/mcenter/token"
)

type Service interface {
	ListQualityProfiles(ctx context.Context) ([]*artifact.ArtifactQualityProfile, error)
	GetQualityProfile(ctx context.Context, criticality string) (*artifact.ArtifactQualityProfile, error)
	UpdateQualityProfile(ctx context.Context, in *artifact.UpdateQualityProfileRequest) (*artifact.ArtifactQualityProfile, error)
	GetQualityEnvSettings(ctx context.Context, in *artifact.GetQualityEnvSettingsRequest) (*artifact.ArtifactQualityEnvSettings, error)
	UpdateQualityEnvSettings(ctx context.Context, in *artifact.UpdateQualityEnvSettingsRequest) (*artifact.ArtifactQualityEnvSettings, error)
	DescribeSpaceQualityPolicy(ctx context.Context, nsCode string) (*artifact.SpaceQualityPolicy, error)
	UpsertSpaceQualityPolicy(ctx context.Context, in *artifact.UpsertSpaceQualityPolicyRequest) (*artifact.SpaceQualityPolicy, error)
	EvaluateQuality(ctx context.Context, in *artifact.EvaluateQualityRequest) (*artifact.ArtifactQualityEval, error)
	BatchEvaluateQuality(ctx context.Context, in *artifact.BatchEvaluateQualityRequest) (*artifact.BatchEvaluateQualityResponse, error)
	ListQualityWaivers(ctx context.Context, in *artifact.QueryArtifactQualityWaiversRequest) (*artifact.ArtifactQualityWaiverSet, error)
	CreateQualityWaiver(ctx context.Context, in *artifact.CreateArtifactQualityWaiverRequest) (*artifact.ArtifactQualityWaiver, error)
	ApproveQualityWaiver(ctx context.Context, in *artifact.ApproveArtifactQualityWaiverRequest) (*artifact.ArtifactQualityWaiver, error)
	RevokeQualityWaiver(ctx context.Context, in *artifact.RevokeArtifactQualityWaiverRequest) (*artifact.ArtifactQualityWaiver, error)
}

type Handler struct{ svc Service }

func NewHandler(svc Service) *Handler { return &Handler{svc: svc} }

func (h *Handler) ListQualityProfiles(r *restful.Request, w *restful.Response) {
	items, err := h.svc.ListQualityProfiles(r.Request.Context())
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, &policy.QualityProfileSet{Items: items})
}

func (h *Handler) GetQualityProfile(r *restful.Request, w *restful.Response) {
	out, err := h.svc.GetQualityProfile(r.Request.Context(), r.PathParameter("criticality"))
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *Handler) UpdateQualityProfile(r *restful.Request, w *restful.Response) {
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

func (h *Handler) GetQualityEnvSettings(r *restful.Request, w *restful.Response) {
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

func (h *Handler) UpdateQualityEnvSettings(r *restful.Request, w *restful.Response) {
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

func (h *Handler) DescribeSpaceQualityPolicy(r *restful.Request, w *restful.Response) {
	out, err := h.svc.DescribeSpaceQualityPolicy(r.Request.Context(), r.QueryParameter("namespace"))
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *Handler) UpsertSpaceQualityPolicy(r *restful.Request, w *restful.Response) {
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

func (h *Handler) EvaluateQuality(r *restful.Request, w *restful.Response) {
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

func (h *Handler) EvaluateQualityGet(r *restful.Request, w *restful.Response) {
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

func (h *Handler) BatchEvaluateQuality(r *restful.Request, w *restful.Response) {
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

func (h *Handler) ListQualityWaivers(r *restful.Request, w *restful.Response) {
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

func (h *Handler) CreateQualityWaiver(r *restful.Request, w *restful.Response) {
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

func (h *Handler) ApproveQualityWaiver(r *restful.Request, w *restful.Response) {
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

func (h *Handler) RevokeQualityWaiver(r *restful.Request, w *restful.Response) {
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
