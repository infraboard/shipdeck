package api

import (
	"strings"

	servicedeploy "github.com/infraboard/shipdeck/server/mdeploy/service_deploy"
	"github.com/infraboard/shipdeck/server/mcenter/token"

	"github.com/emicklei/go-restful/v3"
	"github.com/gin-gonic/gin/binding"
	"github.com/infraboard/mcube/v2/http/restful/response"
)

func (h *ServiceDeployRestfulApiHandler) QueryServiceDeploy(r *restful.Request, w *restful.Response) {
	req := servicedeploy.NewQueryServiceDeployRequest()
	if err := binding.Query.Bind(r.Request, req); err != nil {
		response.Failed(w, err)
		return
	}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Namespace = tk.CurrentNamespace()
	}
	set, err := h.svc.QueryServiceDeploy(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, &ServiceDeploySet{Total: set.Total, Items: set.Items})
}

func (h *ServiceDeployRestfulApiHandler) DescribeServiceDeploy(r *restful.Request, w *restful.Response) {
	req := &servicedeploy.DescribeServiceDeployRequest{
		ServiceDeployId: r.PathParameter("id"),
	}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Namespace = tk.CurrentNamespace()
	}
	ins, err := h.svc.DescribeServiceDeploy(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *ServiceDeployRestfulApiHandler) CreateServiceDeploy(r *restful.Request, w *restful.Response) {
	req := servicedeploy.NewCreateServiceDeployRequest()
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.CreateBy = tk.UserName
		req.Namespace = tk.CurrentNamespace()
	}
	ins, err := h.svc.CreateServiceDeploy(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *ServiceDeployRestfulApiHandler) AdvanceServiceDeploy(r *restful.Request, w *restful.Response) {
	req := &servicedeploy.AdvanceServiceDeployRequest{
		ServiceDeployId: r.PathParameter("id"),
	}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	req.ServiceDeployId = r.PathParameter("id")
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Operator = tk.UserName
		req.Namespace = tk.CurrentNamespace()
	}
	ins, err := h.svc.AdvanceServiceDeploy(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *ServiceDeployRestfulApiHandler) CancelServiceDeploy(r *restful.Request, w *restful.Response) {
	req := &servicedeploy.CancelServiceDeployRequest{
		ServiceDeployId: r.PathParameter("id"),
	}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	req.ServiceDeployId = r.PathParameter("id")
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Operator = tk.UserName
		req.Namespace = tk.CurrentNamespace()
	}
	ins, err := h.svc.CancelServiceDeploy(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *ServiceDeployRestfulApiHandler) SyncServiceDeploy(r *restful.Request, w *restful.Response) {
	req := &servicedeploy.SyncServiceDeployRequest{
		ServiceDeployId: r.PathParameter("id"),
	}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Namespace = tk.CurrentNamespace()
	}
	ins, err := h.svc.SyncServiceDeploy(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *ServiceDeployRestfulApiHandler) RetryServiceDeploy(r *restful.Request, w *restful.Response) {
	req := &servicedeploy.RetryServiceDeployRequest{
		ServiceDeployId: r.PathParameter("id"),
	}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	req.ServiceDeployId = r.PathParameter("id")
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Operator = tk.UserName
		req.Namespace = tk.CurrentNamespace()
	}
	ins, err := h.svc.RetryServiceDeploy(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *ServiceDeployRestfulApiHandler) RollbackServiceDeploy(r *restful.Request, w *restful.Response) {
	req := &servicedeploy.RollbackServiceDeployRequest{}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		if strings.TrimSpace(req.CreateBy) == "" {
			req.CreateBy = tk.UserName
		}
		if strings.TrimSpace(req.Namespace) == "" {
			req.Namespace = tk.CurrentNamespace()
		}
	}
	ins, err := h.svc.RollbackServiceDeploy(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}
