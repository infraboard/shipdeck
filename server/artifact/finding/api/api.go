package api

import (
	"context"

	"strconv"

	"github.com/emicklei/go-restful/v3"
	"github.com/infraboard/mcube/v2/http/restful/response"

	"github.com/infraboard/shipdeck/server/artifact/artifact"
	"github.com/infraboard/shipdeck/server/mcenter/token"
)

type Service interface {
	ListFindingBaselines(ctx context.Context, in *artifact.QueryFindingBaselinesRequest) (*artifact.ArtifactFindingBaselineSet, error)
	CreateFindingBaseline(ctx context.Context, in *artifact.CreateFindingBaselineRequest) (*artifact.ArtifactFindingBaseline, error)
	RevokeFindingBaseline(ctx context.Context, in *artifact.RevokeFindingBaselineRequest) (*artifact.ArtifactFindingBaseline, error)
}

type Handler struct{ svc Service }

func NewHandler(svc Service) *Handler { return &Handler{svc: svc} }

func (h *Handler) ListFindingBaselines(r *restful.Request, w *restful.Response) {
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

func (h *Handler) CreateFindingBaseline(r *restful.Request, w *restful.Response) {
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

func (h *Handler) RevokeFindingBaseline(r *restful.Request, w *restful.Response) {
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
