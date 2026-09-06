package api

import (
	"github.com/infraboard/shipdeck/server/mcenter/token"
	deployspec "github.com/infraboard/shipdeck/server/mdeploy/deploy_spec"

	"github.com/emicklei/go-restful/v3"
	"github.com/gin-gonic/gin/binding"
	"github.com/infraboard/mcube/v2/http/restful/response"
)

func (h *DeploySpecRestfulApiHandler) Catalog(r *restful.Request, w *restful.Response) {
	out, err := h.svc.Catalog(r.Request.Context())
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *DeploySpecRestfulApiHandler) GetPreset(r *restful.Request, w *restful.Response) {
	req := &deployspec.GetPresetRequest{
		DeployMode: deployspec.DEPLOY_MODE(r.PathParameter("deploy_mode")),
		Profile:    deployspec.PROFILE(r.PathParameter("profile")),
		Size:       deployspec.SIZE(r.PathParameter("size")),
	}
	out, err := h.svc.GetPreset(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *DeploySpecRestfulApiHandler) Import(r *restful.Request, w *restful.Response) {
	req := &deployspec.ImportRequest{}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.CreateBy = tk.UserName
	}
	out, err := h.svc.Import(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *DeploySpecRestfulApiHandler) Resolve(r *restful.Request, w *restful.Response) {
	req := &deployspec.ResolveRequest{}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	out, err := h.svc.Resolve(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *DeploySpecRestfulApiHandler) PreviewScale(r *restful.Request, w *restful.Response) {
	req := &deployspec.PreviewScaleRequest{}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	out, err := h.svc.PreviewScale(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *DeploySpecRestfulApiHandler) QueryDeploySpec(r *restful.Request, w *restful.Response) {
	req := deployspec.NewQueryDeploySpecRequest()
	if err := binding.Query.Bind(r.Request, req); err != nil {
		response.Failed(w, err)
		return
	}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Namespace = tk.CurrentNamespace()
	}
	set, err := h.svc.QueryDeploySpec(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, &DeploySpecSet{Total: set.Total, Items: set.Items})
}

func (h *DeploySpecRestfulApiHandler) DescribeDeploySpec(r *restful.Request, w *restful.Response) {
	out, err := h.svc.DescribeDeploySpec(r.Request.Context(), deployspec.NewDescribeDeploySpecRequest(r.PathParameter("id")))
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *DeploySpecRestfulApiHandler) CreateDeploySpec(r *restful.Request, w *restful.Response) {
	req := &deployspec.CreateDeploySpecRequest{}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.CreateBy = tk.UserName
	}
	out, err := h.svc.CreateDeploySpec(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *DeploySpecRestfulApiHandler) UpdateDeploySpec(r *restful.Request, w *restful.Response) {
	req := &deployspec.UpdateDeploySpecRequest{SpecId: r.PathParameter("id")}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	req.SpecId = r.PathParameter("id")
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.UpdateBy = tk.UserName
	}
	out, err := h.svc.UpdateDeploySpec(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *DeploySpecRestfulApiHandler) DeleteDeploySpec(r *restful.Request, w *restful.Response) {
	req := deployspec.NewDeleteDeploySpecRequest(r.PathParameter("id"))
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Operator = tk.UserName
	}
	out, err := h.svc.DeleteDeploySpec(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}
