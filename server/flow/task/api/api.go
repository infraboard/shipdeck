package api

import (
	"github.com/infraboard/shipdeck/server/flow/task"
	"github.com/infraboard/shipdeck/server/mcenter/permission"
	"github.com/infraboard/shipdeck/server/mcenter/token/middleware"

	restfulspec "github.com/emicklei/go-restful-openapi/v2"
	"github.com/emicklei/go-restful/v3"
	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/ioc/config/gorestful"
)

func init() {
	ioc.Api().Registry(&TaskRestfulApiHandler{})
}

type TaskRestfulApiHandler struct {
	ioc.ObjectImpl

	svc task.Service
}

func (h *TaskRestfulApiHandler) Name() string {
	return "tasks"
}

func (h *TaskRestfulApiHandler) Init() error {
	h.svc = task.GetService()

	tags := []string{"Task管理"}
	ws := gorestful.ObjectRouter(h)

	ws.Route(ws.GET("/catalog").To(h.TaskCatalog).
		Doc("任务状态字典").
		Notes("任务状态字典。无筛选参数；返回枚举/选项供前端与集成方使用。需鉴权；API Key / PAT 须具备本接口权限（见 x-perm）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowTaskRead)).
		Metadata(middleware.OpenAPI(true)).
		Returns(200, "OK", task.TaskCatalog{}))

	ws.Route(ws.GET("/analytics").To(h.QueryTaskAnalytics).
		Doc("任务执行分析").
		Notes("按时间窗聚合当前空间任务的排队/执行耗时与慢 Job 排行。需鉴权；API Key / PAT 须具备本接口权限（见 x-perm）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowTaskRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.QueryParameter("window", "时间窗 24h|7d|30d").DataType("string")).
		Param(restful.QueryParameter("ref_job_name", "关联 Job 名称").DataType("string")).
		Writes(task.TaskAnalytics{}).
		Returns(200, "OK", task.TaskAnalytics{}))

	ws.Route(ws.POST("").To(h.RunTask).
		Doc("运行任务").
		Notes("运行任务。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowJobManage)).
		Reads(task.Task{}).
		Writes(task.Task{}).
		Returns(200, "OK", task.Task{}))

	ws.Route(ws.GET("/{id}").To(h.DescribeTask).
		Doc("查询任务详情").
		Notes("查询任务详情。支持分页与筛选（见 Query 参数）。需鉴权；API Key / PAT 须具备本接口权限（见 x-perm）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowTaskRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.PathParameter("id", "任务ID").DataType("string")).
		Writes(task.Task{}).
		Returns(200, "OK", task.Task{}))

	ws.Route(ws.GET("").To(h.QueryTask).
		Doc("查询任务列表").
		Notes("查询任务列表。支持分页与筛选（见 Query 参数）。需鉴权；API Key / PAT 须具备本接口权限（见 x-perm）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowTaskRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.QueryParameter("page_size", "页大小").DataType("integer")).
		Param(restful.QueryParameter("page_number", "页码").DataType("integer")).
		Param(restful.QueryParameter("status", "任务状态").DataType("string")).
		Param(restful.QueryParameter("ref_job_name", "关联 Job 名称").DataType("string")).
		Param(restful.QueryParameter("scheduled_agent_id", "调度 Agent Id").DataType("string")).
		Param(restful.QueryParameter("order_by", "排序 create_at|run_ms|queue_ms|total_ms").DataType("string")).
		Param(restful.QueryParameter("min_run_ms", "最小执行耗时毫秒").DataType("integer")).
		Param(restful.QueryParameter("min_queue_ms", "最小排队耗时毫秒").DataType("integer")).
		Param(restful.QueryParameter("wait_reason", "容量排队原因 occupancy|no_agent|env_paused").DataType("string")).
		Param(restful.QueryParameter("window", "时间窗 24h|7d|30d").DataType("string")).
		Param(restful.QueryParameter("since", "创建时间下界 RFC3339").DataType("string")).
		Writes(TaskSet{}).
		Returns(200, "OK", TaskSet{}))

	ws.Route(ws.POST("/{id}/cancel").To(h.CancelTask).
		Doc("取消任务").
		Notes("先落账 cancel_requested，再尽力向 Agent 下发 cancel。pending/queued 立刻 canceled。force=true 立刻 SIGKILL。任务已终态时原样返回。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowJobManage)).
		Param(restful.PathParameter("id", "任务ID").DataType("string")).
		Reads(task.CancelTaskRequest{}).
		Writes(task.Task{}).
		Returns(200, "OK", task.Task{}))

	return nil
}

type TaskSet struct {
	Total int64        `json:"total" description:"总数"`
	Items []*task.Task `json:"items" description:"列表项"`
}
