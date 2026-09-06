package api

import (
	"github.com/infraboard/shipdeck/server/flow/task"

	"github.com/emicklei/go-restful/v3"
	"github.com/infraboard/mcube/v2/http/restful/response"
)

func (h *TaskRestfulApiHandler) TaskCatalog(r *restful.Request, w *restful.Response) {
	response.Success(w, task.DefaultTaskCatalog())
}
