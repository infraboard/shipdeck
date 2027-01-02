package api

import (
	"github.com/emicklei/go-restful/v3"
	artifactsbomapi "github.com/infraboard/shipdeck/server/artifact/sbom/api"
)

// QuerySBOMComponents 处理“按 SBOM 组件反查制品”的 HTTP 请求，并委托给对应领域 api.Handler。
func (h *ArtifactRestfulApiHandler) QuerySBOMComponents(r *restful.Request, w *restful.Response) {
	artifactsbomapi.NewHandler(h.svc).QuerySBOMComponents(r, w)
}

// IndexArtifactSBOM 处理“重建制品 SBOM 组件索引”的 HTTP 请求，并委托给对应领域 api.Handler。
func (h *ArtifactRestfulApiHandler) IndexArtifactSBOM(r *restful.Request, w *restful.Response) {
	artifactsbomapi.NewHandler(h.svc).IndexArtifactSBOM(r, w)
}

// SBOMSecurity 处理“制品 SBOM 组件安全结论”的 HTTP 请求，并委托给对应领域 api.Handler。
func (h *ArtifactRestfulApiHandler) SBOMSecurity(r *restful.Request, w *restful.Response) {
	artifactsbomapi.NewHandler(h.svc).SBOMSecurity(r, w)
}
