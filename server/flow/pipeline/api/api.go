package api

import (
	"github.com/infraboard/shipdeck/server/flow/pipeline"
	"github.com/infraboard/shipdeck/server/flow/task"
	"github.com/infraboard/shipdeck/server/flow/template"
	"github.com/infraboard/shipdeck/server/mcenter/permission"
	"github.com/infraboard/shipdeck/server/mcenter/token/middleware"
	"github.com/infraboard/shipdeck/server/pkg/sseutil"

	restfulspec "github.com/emicklei/go-restful-openapi/v2"
	"github.com/emicklei/go-restful/v3"
	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/ioc/config/gorestful"
)

func init() {
	ioc.Api().Registry(&PipelineRestfulApiHandler{})
}

type PipelineRestfulApiHandler struct {
	ioc.ObjectImpl
	svc         pipeline.Service
	templateSvc template.Service
	taskSvc     task.Service
}

func (h *PipelineRestfulApiHandler) Name() string {
	return pipeline.AppName
}

type PipelineTaskSet struct {
	Total int64                    `json:"total" description:"总数"`
	Items []*pipeline.PipelineTask `json:"items" description:"列表项"`
}

func (h *PipelineRestfulApiHandler) Init() error {
	h.svc = pipeline.GetService()
	h.templateSvc = template.GetService()
	h.taskSvc = task.GetService()

	tags := []string{"流水线编排"}
	ws := gorestful.ObjectRouter(h)

	ws.Route(ws.GET("/catalog").To(h.PipelineTaskCatalog).
		Doc("流水线运行字典").
		Notes("流水线运行字典。无筛选参数；返回枚举/选项供前端与集成方使用。需鉴权；API Key / PAT 须具备本接口权限（见 x-perm）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowPipelineRead)).
		Metadata(middleware.OpenAPI(true)).
		Writes(pipeline.PipelineTaskCatalog{}).
		Returns(200, "OK", pipeline.PipelineTaskCatalog{}))

	ws.Route(ws.POST("").To(h.RunPipeline).
		Doc("运行流水线").
		Notes("CI/CD 或控制台发起一次流水线运行。优先传 template_id（由模板展开 DAG）；也可直接传 tasks 内联节点。\n\n"+
			"namespace 为所属空间；params 供步骤 when/脚本读取；labels 可挂业务标签（如 blueprint_plan_key）。\n\n"+
			"返回 PipelineTask（含 id），后续可用列表/详情/SSE、取消、审核、重跑等接口操作。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowPipelineRun)).
		Metadata(middleware.OpenAPI(true)).
		Reads(pipeline.RunPipelineRequest{}).
		Writes(pipeline.PipelineTask{}).
		Returns(200, "立即获锁启动", pipeline.PipelineTask{}).
		Returns(202, "准入等待（admission_state=waiting）", pipeline.PipelineTask{}).
		Returns(409, "资源组忙 / 同指纹合并拒绝", map[string]any{}).
		Returns(429, "准入等待已满 ADMISSION_QUEUE_FULL", map[string]any{}))

	ws.Route(ws.GET("").To(h.QueryPipelineTask).
		Doc("流水线运行列表").
		Notes("流水线运行列表。支持分页与筛选（见 Query 参数）。需鉴权；API Key / PAT 须具备本接口权限（见 x-perm）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowPipelineRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.QueryParameter("page_size", "页大小").DataType("integer")).
		Param(restful.QueryParameter("page_number", "页码").DataType("integer")).
		Param(restful.QueryParameter("namespace", "所属空间").DataType("string")).
		Param(restful.QueryParameter("keywords", "关键词").DataType("string")).
		Param(restful.QueryParameter("run_by", "发起人").DataType("string")).
		Param(restful.QueryParameter("status", "状态").DataType("string")).
		Param(restful.QueryParameter("template_id", "模板 ID").DataType("string")).
		Param(restful.QueryParameter("concurrency_group", "并发组").DataType("string")).
		Param(restful.QueryParameter("trigger_source", "触发来源").DataType("string")).
		Param(restful.QueryParameter("admission_state", "准入状态 waiting|acquired|none").DataType("string")).
		Param(restful.QueryParameter("parked", "驻留 audit|waiting").DataType("string")).
		Param(restful.QueryParameter("anomaly", "异常类型，见 catalog anomaly_kinds").DataType("string")).
		Param(restful.QueryParameter("order_by", "排序 start_at|run_ms").DataType("string")).
		Param(restful.QueryParameter("min_run_ms", "最小墙钟耗时毫秒").DataType("integer")).
		Param(restful.QueryParameter("window", "时间窗 24h|7d|30d").DataType("string")).
		Param(restful.QueryParameter("since", "开始时间下界 RFC3339").DataType("string")).
		Param(restful.QueryParameter("with_template_name", "填充模板名称").DataType("boolean")).
		Param(restful.QueryParameter("with_tasks", "填充子任务（列表进度）").DataType("boolean")).
		Writes(PipelineTaskSet{}).
		Returns(200, "OK", PipelineTaskSet{}))

	ws.Route(ws.GET("/admission_stats").To(h.DescribeAdmissionStats).
		Doc("准入闸观测").
		Notes("返回空间 waiting/holding 深度与本进程拒绝/入队计数，用于区分「等资源组」与 Agent 排队。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowPipelineRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.QueryParameter("namespace", "所属空间").DataType("string")).
		Writes(pipeline.AdmissionStats{}).
		Returns(200, "OK", pipeline.AdmissionStats{}))

	ws.Route(ws.GET("/analytics").To(h.QueryPipelineAnalytics).
		Doc("流水线运行分析").
		Notes("按时间窗聚合当前空间流水线运行的墙钟耗时、慢模板与失败/准入/审核等异常。需鉴权。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowPipelineRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.QueryParameter("window", "时间窗 24h|7d|30d").DataType("string")).
		Param(restful.QueryParameter("template_id", "模板 ID").DataType("string")).
		Writes(pipeline.PipelineAnalytics{}).
		Returns(200, "OK", pipeline.PipelineAnalytics{}))

	ws.Route(ws.POST("/sync").To(h.SyncPipeline).
		Doc("同步/重扫流水线状态").
		Notes("对指定 pipeline_task_ids 触发状态重扫（聚合子任务进度、刷新终态）。适合外部系统怀疑状态滞后时调用。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowPipelineRun)).
		Metadata(middleware.OpenAPI(true)).
		Reads(pipeline.SyncPipelineRequest{}).
		Returns(200, "OK", map[string]string{}))

	ws.Route(ws.POST("/cancel").To(h.CancelPipeline).
		Doc("取消流水线运行").
		Notes("取消仍在进行中的流水线。body 传 pipeline_task_id；reason 可选写入取消原因。已终态运行会返回错误。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowPipelineRun)).
		Metadata(middleware.OpenAPI(true)).
		Reads(pipeline.CancelPipelineRequest{}).
		Writes(pipeline.PipelineTask{}).
		Returns(200, "OK", pipeline.PipelineTask{}))

	ws.Route(ws.POST("/{id}/cancel").To(h.CancelPipelineByID).
		Doc("取消指定流水线运行").
		Notes("路径 id 即 pipeline_task_id；语义同 POST /cancel。body 中 pipeline_task_id 可省略。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowPipelineRun)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.PathParameter("id", "流水线运行 ID")).
		Reads(pipeline.CancelPipelineRequest{}).
		Writes(pipeline.PipelineTask{}).
		Returns(200, "OK", pipeline.PipelineTask{}))

	ws.Route(ws.POST("/rerun").To(h.RerunTask).
		Doc("重跑流水线内任务").
		Notes("对单个子任务重跑。clone=true 时复制新任务节点；false 则在原任务上重置状态再调度。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowPipelineRun)).
		Metadata(middleware.OpenAPI(true)).
		Reads(pipeline.RerunTaskRequest{}).
		Returns(200, "OK", map[string]any{}))

	ws.Route(ws.POST("/rerun_from_checkpoint").To(h.RerunFromCheckpoint).
		Doc("从检查点回退重跑").
		Notes("从失败节点的祖先检查点回退：checkpoint_name 须为 failed_task_id 的上游节点名，其后节点会被重置并重新调度。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowPipelineRun)).
		Metadata(middleware.OpenAPI(true)).
		Reads(pipeline.RerunFromCheckpointRequest{}).
		Returns(200, "OK", map[string]any{}))

	ws.Route(ws.POST("/audit").To(h.AuditTask).
		Doc("人工审核待审核步骤（approve/retry/reject）").
		Notes("对 pending_audit 步骤做人工决策。action：approve 通过继续、retry 重试该步、reject 拒绝并失败流水线。reason 建议填写便于审计。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowPipelineRun)).
		Metadata(middleware.OpenAPI(true)).
		Reads(pipeline.AuditTaskRequest{}).
		Writes(pipeline.PipelineTask{}).
		Returns(200, "OK", pipeline.PipelineTask{}))

	ws.Route(ws.POST("/resume_waiting").To(h.ResumeWaitingTask).
		Doc("手动唤醒等待中的有状态步骤").
		Notes("唤醒 waiting（有状态等待）子任务，使其立即进入下一轮调度。外部系统回调请优先用免登录的 /callback + token。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowPipelineRun)).
		Metadata(middleware.OpenAPI(true)).
		Reads(pipeline.ResumeWaitingTaskRequest{}).
		Returns(200, "OK", map[string]any{}))

	ws.Route(ws.POST("/callback").To(h.CallbackResumeTask).
		Doc("外部系统凭 callback token：resume|heartbeat|success|failure（免登录）").
		Notes("外部系统凭 callback token：resume|heartbeat|success|failure（免登录）。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(false)).
		Reads(pipeline.CallbackResumeTaskRequest{}).
		Returns(200, "OK", map[string]any{}))

	ws.Route(ws.GET("/watch").To(h.WatchPipelineTasks).
		Doc("流水线运行列表 SSE 批量订阅").
		Notes("流水线运行列表 SSE 批量订阅。支持分页与筛选（见 Query 参数）。需鉴权；API Key / PAT 须具备本接口权限（见 x-perm）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowPipelineRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.QueryParameter("ids", "流水线运行 ID 列表，逗号分隔").DataType("string")).
		Produces(sseutil.MIMEEventStream).
		Returns(200, "OK", nil))

	ws.Route(ws.GET("/{id}/events").To(h.StreamPipelineTaskEvents).
		Doc("流水线运行详情 SSE 推送").
		Notes("流水线运行详情 SSE 推送。路径参数见 Path；部分字段可能按 Query 展开装配。需鉴权；API Key / PAT 须具备本接口权限（见 x-perm）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowPipelineRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.PathParameter("id", "流水线运行 ID")).
		Param(restful.QueryParameter("with_template_name", "填充模板名称").DataType("boolean")).
		Produces(sseutil.MIMEEventStream).
		Returns(200, "OK", nil))

	ws.Route(ws.GET("/{id}").To(h.DescribePipelineTask).
		Doc("流水线运行详情").
		Notes("流水线运行详情。路径参数见 Path；部分字段可能按 Query 展开装配。需鉴权；API Key / PAT 须具备本接口权限（见 x-perm）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowPipelineRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.PathParameter("id", "流水线运行 ID")).
		Param(restful.QueryParameter("with_template_name", "填充模板名称").DataType("boolean")).
		Writes(pipeline.PipelineTask{}).
		Returns(200, "OK", pipeline.PipelineTask{}))

	return nil
}
