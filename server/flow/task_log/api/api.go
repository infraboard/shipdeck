package api

import (
	tasklog "github.com/infraboard/shipdeck/server/flow/task_log"
	"github.com/infraboard/shipdeck/server/mcenter/permission"
	"github.com/infraboard/shipdeck/server/mcenter/token/middleware"
	"github.com/infraboard/shipdeck/server/pkg/sseutil"

	restfulspec "github.com/emicklei/go-restful-openapi/v2"
	"github.com/emicklei/go-restful/v3"
	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/ioc/config/gorestful"
)

func init() {
	ioc.Api().Registry(&TaskLogRestfulApiHandler{})
}

type TaskLogRestfulApiHandler struct {
	ioc.ObjectImpl

	// 依赖控制器
	svc tasklog.Service
}

func (h *TaskLogRestfulApiHandler) Name() string {
	return tasklog.APP_NAME
}

func (h *TaskLogRestfulApiHandler) Init() error {
	h.svc = tasklog.GetService()

	tags := []string{"日志管理"}
	ws := gorestful.ObjectRouter(h)

	ws.Route(ws.GET("/tasks/{task_id}/events").To(h.StreamTaskLogEvents).
		Doc("任务日志 SSE 推送").
		Notes("任务日志 SSE 推送。需鉴权；API Key / PAT 须具备本接口权限（见 x-perm）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowTaskLogRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.PathParameter("task_id", "任务 ID")).
		Produces(sseutil.MIMEEventStream).
		Returns(200, "OK", nil))

	ws.Route(ws.GET("/tasks/{task_id}").To(h.QueryTaskLog).
		Doc("Agent列表查询").
		Notes("Agent列表查询。支持分页与筛选（见 Query 参数）。需鉴权；API Key / PAT 须具备本接口权限（见 x-perm）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowTaskLogRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.QueryParameter("page_size", "页大小").DataType("integer")).
		Param(restful.QueryParameter("page_number", "页码").DataType("integer")).
		Writes(TaskLogSet{}).
		Returns(200, "OK", TaskLogSet{}))

	return nil
}

type TaskLogSet struct {
	Total int64              `json:"total" description:"总数"`
	Items []*tasklog.TaskLog `json:"items" description:"列表项"`
}
