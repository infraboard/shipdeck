package api

import (
	"github.com/infraboard/shipdeck/server/mcenter/permission"
	"github.com/infraboard/shipdeck/server/mcenter/token/middleware"
	deploystats "github.com/infraboard/shipdeck/server/mdeploy/deploy_stats"

	restfulspec "github.com/emicklei/go-restful-openapi/v2"
	"github.com/emicklei/go-restful/v3"
	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/ioc/config/gorestful"
)

func init() {
	ioc.Api().Registry(&DeployStatsRestfulApiHandler{})
}

type DeployStatsRestfulApiHandler struct {
	ioc.ObjectImpl
	svc deploystats.Service
}

func (h *DeployStatsRestfulApiHandler) Name() string { return deploystats.APP_NAME }

func (h *DeployStatsRestfulApiHandler) Init() error {
	h.svc = deploystats.GetService()
	tags := []string{"部署统计"}
	ws := gorestful.ObjectRouter(h)

	ws.Route(ws.GET("/catalog").To(h.Catalog).
		Doc("部署统计字典（窗口/排序/异常档）").
		Notes("前端筛选项唯一数据源。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployDeployRead)).
		Metadata(middleware.OpenAPI(true)).
		Writes(deploystats.Catalog{}).
		Returns(200, "OK", deploystats.Catalog{}))

	ws.Route(ws.GET("/space").To(h.SpaceSummary).
		Doc("当前空间部署统计").
		Notes("范围=调用者当前空间；可再滤 environment_id。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployDeployRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.QueryParameter("window", "窗口 1d|7d|30d|90d").DataType("string")).
		Param(restful.QueryParameter("environment_id", "可选，只看该环境").DataType("string")).
		Writes(deploystats.SpaceStats{}).
		Returns(200, "OK", deploystats.SpaceStats{}))

	ws.Route(ws.GET("/space/compare_trend").To(h.SpaceCompareTrend).
		Doc("空间内应用部署对比趋势").
		Notes("keys=app_id 逗号分隔；只叠 forward_terminal；上限见 catalog.compare_trend_limit。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployDeployRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.QueryParameter("window", "窗口 1d|7d|30d|90d").DataType("string")).
		Param(restful.QueryParameter("environment_id", "可选，只看该环境").DataType("string")).
		Param(restful.QueryParameter("keys", "应用 Id，逗号分隔").DataType("string")).
		Writes(deploystats.CompareTrend{}).
		Returns(200, "OK", deploystats.CompareTrend{}))

	ws.Route(ws.GET("/environments/{environment_id}/spaces").To(h.EnvSpaces).
		Doc("环境内空间排行").
		Notes("需环境管理权；不要求是那些空间的成员。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermCmdbEnvManage)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.PathParameter("environment_id", "环境 Id")).
		Param(restful.QueryParameter("window", "窗口 1d|7d|30d|90d").DataType("string")).
		Param(restful.QueryParameter("sort", "排序").DataType("string")).
		Writes(deploystats.SpaceRanking{}).
		Returns(200, "OK", deploystats.SpaceRanking{}))

	ws.Route(ws.GET("/environments/{environment_id}/compare_trend").To(h.EnvCompareTrend).
		Doc("环境内空间部署对比趋势").
		Notes("keys=namespace 逗号分隔；需 env:manage；只叠 forward_terminal。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermCmdbEnvManage)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.PathParameter("environment_id", "环境 Id")).
		Param(restful.QueryParameter("window", "窗口 1d|7d|30d|90d").DataType("string")).
		Param(restful.QueryParameter("keys", "空间 namespace，逗号分隔").DataType("string")).
		Writes(deploystats.CompareTrend{}).
		Returns(200, "OK", deploystats.CompareTrend{}))

	ws.Route(ws.GET("/environments/{environment_id}").To(h.EnvSummary).
		Doc("环境部署统计合计").
		Notes("环境合计、占用、日趋势；env:read 可见。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermCmdbEnvRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.PathParameter("environment_id", "环境 Id")).
		Param(restful.QueryParameter("window", "窗口 1d|7d|30d|90d").DataType("string")).
		Writes(deploystats.EnvStats{}).
		Returns(200, "OK", deploystats.EnvStats{}))

	return nil
}
