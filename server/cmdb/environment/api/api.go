package api

import (
	"github.com/infraboard/shipdeck/server/cmdb/environment"
	"github.com/infraboard/shipdeck/server/flow/task"
	"github.com/infraboard/shipdeck/server/mcenter/permission"
	"github.com/infraboard/shipdeck/server/mcenter/token/middleware"

	restfulspec "github.com/emicklei/go-restful-openapi/v2"
	"github.com/emicklei/go-restful/v3"
	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/ioc/config/gorestful"
)

func init() {
	ioc.Api().Registry(&EnvironmentRestfulApiHandler{})
}

type EnvironmentRestfulApiHandler struct {
	ioc.ObjectImpl

	svc environment.Service
}

func (h *EnvironmentRestfulApiHandler) Name() string {
	return environment.APP_NAME
}

func (h *EnvironmentRestfulApiHandler) Init() error {
	h.svc = environment.GetService()

	tags := []string{"环境管理"}
	ws := gorestful.ObjectRouter(h)

	ws.Route(ws.GET("").To(h.QueryEnvironment).
		Doc("环境列表查询（开放 API Token，供同步插件解析环境）").
		Notes("环境列表查询（开放 API Token，供同步插件解析环境）。支持分页与筛选（见 Query 参数）。需鉴权；API Key / PAT 须具备本接口权限（见 x-perm）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermCmdbEnvRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.QueryParameter("page_size", "页大小").DataType("integer")).
		Param(restful.QueryParameter("page_number", "页码").DataType("integer")).
		Param(restful.QueryParameter("keywords", "关键词").DataType("string")).
		Param(restful.QueryParameter("type", "环境类型").DataType("string")).
		Param(restful.QueryParameter("purpose", "用途: general/business/loadtest/...").DataType("string")).
		Param(restful.QueryParameter("provider", "云厂商").DataType("string")).
		Param(restful.QueryParameter("status", "状态").DataType("string")).
		Writes(EnvironmentSet{}).
		Returns(200, "OK", EnvironmentSet{}))

	// 固定路径须注册在 /{id} 之前
	ws.Route(ws.GET("/catalog").To(h.GetEnvironmentCatalog).
		Doc("环境字典目录（类型/厂商/生命周期等；前端筛选项唯一数据源）").
		Notes("环境字典目录（类型/厂商/生命周期等；前端筛选项唯一数据源）。返回枚举/选项目录。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermCmdbEnvRead)).
		Metadata(middleware.OpenAPI(true)).
		Writes(environment.EnvironmentCatalog{}).
		Returns(200, "OK", environment.EnvironmentCatalog{}))

	ws.Route(ws.GET("/{id}/asset-sync/jobs").To(h.ListAssetSyncJobs).
		Doc("列出可对接的系统空间资源同步 Job（labels.purpose=resource_sync）").
		Notes("列出可对接的系统空间资源同步 Job（labels.purpose=resource_sync）。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermCmdbEnvRead)).
		Param(restful.PathParameter("id", "环境 Id")).
		Param(restful.QueryParameter("channel_kind", "通道类型 secret/facility").DataType("string")).
		Param(restful.QueryParameter("channel_id", "Secret Id 或设施 Id").DataType("string")).
		Writes(environment.AssetSyncJobSet{}).
		Returns(200, "OK", environment.AssetSyncJobSet{}))

	ws.Route(ws.POST("/{id}/asset-sync/run").To(h.RunAssetSync).
		Doc("触发资产同步：CMDB 内部对接系统空间 Job 并 RunTask").
		Notes("触发资产同步：CMDB 内部对接系统空间 Job 并 RunTask。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermCmdbEnvManage)).
		Param(restful.PathParameter("id", "环境 Id")).
		Reads(environment.RunAssetSyncRequest{}).
		Writes(environment.RunAssetSyncResult{}).
		Returns(200, "OK", environment.RunAssetSyncResult{}))

	ws.Route(ws.GET("/{id}/asset-sync/tasks").To(h.QueryAssetSyncTasks).
		Doc("按标签查询本环境资产同步任务执行列表").
		Notes("按标签查询本环境资产同步任务执行列表。支持分页与筛选（见 Query 参数）。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermCmdbEnvRead)).
		Param(restful.PathParameter("id", "环境 Id")).
		Param(restful.QueryParameter("channel", "通道键 secret:{id}/facility:{id}").DataType("string")).
		Param(restful.QueryParameter("status", "任务状态").DataType("string")).
		Param(restful.QueryParameter("ref_job_name", "关联 Job 名称").DataType("string")).
		Param(restful.QueryParameter("page_size", "页大小").DataType("integer")).
		Param(restful.QueryParameter("page_number", "页码").DataType("integer")).
		Writes(environment.AssetSyncTaskSet{}).
		Returns(200, "OK", environment.AssetSyncTaskSet{}))

	ws.Route(ws.GET("/{id}/asset-sync/tasks/{taskId}").To(h.DescribeAssetSyncTask).
		Doc("查询本环境单次资产同步任务进度").
		Notes("查询本环境单次资产同步任务进度。支持分页与筛选（见 Query 参数）。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermCmdbEnvRead)).
		Param(restful.PathParameter("id", "环境 Id")).
		Param(restful.PathParameter("taskId", "任务 Id")).
		Writes(task.Task{}).
		Returns(200, "OK", task.Task{}))

	ws.Route(ws.GET("/{id}").To(h.DescribeEnvironment).
		Doc("环境详情（开放 API Token；同步插件用编码/Id 解析 environment_id）").
		Notes("环境详情（开放 API Token；同步插件用编码/Id 解析 environment_id）。路径参数见 Path；部分字段可能按 Query 展开装配。需鉴权；API Key / PAT 须具备本接口权限（见 x-perm）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermCmdbEnvRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.PathParameter("id", "环境 Id 或 name")).
		Writes(environment.Environment{}).
		Returns(200, "OK", environment.Environment{}))

	ws.Route(ws.POST("").To(h.CreateEnvironment).
		Doc("创建环境").
		Notes("创建环境。请求体字段见 Schema；成功返回资源对象。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermCmdbEnvManage)).
		Reads(environment.CreateEnvironmentRequest{}).
		Writes(environment.Environment{}).
		Returns(200, "OK", environment.Environment{}))

	ws.Route(ws.PUT("/{id}").To(h.UpdateEnvironment).
		Doc("更新环境").
		Notes("更新环境。请求体字段见 Schema；成功返回资源对象。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermCmdbEnvManage)).
		Param(restful.PathParameter("id", "环境 Id")).
		Reads(environment.UpdateEnvironmentRequest{}).
		Writes(environment.Environment{}).
		Returns(200, "OK", environment.Environment{}))

	ws.Route(ws.DELETE("/{id}").To(h.DeleteEnvironment).
		Doc("删除环境").
		Notes("删除环境。请求体字段见 Schema；成功返回资源对象。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermCmdbEnvManage)).
		Param(restful.PathParameter("id", "环境 Id")).
		Writes(environment.Environment{}).
		Returns(200, "OK", environment.Environment{}))

	return nil
}

type EnvironmentSet struct {
	Total int64                      `json:"total" description:"总数"`
	Items []*environment.Environment `json:"items" description:"列表项"`
}
