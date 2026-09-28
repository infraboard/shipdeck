package api

import (
	"strings"

	"github.com/infraboard/shipdeck/server/flow/pipeline"

	"github.com/emicklei/go-restful/v3"
	"github.com/infraboard/mcube/v2/http/restful/response"
)

func (h *PipelineRestfulApiHandler) PipelineTaskCatalog(r *restful.Request, w *restful.Response) {
	response.Success(w, pipeline.DefaultPipelineTaskCatalog())
}

func (h *PipelineRestfulApiHandler) DescribeAdmissionStats(r *restful.Request, w *restful.Response) {
	ns := strings.TrimSpace(r.QueryParameter("namespace"))
	if ns == "" {
		ns = namespaceFromToken(r)
	}
	stats, err := h.svc.DescribeAdmissionStats(r.Request.Context(), ns)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, stats)
}
