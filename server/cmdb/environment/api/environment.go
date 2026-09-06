package api

import (
	"github.com/infraboard/shipdeck/server/cmdb/environment"
	"github.com/infraboard/shipdeck/server/mcenter/token"

	"github.com/emicklei/go-restful/v3"
	"github.com/gin-gonic/gin/binding"
	"github.com/infraboard/mcube/v2/http/restful/response"
)

func (h *EnvironmentRestfulApiHandler) GetEnvironmentCatalog(r *restful.Request, w *restful.Response) {
	response.Success(w, environment.DefaultEnvironmentCatalog())
}

func (h *EnvironmentRestfulApiHandler) QueryEnvironment(r *restful.Request, w *restful.Response) {
	req := environment.NewQueryEnvironmentRequest()
	if err := binding.Query.Bind(r.Request, req); err != nil {
		response.Failed(w, err)
		return
	}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Namespace = tk.CurrentNamespace()
	}

	set, err := h.svc.QueryEnvironment(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, &EnvironmentSet{Total: set.Total, Items: set.Items})
}

func (h *EnvironmentRestfulApiHandler) DescribeEnvironment(r *restful.Request, w *restful.Response) {
	req := environment.NewDescribeEnvironmentRequest(r.PathParameter("id"))
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Namespace = tk.CurrentNamespace()
	}
	ins, err := h.svc.DescribeEnvironment(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *EnvironmentRestfulApiHandler) CreateEnvironment(r *restful.Request, w *restful.Response) {
	req := environment.NewCreateEnvironmentRequest()
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.CreateBy = tk.UserName
		req.Namespace = tk.CurrentNamespace()
	}

	ins, err := h.svc.CreateEnvironment(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *EnvironmentRestfulApiHandler) UpdateEnvironment(r *restful.Request, w *restful.Response) {
	req := environment.NewUpdateEnvironmentRequest(r.PathParameter("id"))
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	req.EnvironmentId = r.PathParameter("id")
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.UpdateBy = tk.UserName
		req.Namespace = tk.CurrentNamespace()
	}

	ins, err := h.svc.UpdateEnvironment(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *EnvironmentRestfulApiHandler) DeleteEnvironment(r *restful.Request, w *restful.Response) {
	req := environment.NewDeleteEnvironmentRequest(r.PathParameter("id"))
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Operator = tk.UserName
		req.Namespace = tk.CurrentNamespace()
	}

	ins, err := h.svc.DeleteEnvironment(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}
