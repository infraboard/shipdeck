package api

import (
	"github.com/infraboard/shipdeck/server/mcenter/permission"
	"github.com/infraboard/shipdeck/server/mcenter/token/middleware"
	"github.com/infraboard/shipdeck/server/mdeploy/discovery"

	restfulspec "github.com/emicklei/go-restful-openapi/v2"
	"github.com/emicklei/go-restful/v3"
	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/ioc/config/gorestful"
)

func init() {
	ioc.Api().Registry(&DiscoveryRestfulApiHandler{})
}

type DiscoveryRestfulApiHandler struct {
	ioc.ObjectImpl
	svc discovery.Service
}

func (h *DiscoveryRestfulApiHandler) Name() string { return discovery.APP_NAME }

func (h *DiscoveryRestfulApiHandler) Init() error {
	h.svc = discovery.GetService()
	tags := []string{"全链路染色"}
	ws := gorestful.ObjectRouter(h)

	ws.Route(ws.GET("/catalog").To(h.GetCatalog).
		Doc("染色 / 注册中心字典").
		Notes("染色 / 注册中心字典。无筛选参数；返回枚举/选项供前端与集成方使用。需鉴权；API Key / PAT 须具备本接口权限（见 x-perm）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployDiscoveryRead)).
		Metadata(middleware.OpenAPI(true)).
		Writes(discovery.DiscoveryCatalog{}).
		Returns(200, "OK", discovery.DiscoveryCatalog{}))

	ws.Route(ws.GET("/environments/{environment_id}/registries").To(h.ListRegistries).
		Doc("环境内服务注册中心设施列表").
		Notes("环境内服务注册中心设施列表。支持分页与筛选（见 Query 参数）。需鉴权；API Key / PAT 须具备本接口权限（见 x-perm）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployDiscoveryRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.PathParameter("environment_id", "环境 Id")).
		Writes(RegistrySet{}).
		Returns(200, "OK", RegistrySet{}))

	ws.Route(ws.GET("/inject_preview").To(h.InjectPreview).
		Doc("预览部署染色 env").
		Notes("预览部署染色 env。需鉴权；API Key / PAT 须具备本接口权限（见 x-perm）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployDiscoveryRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.QueryParameter("release_session_id", "发布会话 Id").DataType("string")).
		Param(restful.QueryParameter("deploy_unit_id", "部署单元 Id").DataType("string").Required(true)).
		Param(restful.QueryParameter("namespace", "工作空间").DataType("string")).
		Writes(discovery.InjectPreview{}).
		Returns(200, "OK", discovery.InjectPreview{}))

	return nil
}

type RegistrySet struct {
	Items []discovery.RegistryFacilityItem `json:"items" description:"列表项"`
}

func (h *DiscoveryRestfulApiHandler) GetCatalog(r *restful.Request, w *restful.Response) {
	out, err := h.svc.GetCatalog(r.Request.Context())
	if err != nil {
		w.WriteError(500, err)
		return
	}
	w.WriteEntity(out)
}

func (h *DiscoveryRestfulApiHandler) ListRegistries(r *restful.Request, w *restful.Response) {
	out, err := h.svc.ListRegistries(r.Request.Context(), r.PathParameter("environment_id"))
	if err != nil {
		w.WriteError(500, err)
		return
	}
	w.WriteEntity(RegistrySet{Items: out})
}

func (h *DiscoveryRestfulApiHandler) InjectPreview(r *restful.Request, w *restful.Response) {
	req := &discovery.InjectPreviewRequest{
		ReleaseSessionId: r.QueryParameter("release_session_id"),
		DeployUnitId:     r.QueryParameter("deploy_unit_id"),
		Namespace:        r.QueryParameter("namespace"),
	}
	out, err := h.svc.PreviewInject(r.Request.Context(), req)
	if err != nil {
		w.WriteError(500, err)
		return
	}
	w.WriteEntity(out)
}
