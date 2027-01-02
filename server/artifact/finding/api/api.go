package api

import (
	"context"

	"strconv"

	"github.com/emicklei/go-restful/v3"
	"github.com/infraboard/mcube/v2/http/restful/response"

	"github.com/infraboard/shipdeck/server/artifact/artifact"
	"github.com/infraboard/shipdeck/server/mcenter/token"
)

// Service 是 finding HTTP 层依赖的领域能力集合。
type Service interface {
	// ListFindingBaselines 查询当前空间下的 finding baseline。
	ListFindingBaselines(ctx context.Context, in *artifact.QueryFindingBaselinesRequest) (*artifact.ArtifactFindingBaselineSet, error)
	// CreateFindingBaseline 基于来源 artifact 的证据创建有期限的存量 finding baseline。
	CreateFindingBaseline(ctx context.Context, in *artifact.CreateFindingBaselineRequest) (*artifact.ArtifactFindingBaseline, error)
	// RevokeFindingBaseline 撤销指定 finding baseline。
	RevokeFindingBaseline(ctx context.Context, in *artifact.RevokeFindingBaselineRequest) (*artifact.ArtifactFindingBaseline, error)
}

// Handler 是该领域的 HTTP 适配器，只做请求解析、调用 Service 和响应转换。
type Handler struct{ svc Service }

// NewHandler 构造该领域的 HTTP handler。
func NewHandler(svc Service) *Handler { return &Handler{svc: svc} }

// ListFindingBaselines 查询当前空间下的 finding baseline。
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

// CreateFindingBaseline 基于来源 artifact 的证据创建有期限的存量 finding baseline。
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

// RevokeFindingBaseline 撤销指定 finding baseline。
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
