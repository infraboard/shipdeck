package api

import (
	"github.com/infraboard/shipdeck/server/flow/agent"
	"github.com/infraboard/shipdeck/server/flow/task"
	"github.com/infraboard/shipdeck/server/mcenter/token"

	"github.com/emicklei/go-restful/v3"
	"github.com/gin-gonic/gin/binding"
	"github.com/infraboard/mcube/v2/http/restful/response"
)

func (h *TaskRestfulApiHandler) RunTask(r *restful.Request, w *restful.Response) {
	req := task.NewTask(task.NewTaskSpec())

	err := r.ReadEntity(req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Namespace = tk.CurrentNamespace()
		req.RunBy = tk.UserName
	}

	ins, err := h.svc.RunTask(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, agent.AsAPIException(err))
		return
	}

	response.Success(w, ins)
}

func (h *TaskRestfulApiHandler) DescribeTask(r *restful.Request, w *restful.Response) {
	req := task.NewDescribeTaskRequest(r.PathParameter("id"))
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Namespace = tk.CurrentNamespace()
	}

	ins, err := h.svc.DescribeTask(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}

	response.Success(w, ins)
}

func (h *TaskRestfulApiHandler) QueryTask(r *restful.Request, w *restful.Response) {
	req := task.NewQueryTaskRequest()
	if err := binding.Query.Bind(r.Request, req); err != nil {
		response.Failed(w, err)
		return
	}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Namespace = tk.CurrentNamespace()
	}

	ins, err := h.svc.QueryTask(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}

	response.Success(w, &TaskSet{
		Total: ins.Total,
		Items: ins.Items,
	})
}

func (h *TaskRestfulApiHandler) QueryTaskAnalytics(r *restful.Request, w *restful.Response) {
	req := &task.QueryTaskAnalyticsRequest{}
	if err := binding.Query.Bind(r.Request, req); err != nil {
		response.Failed(w, err)
		return
	}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Namespace = tk.CurrentNamespace()
	}

	ins, err := h.svc.QueryTaskAnalytics(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *TaskRestfulApiHandler) CancelTask(r *restful.Request, w *restful.Response) {
	req := &task.CancelTaskRequest{}
	_ = r.ReadEntity(req)
	if req == nil {
		req = &task.CancelTaskRequest{}
	}
	req.TaskId = r.PathParameter("id")
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Namespace = tk.CurrentNamespace()
	}
	ins, err := h.svc.RequestCancel(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, agent.AsAPIException(err))
		return
	}
	response.Success(w, ins)
}
