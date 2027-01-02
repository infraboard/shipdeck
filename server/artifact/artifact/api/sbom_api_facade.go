package api

import (
	"github.com/emicklei/go-restful/v3"
	artifactsbomapi "github.com/infraboard/shipdeck/server/artifact/sbom/api"
)

func (h *ArtifactRestfulApiHandler) QuerySBOMComponents(r *restful.Request, w *restful.Response) {
	artifactsbomapi.NewHandler(h.svc).QuerySBOMComponents(r, w)
}

func (h *ArtifactRestfulApiHandler) IndexArtifactSBOM(r *restful.Request, w *restful.Response) {
	artifactsbomapi.NewHandler(h.svc).IndexArtifactSBOM(r, w)
}

func (h *ArtifactRestfulApiHandler) SBOMSecurity(r *restful.Request, w *restful.Response) {
	artifactsbomapi.NewHandler(h.svc).SBOMSecurity(r, w)
}
