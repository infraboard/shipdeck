package api

import (
	deploytemplate "github.com/infraboard/shipdeck/server/mdeploy/deploy_template"
	"github.com/infraboard/shipdeck/server/mcenter/token"

	"github.com/emicklei/go-restful/v3"
	"github.com/gin-gonic/gin/binding"
	"github.com/infraboard/mcube/v2/http/restful/response"
)

func (h *DeployTemplateRestfulApiHandler) Catalog(r *restful.Request, w *restful.Response) {
	out, err := h.svc.Catalog(r.Request.Context())
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *DeployTemplateRestfulApiHandler) Resolve(r *restful.Request, w *restful.Response) {
	req := &deploytemplate.ResolveRequest{}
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

func (h *DeployTemplateRestfulApiHandler) Render(r *restful.Request, w *restful.Response) {
	req := &deploytemplate.RenderRequest{}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	out, err := h.svc.Render(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *DeployTemplateRestfulApiHandler) GetStarter(r *restful.Request, w *restful.Response) {
	req := &deploytemplate.GetStarterRequest{
		Platform:  deploytemplate.PLATFORM(r.PathParameter("platform")),
		Kind:      deploytemplate.UNIT_KIND(r.PathParameter("kind")),
		StarterID: r.PathParameter("starter_id"),
	}
	out, err := h.svc.GetStarter(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *DeployTemplateRestfulApiHandler) QueryDeployTemplate(r *restful.Request, w *restful.Response) {
	req := deploytemplate.NewQueryDeployTemplateRequest()
	if err := binding.Query.Bind(r.Request, req); err != nil {
		response.Failed(w, err)
		return
	}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Namespace = tk.CurrentNamespace()
	}
	set, err := h.svc.QueryDeployTemplate(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, &DeployTemplateSet{Total: set.Total, Items: set.Items})
}

func (h *DeployTemplateRestfulApiHandler) DescribeDeployTemplate(r *restful.Request, w *restful.Response) {
	req := deploytemplate.NewDescribeDeployTemplateRequest(r.PathParameter("id"))
	ins, err := h.svc.DescribeDeployTemplate(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *DeployTemplateRestfulApiHandler) CreateDeployTemplate(r *restful.Request, w *restful.Response) {
	req := deploytemplate.NewCreateDeployTemplateRequest()
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.CreateBy = tk.UserName
		// namespace 由服务端按「环境模版 → 系统空间」约定写入，不跟当前工作空间
	}
	ins, err := h.svc.CreateDeployTemplate(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *DeployTemplateRestfulApiHandler) UpdateDeployTemplate(r *restful.Request, w *restful.Response) {
	req := deploytemplate.NewUpdateDeployTemplateRequest(r.PathParameter("id"))
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	req.TemplateId = r.PathParameter("id")
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.UpdateBy = tk.UserName
	}
	ins, err := h.svc.UpdateDeployTemplate(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *DeployTemplateRestfulApiHandler) DeleteDeployTemplate(r *restful.Request, w *restful.Response) {
	req := deploytemplate.NewDeleteDeployTemplateRequest(r.PathParameter("id"))
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Operator = tk.UserName
	}
	ins, err := h.svc.DeleteDeployTemplate(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}
