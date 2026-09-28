package api

import (
	"github.com/infraboard/shipdeck/server/mcenter/permission"
	"github.com/infraboard/shipdeck/server/mcenter/token"
	"github.com/infraboard/shipdeck/server/mcenter/token/middleware"
	instanceops "github.com/infraboard/shipdeck/server/mdeploy/instance_ops"

	restfulspec "github.com/emicklei/go-restful-openapi/v2"
	"github.com/emicklei/go-restful/v3"
	"github.com/gin-gonic/gin/binding"
	"github.com/infraboard/mcube/v2/http/restful/response"
	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/ioc/config/gorestful"
)

func init() {
	ioc.Api().Registry(&InstanceOpsRestfulApiHandler{})
}

type InstanceOpsRestfulApiHandler struct {
	ioc.ObjectImpl
	svc instanceops.Service
}

func (h *InstanceOpsRestfulApiHandler) Name() string { return instanceops.APP_NAME }

func (h *InstanceOpsRestfulApiHandler) Init() error {
	h.svc = instanceops.GetService()
	tags := []string{"实例运维"}
	ws := gorestful.ObjectRouter(h)

	ws.Route(ws.GET("/catalog").To(h.GetCatalog).
		Doc("实例运维字典").
		Notes("实例运维字典。无筛选参数；返回枚举/选项供前端与集成方使用。需鉴权；API Key / PAT 须具备本接口权限（见 x-perm）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployInstanceOpsRead)).
		Metadata(middleware.OpenAPI(true)).
		Writes(instanceops.Catalog{}).
		Returns(200, "OK", instanceops.Catalog{}))

	ws.Route(ws.GET("/unit/{deploy_unit_id}/actions").To(h.ListUnitActions).
		Doc("部署单元可用运维动作").
		Notes("部署单元可用运维动作。需鉴权；API Key / PAT 须具备本接口权限（见 x-perm）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployInstanceOpsRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.PathParameter("deploy_unit_id", "部署单元 Id")).
		Writes(instanceops.ActionSet{}).
		Returns(200, "OK", instanceops.ActionSet{}))

	ws.Route(ws.GET("/instance/{id}/actions").To(h.ListInstanceActions).
		Doc("实例可用运维动作").
		Notes("实例可用运维动作。需鉴权；API Key / PAT 须具备本接口权限（见 x-perm）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployInstanceOpsRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.PathParameter("id", "服务实例 Id")).
		Writes(instanceops.ActionSet{}).
		Returns(200, "OK", instanceops.ActionSet{}))

	ws.Route(ws.POST("/unit/{deploy_unit_id}/execute").To(h.ExecuteUnitAction).
		Doc("执行部署单元运维动作").
		Notes("执行部署单元运维动作。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployInstanceOpsExecute)).
		Metadata(middleware.OpenAPI(true)).
		Metadata(middleware.RequiredAudit(true)).
		Metadata(middleware.RequiredApproval(true)).
		Param(restful.PathParameter("deploy_unit_id", "部署单元 Id")).
		Reads(executeUnitBody{}).
		Writes(instanceops.ExecuteResult{}).
		Returns(200, "OK", instanceops.ExecuteResult{}))

	ws.Route(ws.POST("/instance/{id}/execute").To(h.ExecuteInstanceAction).
		Doc("执行实例运维动作").
		Notes("执行实例运维动作。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployInstanceOpsExecute)).
		Metadata(middleware.OpenAPI(true)).
		Metadata(middleware.RequiredAudit(true)).
		Metadata(middleware.RequiredApproval(true)).
		Param(restful.PathParameter("id", "服务实例 Id")).
		Reads(executeInstanceBody{}).
		Writes(instanceops.ExecuteResult{}).
		Returns(200, "OK", instanceops.ExecuteResult{}))

	return nil
}

type executeUnitBody struct {
	Action   instanceops.Action `json:"action" description:"动作"`
	Replicas int                `json:"replicas,omitempty" description:"调整副本时的期望副本数"`
}

type executeInstanceBody struct {
	Action instanceops.Action `json:"action" description:"动作"`
}

func (h *InstanceOpsRestfulApiHandler) GetCatalog(r *restful.Request, w *restful.Response) {
	response.Success(w, h.svc.GetCatalog())
}

func (h *InstanceOpsRestfulApiHandler) ListUnitActions(r *restful.Request, w *restful.Response) {
	req := &instanceops.ListUnitActionsRequest{DeployUnitId: r.PathParameter("deploy_unit_id")}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Namespace = tk.CurrentNamespace()
	}
	set, err := h.svc.ListUnitActions(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, set)
}

func (h *InstanceOpsRestfulApiHandler) ListInstanceActions(r *restful.Request, w *restful.Response) {
	req := &instanceops.ListInstanceActionsRequest{ServiceInstanceId: r.PathParameter("id")}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Namespace = tk.CurrentNamespace()
	}
	set, err := h.svc.ListInstanceActions(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, set)
}

func (h *InstanceOpsRestfulApiHandler) ExecuteUnitAction(r *restful.Request, w *restful.Response) {
	body := executeUnitBody{}
	if err := binding.JSON.Bind(r.Request, &body); err != nil {
		response.Failed(w, err)
		return
	}
	req := &instanceops.ExecuteUnitActionRequest{
		DeployUnitId: r.PathParameter("deploy_unit_id"),
		Action:       body.Action,
		Replicas:     body.Replicas,
	}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Namespace = tk.CurrentNamespace()
		req.Operator = tk.UserName
	}
	out, err := h.svc.ExecuteUnitAction(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *InstanceOpsRestfulApiHandler) ExecuteInstanceAction(r *restful.Request, w *restful.Response) {
	body := executeInstanceBody{}
	if err := binding.JSON.Bind(r.Request, &body); err != nil {
		response.Failed(w, err)
		return
	}
	req := &instanceops.ExecuteInstanceActionRequest{
		ServiceInstanceId: r.PathParameter("id"),
		Action:            body.Action,
	}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Namespace = tk.CurrentNamespace()
		req.Operator = tk.UserName
	}
	out, err := h.svc.ExecuteInstanceAction(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}
