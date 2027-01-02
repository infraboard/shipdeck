package api

import (
	"strconv"

	"github.com/emicklei/go-restful/v3"
	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/http/restful/response"

	"github.com/infraboard/shipdeck/server/artifact/artifact"
	"github.com/infraboard/shipdeck/server/artifact/sbom"
	"github.com/infraboard/shipdeck/server/mcenter/token"
)

// Handler 是该领域的 HTTP 适配器，只做请求解析、调用 Service 和响应转换。
type Handler struct{ svc sbom.Service }

// NewHandler 构造该领域的 HTTP handler。
func NewHandler(svc sbom.Service) *Handler { return &Handler{svc: svc} }

// QuerySBOMComponents 按名称、版本、purl、artifact 等条件查询 SBOM 组件命中。
func (h *Handler) QuerySBOMComponents(r *restful.Request, w *restful.Response) {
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

// IndexArtifactSBOM 根据 artifact 的 SBOM 证据重建规范化组件主数据与 artifact 关联。
func (h *Handler) IndexArtifactSBOM(r *restful.Request, w *restful.Response) {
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

// SBOMSecurity 处理“制品 SBOM 组件安全结论”的 HTTP 请求。
func (h *Handler) SBOMSecurity(r *restful.Request, w *restful.Response) {
	ctx := r.Request.Context()
	tk := token.GetTokenFromCtx(ctx)
	if tk == nil {
		response.Failed(w, exception.NewUnauthorized("authentication required"))
		return
	}
	out, err := h.svc.QueryArtifactSBOMSecurity(ctx, &artifact.QueryArtifactSBOMSecurityRequest{
		ArtifactId: r.PathParameter("id"), Namespace: tk.CurrentNamespace(),
	})
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}
