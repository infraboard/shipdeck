package api

import (
	"github.com/infraboard/shipdeck/server/flow/job"
	"github.com/infraboard/shipdeck/server/mcenter/token"

	"github.com/emicklei/go-restful/v3"
	"github.com/gin-gonic/gin/binding"
	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/http/restful/response"
)

func (h *JobRestfulApiHandler) QueryRunnerCatalog(r *restful.Request, w *restful.Response) {
	req := job.NewQueryRunnerCatalogRequest()
	if err := binding.Query.Bind(r.Request, req); err != nil {
		response.Failed(w, err)
		return
	}

	set, err := h.svc.QueryRunnerCatalog(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, set)
}

func (h *JobRestfulApiHandler) GetJobEnumCatalog(r *restful.Request, w *restful.Response) {
	response.Success(w, job.DefaultEnumCatalog())
}

func (h *JobRestfulApiHandler) ListJobSubcategories(r *restful.Request, w *restful.Response) {
	req := job.NewListJobSubcategoriesRequest()
	if err := binding.Query.Bind(r.Request, req); err != nil {
		response.Failed(w, err)
		return
	}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Namespace = tk.CurrentNamespace()
	}

	set, err := h.svc.ListJobSubcategories(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, set)
}

func (h *JobRestfulApiHandler) QueryJob(r *restful.Request, w *restful.Response) {
	req := job.NewQueryJobRequest()
	if err := binding.Query.Bind(r.Request, req); err != nil {
		response.Failed(w, err)
		return
	}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Namespace = tk.CurrentNamespace()
	}

	set, err := h.svc.QueryJob(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}

	response.Success(w, &JobSet{
		Total: set.Total,
		Items: set.Items,
	})
}

func (h *JobRestfulApiHandler) DescribeJob(r *restful.Request, w *restful.Response) {
	req := job.NewDescribeJobRequest(r.PathParameter("id"))
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Namespace = tk.CurrentNamespace()
	}

	ins, err := h.svc.DescribeJob(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *JobRestfulApiHandler) CreateJob(r *restful.Request, w *restful.Response) {
	req := job.NewCreateJobRequest()
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.CreateBy = tk.UserName
		req.Namespace = tk.CurrentNamespace()
	}

	ins, err := h.svc.CreateJob(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *JobRestfulApiHandler) UpdateJob(r *restful.Request, w *restful.Response) {
	req := job.NewUpdateJobRequest(r.PathParameter("id"))
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	if req.JobId == "" {
		req.JobId = r.PathParameter("id")
	}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.UpdateBy = tk.UserName
		req.Namespace = tk.CurrentNamespace()
	}

	ins, err := h.svc.UpdateJob(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *JobRestfulApiHandler) ChangeJobStatus(r *restful.Request, w *restful.Response) {
	req := job.NewChangeJobStatusRequest(r.PathParameter("id"))
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	if req.JobId == "" {
		req.JobId = r.PathParameter("id")
	}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Operator = tk.UserName
		req.Namespace = tk.CurrentNamespace()
	}

	ins, err := h.svc.ChangeJobStatus(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *JobRestfulApiHandler) DeleteJob(r *restful.Request, w *restful.Response) {
	req := job.NewDeleteJobRequest("")
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, exception.NewBadRequest("parse body error, %s", err))
		return
	}
	if req.JobIdOrName == "" {
		response.Failed(w, exception.NewBadRequest("id_or_name is required"))
		return
	}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Namespace = tk.CurrentNamespace()
		req.Operator = tk.UserName
	}

	ins, err := h.svc.DeleteJob(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}
