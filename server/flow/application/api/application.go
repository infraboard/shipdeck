package api

import (
	"github.com/infraboard/shipdeck/server/flow/application"
	"github.com/infraboard/shipdeck/server/mcenter/token"
	"strconv"

	"github.com/emicklei/go-restful/v3"
	"github.com/gin-gonic/gin/binding"
	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/http/restful/response"
)

func (h *ApplicationRestfulApiHandler) Catalog(r *restful.Request, w *restful.Response) {
	response.Success(w, application.DefaultCatalog())
}

func (h *ApplicationRestfulApiHandler) QueryApplication(r *restful.Request, w *restful.Response) {
	req := application.NewQueryApplicationRequest()
	if err := binding.Query.Bind(r.Request, req); err != nil {
		response.Failed(w, err)
		return
	}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Namespace = tk.CurrentNamespace()
	}

	set, err := h.svc.QueryApplication(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, &ApplicationSet{
		Total: set.Total,
		Items: set.Items,
	})
}

func (h *ApplicationRestfulApiHandler) DescribeApplication(r *restful.Request, w *restful.Response) {
	req := application.NewDescribeApplicationRequest(r.PathParameter("id"))
	if withServices := r.QueryParameter("with_services"); withServices != "" {
		req.WithServices, _ = strconv.ParseBool(withServices)
	}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Namespace = tk.CurrentNamespace()
	}

	ins, err := h.svc.DescribeApplication(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *ApplicationRestfulApiHandler) CreateApplication(r *restful.Request, w *restful.Response) {
	req := application.NewCreateApplicationRequest()
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.CreateBy = tk.UserName
		req.Namespace = tk.CurrentNamespace()
	}

	ins, err := h.svc.CreateApplication(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *ApplicationRestfulApiHandler) UpdateApplication(r *restful.Request, w *restful.Response) {
	req := application.NewUpdateApplicationRequest(r.PathParameter("id"))
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	if req.ApplicationId == "" {
		req.ApplicationId = r.PathParameter("id")
	}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.UpdateBy = tk.UserName
		req.Namespace = tk.CurrentNamespace()
	}

	ins, err := h.svc.UpdateApplication(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *ApplicationRestfulApiHandler) DeleteApplication(r *restful.Request, w *restful.Response) {
	req := application.NewDeleteApplicationRequest("")
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, exception.NewBadRequest("parse body error, %s", err))
		return
	}
	if req.ApplicationIdOrName == "" {
		response.Failed(w, exception.NewBadRequest("id_or_name is required"))
		return
	}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Namespace = tk.CurrentNamespace()
		req.Operator = tk.UserName
	}

	ins, err := h.svc.DeleteApplication(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *ApplicationRestfulApiHandler) QueryService(r *restful.Request, w *restful.Response) {
	req := application.NewQueryServiceRequest(r.PathParameter("id"))
	if err := binding.Query.Bind(r.Request, req); err != nil {
		response.Failed(w, err)
		return
	}
	req.ApplicationId = r.PathParameter("id")
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Namespace = tk.CurrentNamespace()
	}

	set, err := h.svc.QueryService(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, &AppServiceSet{
		Total: set.Total,
		Items: set.Items,
	})
}

func (h *ApplicationRestfulApiHandler) CreateService(r *restful.Request, w *restful.Response) {
	req := application.NewCreateServiceRequest(r.PathParameter("id"))
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	req.ApplicationId = r.PathParameter("id")
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.CreateBy = tk.UserName
		req.Namespace = tk.CurrentNamespace()
	}

	ins, err := h.svc.CreateService(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *ApplicationRestfulApiHandler) DescribeService(r *restful.Request, w *restful.Response) {
	req := application.NewDescribeServiceRequest(r.PathParameter("id"), r.PathParameter("sid"))
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Namespace = tk.CurrentNamespace()
	}

	ins, err := h.svc.DescribeService(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *ApplicationRestfulApiHandler) UpdateService(r *restful.Request, w *restful.Response) {
	req := application.NewUpdateServiceRequest(r.PathParameter("id"), r.PathParameter("sid"))
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	req.ApplicationId = r.PathParameter("id")
	req.ServiceId = r.PathParameter("sid")
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.UpdateBy = tk.UserName
		req.Namespace = tk.CurrentNamespace()
	}

	ins, err := h.svc.UpdateService(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *ApplicationRestfulApiHandler) DeleteService(r *restful.Request, w *restful.Response) {
	req := application.NewDeleteServiceRequest(r.PathParameter("id"), r.PathParameter("sid"))
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Namespace = tk.CurrentNamespace()
		req.Operator = tk.UserName
	}

	ins, err := h.svc.DeleteService(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}
