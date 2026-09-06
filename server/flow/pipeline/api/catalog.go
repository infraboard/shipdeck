package api

import (
	"github.com/infraboard/shipdeck/server/flow/pipeline"

	"github.com/emicklei/go-restful/v3"
	"github.com/infraboard/mcube/v2/http/restful/response"
)

func (h *PipelineRestfulApiHandler) PipelineTaskCatalog(r *restful.Request, w *restful.Response) {
	response.Success(w, pipeline.DefaultPipelineTaskCatalog())
}
