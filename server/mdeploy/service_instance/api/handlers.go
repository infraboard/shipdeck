package api

import (
	"github.com/infraboard/shipdeck/server/mcenter/token"
	serviceinstance "github.com/infraboard/shipdeck/server/mdeploy/service_instance"

	"github.com/emicklei/go-restful/v3"
	"github.com/gin-gonic/gin/binding"
	"github.com/infraboard/mcube/v2/http/restful/response"
)

func (h *ServiceInstanceRestfulApiHandler) QueryServiceInstance(r *restful.Request, w *restful.Response) {
	req := serviceinstance.NewQueryServiceInstanceRequest()
	if err := binding.Query.Bind(r.Request, req); err != nil {
		response.Failed(w, err)
		return
	}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Namespace = tk.CurrentNamespace()
	}
	set, err := h.svc.QueryServiceInstance(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, &ServiceInstanceSet{Total: set.Total, Items: set.Items})
}

func (h *ServiceInstanceRestfulApiHandler) DescribeServiceInstance(r *restful.Request, w *restful.Response) {
	req := &serviceinstance.DescribeServiceInstanceRequest{
		ServiceInstanceId: r.PathParameter("id"),
	}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Namespace = tk.CurrentNamespace()
	}
	ins, err := h.svc.DescribeServiceInstance(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *ServiceInstanceRestfulApiHandler) SyncServiceInstances(r *restful.Request, w *restful.Response) {
	req := &serviceinstance.SyncServiceInstancesRequest{}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Namespace = tk.CurrentNamespace()
		req.Operator = tk.UserName
	}
	set, err := h.svc.SyncServiceInstances(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, &ServiceInstanceSet{Total: set.Total, Items: set.Items})
}

func (h *ServiceInstanceRestfulApiHandler) UpsertServiceInstance(r *restful.Request, w *restful.Response) {
	req := &serviceinstance.UpsertServiceInstanceRequest{}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Namespace = tk.CurrentNamespace()
		req.CreateBy = tk.UserName
	}
	ins, err := h.svc.UpsertServiceInstance(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *ServiceInstanceRestfulApiHandler) UpdateServiceInstanceStatus(r *restful.Request, w *restful.Response) {
	req := &serviceinstance.UpdateServiceInstanceStatusRequest{
		ServiceInstanceId: r.PathParameter("id"),
	}
	if err := r.ReadEntity(&req.ServiceInstanceStatus); err != nil {
		response.Failed(w, err)
		return
	}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Namespace = tk.CurrentNamespace()
	}
	ins, err := h.svc.UpdateServiceInstanceStatus(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *ServiceInstanceRestfulApiHandler) DeleteServiceInstance(r *restful.Request, w *restful.Response) {
	req := &serviceinstance.DeleteServiceInstanceRequest{
		ServiceInstanceId: r.PathParameter("id"),
	}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Operator = tk.UserName
		req.Namespace = tk.CurrentNamespace()
	}
	ins, err := h.svc.DeleteServiceInstance(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}
