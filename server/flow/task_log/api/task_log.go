package api

import (
	tasklog "github.com/infraboard/shipdeck/server/flow/task_log"

	"github.com/emicklei/go-restful/v3"
	"github.com/infraboard/mcube/v2/http/request"
	"github.com/infraboard/mcube/v2/http/restful/response"
)

func (h *TaskLogRestfulApiHandler) QueryTaskLog(r *restful.Request, w *restful.Response) {
	req := tasklog.NewQueryTaskLogRequest(r.PathParameter("task_id"))
	req.PageRequest = *request.NewPageRequestFromHTTP(r.Request)

	set, err := h.svc.QueryTaskLog(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}

	response.Success(w, set)
}
