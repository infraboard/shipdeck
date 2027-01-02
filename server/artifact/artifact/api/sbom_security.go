package api

import (
	"github.com/emicklei/go-restful/v3"
	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/http/restful/response"

	"github.com/infraboard/shipdeck/server/artifact/artifact"
	"github.com/infraboard/shipdeck/server/mcenter/token"
)

// SBOMSecurity 返回 SBOM 组件列表与基于最新 finding snapshot 的组件级安全结论。
func (h *ArtifactRestfulApiHandler) SBOMSecurity(r *restful.Request, w *restful.Response) {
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
