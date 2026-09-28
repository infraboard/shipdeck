package api

import (
	"github.com/infraboard/shipdeck/server/flow/blueprint"
	"github.com/infraboard/shipdeck/server/flow/pipeline"
	"github.com/infraboard/shipdeck/server/mcenter/permission"
	"github.com/infraboard/shipdeck/server/mcenter/token/middleware"

	restfulspec "github.com/emicklei/go-restful-openapi/v2"
	"github.com/emicklei/go-restful/v3"
	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/ioc/config/gorestful"
)

func init() {
	ioc.Api().Registry(&BlueprintRestfulApiHandler{})
}

type BlueprintRestfulApiHandler struct {
	ioc.ObjectImpl
	svc blueprint.Service
}

func (h *BlueprintRestfulApiHandler) Name() string {
	return blueprint.APP_NAME
}

func (h *BlueprintRestfulApiHandler) Init() error {
	h.svc = blueprint.GetService()
	tags := []string{"蓝图编排"}
	ws := gorestful.ObjectRouter(h)

	// 固定路径须在 /{id} 之前
	ws.Route(ws.GET("/scenarios").To(h.ListScenarios).
		Doc("蓝图场景列表").
		Notes("蓝图场景列表。支持分页与筛选（见 Query 参数）。需鉴权；API Key / PAT 须具备本接口权限（见 x-perm）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowBlueprintRead)).
		Metadata(middleware.OpenAPI(true)).
		Writes([]*blueprint.ScenarioInfo{}).
		Returns(200, "OK", []*blueprint.ScenarioInfo{}))

	ws.Route(ws.POST("/preview-plans").To(h.PreviewPlans).
		Doc("创建前预览流水线计划").
		Notes("按 scenario_name + input_params 展开将要生成的流水线计划列表，创建蓝图前用来核对计划与参数。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowBlueprintRead)).
		Metadata(middleware.OpenAPI(true)).
		Reads(blueprint.PreviewBlueprintPlansRequest{}).
		Writes(blueprint.PreviewBlueprintPlansResponse{}).
		Returns(200, "OK", blueprint.PreviewBlueprintPlansResponse{}))

	ws.Route(ws.POST("/validate-template").To(h.ValidateBlueprintTemplate).
		Doc("校验模板是否支持蓝图场景").
		Notes("检查 template_id 是否满足指定 scenario 的契约（阶段/参数等）。创建或绑定时可先调用。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowBlueprintRead)).
		Metadata(middleware.OpenAPI(true)).
		Reads(blueprint.ValidateBlueprintTemplateRequest{}).
		Returns(200, "OK", nil))

	ws.Route(ws.GET("/stage-rollback-metrics").To(h.QueryStageRollbackMetrics).
		Doc("打回指标聚合").
		Notes("打回指标聚合。需鉴权；API Key / PAT 须具备本接口权限（见 x-perm）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowBlueprintRead)).
		Metadata(middleware.OpenAPI(true)).
		Writes(blueprint.StageRollbackMetricsResponse{}).
		Returns(200, "OK", blueprint.StageRollbackMetricsResponse{}))

	ws.Route(ws.GET("").To(h.QueryBlueprint).
		Doc("蓝图列表").
		Notes("蓝图列表。支持分页与筛选（见 Query 参数）。需鉴权；API Key / PAT 须具备本接口权限（见 x-perm）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowBlueprintRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.QueryParameter("page_size", "页大小").DataType("integer")).
		Param(restful.QueryParameter("page_number", "页码").DataType("integer")).
		Param(restful.QueryParameter("namespace", "所属空间").DataType("string")).
		Param(restful.QueryParameter("keywords", "关键词").DataType("string")).
		Param(restful.QueryParameter("app_type", "应用类型（匹配 input_params）").DataType("string")).
		Param(restful.QueryParameter("with_ref_pipeline_tasks", "附带关联流水线").DataType("boolean")).
		Writes(BlueprintSet{}).
		Returns(200, "OK", BlueprintSet{}))

	ws.Route(ws.POST("").To(h.CreateBlueprint).
		Doc("创建蓝图").
		Notes("创建蓝图。请求体字段见 Schema；成功返回资源对象。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowBlueprintManage)).
		Reads(blueprint.CreateBlueprintRequest{}).
		Writes(blueprint.Blueprint{}).
		Returns(200, "OK", blueprint.Blueprint{}))

	ws.Route(ws.GET("/{id}").To(h.DescribeBlueprint).
		Doc("蓝图详情").
		Notes("蓝图详情。路径参数见 Path；部分字段可能按 Query 展开装配。需鉴权；API Key / PAT 须具备本接口权限（见 x-perm）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowBlueprintRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.PathParameter("id", "蓝图 ID")).
		Param(restful.QueryParameter("with_ref_pipeline_tasks", "附带关联流水线；默认 true，传 false 可关闭").DataType("boolean")).
		Param(restful.QueryParameter("with_entity_stage_states", "附带推进态与打回摘要；默认 true，传 false 可关闭").DataType("boolean")).
		Writes(blueprint.Blueprint{}).
		Returns(200, "OK", blueprint.Blueprint{}))

	ws.Route(ws.PUT("/{id}").To(h.UpdateBlueprint).
		Doc("更新蓝图").
		Notes("更新名称、描述、input_params、pipeline_plans、labels。打回态下部分字段可能受门禁限制，需结合打回相关接口。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowBlueprintRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.PathParameter("id", "蓝图 ID")).
		Reads(blueprint.UpdateBlueprintRequest{}).
		Writes(blueprint.Blueprint{}).
		Returns(200, "OK", blueprint.Blueprint{}))

	ws.Route(ws.POST("/{id}/close").To(h.CloseBlueprint).
		Doc("关单").
		Notes("关单。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowBlueprintManage)).
		Param(restful.PathParameter("id", "蓝图 ID")).
		Reads(blueprint.CloseBlueprintRequest{}).
		Writes(blueprint.Blueprint{}).
		Returns(200, "OK", blueprint.Blueprint{}))

	ws.Route(ws.POST("/{id}/run").To(h.RunBlueprintPipeline).
		Doc("执行蓝图计划").
		Notes("执行蓝图计划。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。\n\n"+
			"若进入准入等待（admission_state=waiting）返回 202；资源组忙/合并拒绝 409；准入等待已满 429。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowBlueprintManage)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.PathParameter("id", "蓝图 ID")).
		Reads(blueprint.RunBlueprintPipelineRequest{}).
		Writes(pipeline.PipelineTask{}).
		Returns(200, "立即获锁启动", pipeline.PipelineTask{}).
		Returns(202, "准入等待（admission_state=waiting）", pipeline.PipelineTask{}).
		Returns(409, "资源组忙 / 同指纹合并拒绝", map[string]any{}).
		Returns(429, "准入等待已满 ADMISSION_QUEUE_FULL", map[string]any{}))

	ws.Route(ws.POST("/{id}/preview-run").To(h.PreviewBlueprintPlanRun).
		Doc("执行前预览（参数+门禁）").
		Notes("对指定 plan_key 预览执行条件：缺参、门禁、准入等。ready=true 后再调执行接口。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowBlueprintRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.PathParameter("id", "蓝图 ID")).
		Reads(blueprint.PreviewBlueprintPlanRunRequest{}).
		Writes(blueprint.PlanRunPreview{}).
		Returns(200, "OK", blueprint.PlanRunPreview{}))

	ws.Route(ws.POST("/{id}/compute-status").To(h.ComputeBlueprintStatus).
		Doc("重算蓝图状态（兜底）").
		Notes("重算蓝图状态（兜底）。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowBlueprintManage)).
		Param(restful.PathParameter("id", "蓝图 ID")).
		Writes(blueprint.Blueprint{}).
		Returns(200, "OK", blueprint.Blueprint{}))

	// Phase 2：推进态
	ws.Route(ws.GET("/{id}/entity-stages").To(h.ListEntityStageStates).
		Doc("实体阶段推进态列表").
		Notes("实体阶段推进态列表。支持分页与筛选（见 Query 参数）。需鉴权；API Key / PAT 须具备本接口权限（见 x-perm）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowBlueprintRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.PathParameter("id", "蓝图 ID")).
		Writes([]*blueprint.EntityStageState{}).
		Returns(200, "OK", []*blueprint.EntityStageState{}))

	ws.Route(ws.POST("/{id}/entity-stages/complete").To(h.CompleteEntityStage).
		Doc("确认完成阶段").
		Notes("将某实体在指定阶段标记为已完成，可附交接说明/链接。用于多人协作推进态。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowBlueprintRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.PathParameter("id", "蓝图 ID")).
		Reads(blueprint.CompleteEntityStageRequest{}).
		Writes(blueprint.CompleteEntityStageResponse{}).
		Returns(200, "OK", blueprint.CompleteEntityStageResponse{}))

	// Phase 3：打回
	ws.Route(ws.GET("/{id}/stage-rollbacks").To(h.QueryStageRollbacks).
		Doc("打回单列表").
		Notes("打回单列表。支持分页与筛选（见 Query 参数）。需鉴权；API Key / PAT 须具备本接口权限（见 x-perm）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowBlueprintRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.PathParameter("id", "蓝图 ID")).
		Writes([]*blueprint.StageRollback{}).
		Returns(200, "OK", []*blueprint.StageRollback{}))

	ws.Route(ws.POST("/{id}/stage-rollback").To(h.CreateStageRollback).
		Doc("发起阶段打回").
		Notes("从 from_stage 发起打回。scope=all 打回全部实体，或 scope=entities + entities 列表。reason_markdown 必填。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowBlueprintRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.PathParameter("id", "蓝图 ID")).
		Reads(blueprint.CreateStageRollbackRequest{}).
		Writes(blueprint.CreateStageRollbackResponse{}).
		Returns(200, "OK", blueprint.CreateStageRollbackResponse{}))

	ws.Route(ws.PATCH("/{id}/stage-params").To(h.PatchStageParams).
		Doc("打回态 PATCH 阶段参数").
		Notes("打回态下补丁某实体阶段参数，便于修正后重新推进。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowBlueprintRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.PathParameter("id", "蓝图 ID")).
		Reads(blueprint.PatchStageParamsRequest{}).
		Writes(blueprint.Blueprint{}).
		Returns(200, "OK", blueprint.Blueprint{}))

	ws.Route(ws.PATCH("/{id}/stage-env").To(h.PatchStageDynamicEnv).
		Doc("PATCH 阶段动态环境").
		Notes("打回/推进过程中调整某阶段使用的 Agent 动态环境名（env_name）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowBlueprintRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.PathParameter("id", "蓝图 ID")).
		Reads(blueprint.PatchStageDynamicEnvRequest{}).
		Writes(blueprint.Blueprint{}).
		Returns(200, "OK", blueprint.Blueprint{}))

	ws.Route(ws.POST("/{id}/stage-rollback-unwind").To(h.UnwindStageRollback).
		Doc("部分解除打回").
		Notes("对打回单中部分 entities 解除打回，使其可继续推进；可传 rollback_id，空则取当前活跃打回单。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowBlueprintRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.PathParameter("id", "蓝图 ID")).
		Reads(blueprint.UnwindStageRollbackRequest{}).
		Writes(blueprint.UnwindStageRollbackResponse{}).
		Returns(200, "OK", blueprint.UnwindStageRollbackResponse{}))

	ws.Route(ws.POST("/{id}/stage-rollbacks/{rollback_id}/revoke").To(h.RevokeStageRollback).
		Doc("撤销打回（平台管理员，24h 内）").
		Notes("撤销打回（平台管理员，24h 内）。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowBlueprintManage)).
		Param(restful.PathParameter("id", "蓝图 ID")).
		Param(restful.PathParameter("rollback_id", "打回单 ID")).
		Reads(blueprint.RevokeStageRollbackRequest{}).
		Writes(blueprint.RevokeStageRollbackResponse{}).
		Returns(200, "OK", blueprint.RevokeStageRollbackResponse{}))

	return nil
}

type BlueprintSet struct {
	Total int64                   `json:"total" description:"总数"`
	Items []*blueprint.Blueprint `json:"items" description:"列表项"`
}
