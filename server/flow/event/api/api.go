package api

import (
	"github.com/infraboard/shipdeck/server/flow/event"
	"github.com/infraboard/shipdeck/server/mcenter/permission"
	"github.com/infraboard/shipdeck/server/mcenter/token/middleware"

	restfulspec "github.com/emicklei/go-restful-openapi/v2"
	"github.com/emicklei/go-restful/v3"
	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/ioc/config/gorestful"
)

func init() {
	ioc.Api().Registry(&EventRestfulApiHandler{})
}

type EventRestfulApiHandler struct {
	ioc.ObjectImpl

	svc event.Service
}

func (h *EventRestfulApiHandler) Name() string {
	return event.APP_NAME
}

func (h *EventRestfulApiHandler) Init() error {
	h.svc = event.GetService()

	tags := []string{"流水线事件"}
	ws := gorestful.ObjectRouter(h)

	ws.Route(ws.GET("").To(h.QueryEvent).
		Doc("事件列表查询").
		Notes("事件列表查询。支持分页与筛选（见 Query 参数）。需鉴权；API Key / PAT 须具备本接口权限（见 x-perm）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowEventRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.QueryParameter("page_size", "页大小").DataType("integer")).
		Param(restful.QueryParameter("page_number", "页码").DataType("integer")).
		Param(restful.QueryParameter("skip_page", "跳过分页").DataType("boolean")).
		Param(restful.QueryParameter("namespace", "所属空间（默认取当前登录空间）").DataType("string")).
		Param(restful.QueryParameter("order_by", "时间排序: DESC/ASC").DataType("string")).
		Param(restful.QueryParameter("type", "事件类型，如 job.updated").DataType("string")).
		Param(restful.QueryParameter("resource_kind", "资源类型，如 job/secret").DataType("string")).
		Param(restful.QueryParameter("job_id", "按 Job ID 过滤").DataType("string")).
		Param(restful.QueryParameter("secret_id", "按 Secret ID 过滤").DataType("string")).
		Param(restful.QueryParameter("token_id", "按 API Key / Token ID 过滤").DataType("string")).
		Param(restful.QueryParameter("agent_id", "按 Agent ID 过滤").DataType("string")).
		Param(restful.QueryParameter("template_id", "按模板 ID 过滤").DataType("string")).
		Param(restful.QueryParameter("task_id", "按任务 ID 过滤").DataType("string")).
		Param(restful.QueryParameter("pipeline_task_id", "按流水线任务 ID 过滤").DataType("string")).
		Param(restful.QueryParameter("blueprint_id", "按蓝图 ID 过滤").DataType("string")).
		Param(restful.QueryParameter("trigger_policy_id", "按触发策略 ID 过滤").DataType("string")).
		Param(restful.QueryParameter("application_id", "按应用 ID 过滤").DataType("string")).
		Param(restful.QueryParameter("service_id", "按服务 ID 过滤").DataType("string")).
		Param(restful.QueryParameter("environment_id", "按环境 ID 过滤").DataType("string")).
		Param(restful.QueryParameter("facility_id", "按公共设施 ID 过滤").DataType("string")).
		Param(restful.QueryParameter("namespace_id", "按项目空间 ID 过滤").DataType("string")).
		Param(restful.QueryParameter("space_code", "空间治理审计：业务空间 code，聚合成员+凭证+策略").DataType("string")).
		Param(restful.QueryParameter("cron_schedule_id", "按定时调度 ID 过滤").DataType("string")).
		Param(restful.QueryParameter("deploy_unit_id", "按部署单元 ID 过滤").DataType("string")).
		Writes(EventSet{}).
		Returns(200, "OK", EventSet{}))

	ws.Route(ws.GET("/catalog").To(h.GetEventCatalog).
		Doc("事件字典目录（类型/资源种类；前端筛选项唯一数据源）").
		Notes("事件字典目录（类型/资源种类；前端筛选项唯一数据源）。无筛选参数；返回枚举/选项供前端与集成方使用。需鉴权；API Key / PAT 须具备本接口权限（见 x-perm）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowEventRead)).
		Metadata(middleware.OpenAPI(true)).
		Writes(event.EventCatalog{}).
		Returns(200, "OK", event.EventCatalog{}))

	return nil
}

type EventSet struct {
	Total int64          `json:"total" description:"总数"`
	Items []*event.Event `json:"items" description:"列表项"`
}
