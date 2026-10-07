package api

import (
	restfulspec "github.com/emicklei/go-restful-openapi/v2"
	"github.com/emicklei/go-restful/v3"
	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/ioc/config/gorestful"
	"github.com/infraboard/mcube/v2/types"

	"github.com/infraboard/shipdeck/server/mcenter/permission"
	"github.com/infraboard/shipdeck/server/mcenter/token/middleware"
	systemcomponent "github.com/infraboard/shipdeck/server/mdeploy/system_component"
)

func init() {
	ioc.Api().Registry(&SystemComponentRestfulApiHandler{})
}

// SystemComponentRestfulApiHandler 系统组件（平台自身依赖的组件，如网关）。
type SystemComponentRestfulApiHandler struct {
	ioc.ObjectImpl
	svc systemcomponent.Service
}

func (h *SystemComponentRestfulApiHandler) Name() string { return systemcomponent.APP_NAME }

func (h *SystemComponentRestfulApiHandler) Init() error {
	h.svc = systemcomponent.GetService()
	tags := []string{"系统组件"}
	ws := gorestful.ObjectRouter(h)

	// 注意顺序：/installs 必须在 /{id} 之前，否则会被当成组件 id 吃掉
	ws.Route(ws.GET("/installs").To(h.QueryInstalls).
		Doc("系统组件安装记录").
		Notes("系统组件安装记录。用于「已安装的系统组件」展示与追溯。需鉴权。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployDeployRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.QueryParameter("namespace", "所属空间 code").DataType("string")).
		Returns(200, "OK", InstallRecordSet{}))

	ws.Route(ws.GET("").To(h.QueryComponents).
		Doc("系统组件目录").
		Notes("平台内置的系统组件目录（含参数表与安装步骤）。需鉴权。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployDeployRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.QueryParameter("keywords", "关键词").DataType("string")).
		Returns(200, "OK", ComponentSet{}))

	ws.Route(ws.GET("/{id}").To(h.DescribeComponent).
		Doc("系统组件详情").
		Notes("按 id 取组件定义（参数表与步骤）。需鉴权。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployDeployRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.PathParameter("id", "组件 Id").DataType("string").Required(true)).
		Returns(200, "OK", systemcomponent.Component{}))

	ws.Route(ws.GET("/drift").To(h.InspectDrift).
		Doc("巡检系统组件版本落后").
		Notes("主动巡检：返回当前有哪些已安装组件落后于平台版本（每个目标只看最新一次成功安装）。需鉴权。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployDeployRead)).
		Metadata(middleware.OpenAPI(true)).
		Returns(200, "OK", types.Set[*systemcomponent.DriftFinding]{}))

	ws.Route(ws.POST("/installs/{id}/rollback").To(h.RollbackComponent).
		Doc("回滚系统组件").
		Notes("把组件回滚到某次成功安装的内容（用当时的快照重新物化，产生新的安装记录）。需鉴权。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployDeployWrite)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.PathParameter("id", "目标安装记录 Id").DataType("string").Required(true)).
		Returns(200, "OK", systemcomponent.InstallResultView{}))

	ws.Route(ws.POST("/{id}/install").To(h.InstallComponent).
		Doc("安装系统组件").
		Notes("安装系统组件：物化部署单元与应用配置 → 按序部署 → 健康门禁 → 自动登记设施。需鉴权。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployDeployWrite)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.PathParameter("id", "组件 Id").DataType("string").Required(true)).
		Reads(systemcomponent.InstallComponentRequest{}).
		Returns(200, "OK", systemcomponent.InstallResultView{}))

	return nil
}

// ComponentSet 组件目录列表。
type ComponentSet struct {
	Total int64                        `json:"total" description:"总数"`
	Items []*systemcomponent.Component `json:"items" description:"列表项"`
}

// InstallRecordSet 安装记录列表。
type InstallRecordSet struct {
	Total int64                            `json:"total" description:"总数"`
	Items []*systemcomponent.InstallRecord `json:"items" description:"列表项"`
}
