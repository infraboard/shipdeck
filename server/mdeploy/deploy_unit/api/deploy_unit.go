package api

import (
	deployunit "github.com/infraboard/shipdeck/server/mdeploy/deploy_unit"
	"github.com/infraboard/shipdeck/server/mcenter/authz"
	"github.com/infraboard/shipdeck/server/mcenter/role"
	"github.com/infraboard/shipdeck/server/mcenter/token"

	"github.com/emicklei/go-restful/v3"
	"github.com/gin-gonic/gin/binding"
	"github.com/infraboard/mcube/v2/http/restful/response"
)

func (h *DeployUnitRestfulApiHandler) GetDeployUnitCatalog(r *restful.Request, w *restful.Response) {
	cat := deployunit.DefaultDeployUnitCatalog()
	tk := token.GetTokenFromCtx(r.Request.Context())
	manage, _ := authz.UserHasAnyRole(r.Request.Context(), tk, role.ROLE_BIZ_OPS)
	cat.Permissions = &deployunit.DeployUnitPermissions{Manage: manage}
	response.Success(w, cat)
}

func (h *DeployUnitRestfulApiHandler) QueryDeployUnit(r *restful.Request, w *restful.Response) {
	req := deployunit.NewQueryDeployUnitRequest()
	if err := binding.Query.Bind(r.Request, req); err != nil {
		response.Failed(w, err)
		return
	}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Namespace = tk.CurrentNamespace()
	}
	set, err := h.svc.QueryDeployUnit(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, &DeployUnitSet{Total: set.Total, Items: set.Items})
}

func (h *DeployUnitRestfulApiHandler) ObserveWorkload(r *restful.Request, w *restful.Response) {
	req := &deployunit.ObserveWorkloadRequest{DeployUnitId: r.PathParameter("id")}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Namespace = tk.CurrentNamespace()
	}
	out, err := h.svc.ObserveWorkload(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *DeployUnitRestfulApiHandler) DescribeDeployUnit(r *restful.Request, w *restful.Response) {
	req := deployunit.NewDescribeDeployUnitRequest(r.PathParameter("id"))
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Namespace = tk.CurrentNamespace()
	}
	ins, err := h.svc.DescribeDeployUnit(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *DeployUnitRestfulApiHandler) CreateDeployUnit(r *restful.Request, w *restful.Response) {
	req := deployunit.NewCreateDeployUnitRequest()
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.CreateBy = tk.UserName
		req.Namespace = tk.CurrentNamespace()
	}
	ins, err := h.svc.CreateDeployUnit(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *DeployUnitRestfulApiHandler) UpdateDeployUnit(r *restful.Request, w *restful.Response) {
	req := deployunit.NewUpdateDeployUnitRequest(r.PathParameter("id"))
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	req.DeployUnitId = r.PathParameter("id")
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.UpdateBy = tk.UserName
		req.Namespace = tk.CurrentNamespace()
	}
	ins, err := h.svc.UpdateDeployUnit(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *DeployUnitRestfulApiHandler) MarkReleased(r *restful.Request, w *restful.Response) {
	req := deployunit.NewMarkReleasedRequest(r.PathParameter("id"))
	_ = r.ReadEntity(req)
	req.DeployUnitId = r.PathParameter("id")
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.UpdateBy = tk.UserName
		req.Namespace = tk.CurrentNamespace()
	}
	ins, err := h.svc.MarkReleased(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *DeployUnitRestfulApiHandler) DescribeWorkloadConfig(r *restful.Request, w *restful.Response) {
	req := deployunit.NewDescribeWorkloadConfigRequest(r.PathParameter("id"))
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Namespace = tk.CurrentNamespace()
	}
	out, err := h.svc.DescribeWorkloadConfig(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *DeployUnitRestfulApiHandler) ValidateWorkloadConfig(r *restful.Request, w *restful.Response) {
	req := deployunit.NewValidateWorkloadConfigRequest(r.PathParameter("id"))
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	req.DeployUnitId = r.PathParameter("id")
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Namespace = tk.CurrentNamespace()
	}
	out, err := h.svc.ValidateWorkloadConfig(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *DeployUnitRestfulApiHandler) SaveWorkloadConfig(r *restful.Request, w *restful.Response) {
	req := deployunit.NewSaveWorkloadConfigRequest(r.PathParameter("id"))
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	req.DeployUnitId = r.PathParameter("id")
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.UpdateBy = tk.UserName
		req.Namespace = tk.CurrentNamespace()
	}
	out, err := h.svc.SaveWorkloadConfig(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *DeployUnitRestfulApiHandler) DeleteDeployUnit(r *restful.Request, w *restful.Response) {
	req := deployunit.NewDeleteDeployUnitRequest(r.PathParameter("id"))
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Operator = tk.UserName
		req.Namespace = tk.CurrentNamespace()
	}
	ins, err := h.svc.DeleteDeployUnit(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}
