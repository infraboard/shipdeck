package api

import (
	"github.com/infraboard/shipdeck/server/flow/job"
	"github.com/infraboard/shipdeck/server/mcenter/permission"
	"github.com/infraboard/shipdeck/server/mcenter/token/middleware"

	restfulspec "github.com/emicklei/go-restful-openapi/v2"
	"github.com/emicklei/go-restful/v3"
	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/ioc/config/gorestful"
)

func init() {
	ioc.Api().Registry(&JobRestfulApiHandler{})
}

type JobRestfulApiHandler struct {
	ioc.ObjectImpl

	svc job.Service
}

func (h *JobRestfulApiHandler) Name() string {
	return job.APP_NAME
}

func (h *JobRestfulApiHandler) Init() error {
	h.svc = job.GetService()

	tags := []string{"Job管理"}
	ws := gorestful.ObjectRouter(h)

	ws.Route(ws.GET("").To(h.QueryJob).
		Doc("Job列表查询").
		Notes("Job列表查询。支持分页与筛选（见 Query 参数）。需鉴权；API Key / PAT 须具备 flow.job:read（见 x-perm）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowJobRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.QueryParameter("page_size", "页大小").DataType("integer")).
		Param(restful.QueryParameter("page_number", "页码").DataType("integer")).
		Param(restful.QueryParameter("keywords", "关键词").DataType("string")).
		Param(restful.QueryParameter("name", "Job名称").DataType("string")).
		Param(restful.QueryParameter("status", "状态: draft/published/deprecated").DataType("string")).
		Param(restful.QueryParameter("runner_type", "执行器类型").DataType("string")).
		Param(restful.QueryParameter("purpose", "适用场景: general/pipeline/blueprint/secret_rotation/cron").DataType("string")).
		Param(restful.QueryParameter("category", "一级能力分类").DataType("string")).
		Param(restful.QueryParameter("subcategory", "二级细分").DataType("string")).
		Writes(JobSet{}).
		Returns(200, "OK", JobSet{}))

	ws.Route(ws.GET("/catalog").To(h.QueryRunnerCatalog).
		Doc("Runner 参数目录").
		Notes("Runner 参数目录。需鉴权；API Key / PAT 须具备 flow.job:read（见 x-perm）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowJobRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.QueryParameter("runner_type", "执行器类型，如 docker_runner").DataType("string")).
		Writes(job.RunnerCatalogSet{}).
		Returns(200, "OK", job.RunnerCatalogSet{}))

	// /catalog 已被 Runner 占用；状态/用途/分类等枚举走 /enum-catalog
	ws.Route(ws.GET("/enum-catalog").To(h.GetJobEnumCatalog).
		Doc("Job 枚举字典（状态/适用场景/能力分类等；前端筛选项唯一数据源）").
		Notes("Job 枚举字典（状态/适用场景/能力分类等；前端筛选项唯一数据源）。返回枚举/选项目录。需鉴权；API Key / PAT 须具备 flow.job:read（见 x-perm）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowJobRead)).
		Metadata(middleware.OpenAPI(true)).
		Writes(job.EnumCatalog{}).
		Returns(200, "OK", job.EnumCatalog{}))

	ws.Route(ws.GET("/subcategories").To(h.ListJobSubcategories).
		Doc("本空间某一级下已出现的二级分类（供筛选与表单合并 catalog）").
		Notes("本空间某一级下已出现的二级分类（供筛选与表单合并 catalog）。需鉴权；API Key / PAT 须具备 flow.job:read（见 x-perm）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowJobRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.QueryParameter("category", "一级能力分类").DataType("string").Required(true)).
		Writes(job.SubcategorySet{}).
		Returns(200, "OK", job.SubcategorySet{}))

	ws.Route(ws.GET("/{id}").To(h.DescribeJob).
		Doc("Job详情查询").
		Notes("Job详情查询。需鉴权；API Key / PAT 须具备 flow.job:read（见 x-perm）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowJobRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.PathParameter("id", "Job Id 或名称")).
		Writes(job.Job{}).
		Returns(200, "OK", job.Job{}))

	ws.Route(ws.POST("").To(h.CreateJob).
		Doc("创建Job").
		Notes("创建Job。请求体字段见 Schema；成功返回资源对象。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowJobManage)).
		Reads(job.CreateJobRequest{}).
		Writes(job.Job{}).
		Returns(200, "OK", job.Job{}))

	ws.Route(ws.PUT("/{id}").To(h.UpdateJob).
		Doc("更新Job（仅草案）").
		Notes("更新Job（仅草案）。请求体字段见 Schema；成功返回资源对象。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowJobManage)).
		Param(restful.PathParameter("id", "Job Id")).
		Reads(job.UpdateJobRequest{}).
		Writes(job.Job{}).
		Returns(200, "OK", job.Job{}).
		Returns(404, "Not Found", nil))

	ws.Route(ws.POST("/{id}/status").To(h.ChangeJobStatus).
		Doc("变更Job生命周期状态（发布/撤回/废弃/恢复）").
		Notes("变更Job生命周期状态（发布/撤回/废弃/恢复）。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowJobManage)).
		Param(restful.PathParameter("id", "Job Id")).
		Reads(job.ChangeJobStatusRequest{}).
		Writes(job.Job{}).
		Returns(200, "OK", job.Job{}).
		Returns(404, "Not Found", nil))

	ws.Route(ws.DELETE("").To(h.DeleteJob).
		Doc("删除Job（仅草案或已废弃）").
		Notes("删除Job（仅草案或已废弃）。请求体字段见 Schema；成功返回资源对象。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowJobManage)).
		Reads(job.DeleteJobRequest{}).
		Writes(job.Job{}).
		Returns(200, "OK", job.Job{}).
		Returns(404, "Not Found", nil))

	return nil
}

type JobSet struct {
	Total int64      `json:"total" description:"总数"`
	Items []*job.Job `json:"items" description:"列表项"`
}
