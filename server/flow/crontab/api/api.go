package api

import (
	"github.com/infraboard/shipdeck/server/flow/crontab"
	"github.com/infraboard/shipdeck/server/mcenter/permission"
	"github.com/infraboard/shipdeck/server/mcenter/token/middleware"

	restfulspec "github.com/emicklei/go-restful-openapi/v2"
	"github.com/emicklei/go-restful/v3"
	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/ioc/config/gorestful"
)

func init() {
	ioc.Api().Registry(&CrontabRestfulApiHandler{})
}

type CrontabRestfulApiHandler struct {
	ioc.ObjectImpl

	svc crontab.Service
}

func (h *CrontabRestfulApiHandler) Name() string {
	return crontab.APP_NAME
}

func (h *CrontabRestfulApiHandler) Init() error {
	h.svc = crontab.GetService()

	tags := []string{"定时调度"}
	ws := gorestful.ObjectRouter(h)

	// 固定路径须注册在 /{id} 之前，避免被路径参数吞掉。
	ws.Route(ws.GET("/records").To(h.QueryCronRecord).
		Doc("触发执行记录列表").
		Notes("触发执行记录列表。支持分页与筛选（见 Query 参数）。需鉴权；API Key / PAT 须具备本接口权限（见 x-perm）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowCrontabRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.QueryParameter("page_size", "页大小").DataType("integer")).
		Param(restful.QueryParameter("page_number", "页码").DataType("integer")).
		Param(restful.QueryParameter("schedule_id", "调度 ID").DataType("string")).
		Param(restful.QueryParameter("status", "状态").DataType("string")).
		Param(restful.QueryParameter("trigger_source", "来源: cron/manual").DataType("string")).
		Writes(CronRecordSet{}).
		Returns(200, "OK", CronRecordSet{}))

	ws.Route(ws.GET("/records/{id}").To(h.DescribeCronRecord).
		Doc("触发执行记录详情").
		Notes("触发执行记录详情。路径参数见 Path；部分字段可能按 Query 展开装配。需鉴权；API Key / PAT 须具备本接口权限（见 x-perm）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowCrontabRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.PathParameter("id", "记录 ID")).
		Writes(crontab.CronRecord{}).
		Returns(200, "OK", crontab.CronRecord{}))

	ws.Route(ws.GET("").To(h.QuerySchedule).
		Doc("定时调度列表").
		Notes("定时调度列表。支持分页与筛选（见 Query 参数）。需鉴权；API Key / PAT 须具备本接口权限（见 x-perm）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowCrontabRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.QueryParameter("page_size", "页大小").DataType("integer")).
		Param(restful.QueryParameter("page_number", "页码").DataType("integer")).
		Param(restful.QueryParameter("namespace", "所属空间").DataType("string")).
		Param(restful.QueryParameter("keywords", "关键词").DataType("string")).
		Param(restful.QueryParameter("enabled", "是否启用").DataType("boolean")).
		Param(restful.QueryParameter("target_type", "目标类型: job/pipeline_template").DataType("string")).
		Writes(ScheduleSet{}).
		Returns(200, "OK", ScheduleSet{}))

	ws.Route(ws.GET("/catalog").To(h.GetCrontabCatalog).
		Doc("定时调度字典目录（目标类型/策略等；前端筛选项唯一数据源）").
		Notes("定时调度字典目录（目标类型/策略等；前端筛选项唯一数据源）。无筛选参数；返回枚举/选项供前端与集成方使用。需鉴权；API Key / PAT 须具备本接口权限（见 x-perm）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowCrontabRead)).
		Metadata(middleware.OpenAPI(true)).
		Writes(crontab.CrontabCatalog{}).
		Returns(200, "OK", crontab.CrontabCatalog{}))

	ws.Route(ws.POST("").To(h.CreateSchedule).
		Doc("创建定时调度").
		Notes("创建定时调度。请求体字段见 Schema；成功返回资源对象。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowCrontabManage)).
		Reads(crontab.CreateScheduleRequest{}).
		Writes(crontab.Schedule{}).
		Returns(200, "OK", crontab.Schedule{}))

	ws.Route(ws.GET("/{id}").To(h.DescribeSchedule).
		Doc("定时调度详情").
		Notes("定时调度详情。路径参数见 Path；部分字段可能按 Query 展开装配。需鉴权；API Key / PAT 须具备本接口权限（见 x-perm）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowCrontabRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.PathParameter("id", "调度 ID")).
		Writes(crontab.Schedule{}).
		Returns(200, "OK", crontab.Schedule{}))

	ws.Route(ws.PUT("/{id}").To(h.UpdateSchedule).
		Doc("更新定时调度").
		Notes("更新定时调度。请求体字段见 Schema；成功返回资源对象。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowCrontabManage)).
		Param(restful.PathParameter("id", "调度 ID")).
		Reads(crontab.UpdateScheduleRequest{}).
		Writes(crontab.Schedule{}).
		Returns(200, "OK", crontab.Schedule{}))

	ws.Route(ws.DELETE("/{id}").To(h.DeleteSchedule).
		Doc("删除定时调度").
		Notes("删除定时调度。请求体字段见 Schema；成功返回资源对象。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowCrontabManage)).
		Param(restful.PathParameter("id", "调度 ID")).
		Returns(200, "OK", nil))

	ws.Route(ws.POST("/{id}/trigger").To(h.ManualTrigger).
		Doc("手动触发定时调度").
		Notes("手动触发定时调度。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowCrontabManage)).
		Param(restful.PathParameter("id", "调度 ID")).
		Writes(crontab.CronRecord{}).
		Returns(200, "OK", crontab.CronRecord{}))

	return nil
}

type ScheduleSet struct {
	Total int64               `json:"total" description:"总数"`
	Items []*crontab.Schedule `json:"items" description:"列表项"`
}

type CronRecordSet struct {
	Total int64                 `json:"total" description:"总数"`
	Items []*crontab.CronRecord `json:"items" description:"列表项"`
}
