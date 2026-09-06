package blueprint

import (
	"context"

	"github.com/infraboard/shipdeck/server/flow/pipeline"

	"github.com/infraboard/mcube/v2/http/request"
	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/types"
)

const APP_NAME = "blueprint"

func GetService() Service {
	return ioc.Controller().Get(APP_NAME).(Service)
}

// Service 蓝图服务面。
// MVP：CRUD / 展开 / Run / Preview / Close / ComputeStatus。
// Phase 2–3：推进态 / Stage owner / 打回。
type Service interface {
	CreateBlueprint(ctx context.Context, req *CreateBlueprintRequest) (*Blueprint, error)
	QueryBlueprint(ctx context.Context, req *QueryBlueprintRequest) (*types.Set[*Blueprint], error)
	DescribeBlueprint(ctx context.Context, req *DescribeBlueprintRequest) (*Blueprint, error)
	UpdateBlueprint(ctx context.Context, req *UpdateBlueprintRequest) (*Blueprint, error)
	CloseBlueprint(ctx context.Context, req *CloseBlueprintRequest) (*Blueprint, error)
	RunBlueprintPipeline(ctx context.Context, req *RunBlueprintPipelineRequest) (*pipeline.PipelineTask, error)
	PreviewBlueprintPlanRun(ctx context.Context, req *PreviewBlueprintPlanRunRequest) (*PlanRunPreview, error)
	ComputeBlueprintStatus(ctx context.Context, req *ComputeBlueprintStatusRequest) (*Blueprint, error)
	ListScenarios(ctx context.Context) ([]*ScenarioInfo, error)
	PreviewPlans(ctx context.Context, req *PreviewBlueprintPlansRequest) (*PreviewBlueprintPlansResponse, error)
	ValidateBlueprintTemplate(ctx context.Context, req *ValidateBlueprintTemplateRequest) error

	// Phase 2
	ListEntityStageStates(ctx context.Context, req *ListEntityStageStatesRequest) ([]*EntityStageState, error)
	CompleteEntityStage(ctx context.Context, req *CompleteEntityStageRequest) (*CompleteEntityStageResponse, error)

	// Phase 3
	CreateStageRollback(ctx context.Context, req *CreateStageRollbackRequest) (*CreateStageRollbackResponse, error)
	QueryStageRollbacks(ctx context.Context, req *QueryStageRollbacksRequest) ([]*StageRollback, error)
	PatchStageParams(ctx context.Context, req *PatchStageParamsRequest) (*Blueprint, error)
	PatchStageDynamicEnv(ctx context.Context, req *PatchStageDynamicEnvRequest) (*Blueprint, error)
	UnwindStageRollback(ctx context.Context, req *UnwindStageRollbackRequest) (*UnwindStageRollbackResponse, error)
	RevokeStageRollback(ctx context.Context, req *RevokeStageRollbackRequest) (*RevokeStageRollbackResponse, error)
	QueryStageRollbackMetrics(ctx context.Context, req *QueryStageRollbackMetricsRequest) (*StageRollbackMetricsResponse, error)
}

func NewQueryBlueprintRequest() *QueryBlueprintRequest {
	return &QueryBlueprintRequest{
		PageRequest: request.NewDefaultPageRequest(),
	}
}

type QueryBlueprintRequest struct {
	*request.PageRequest
	SkipPage               bool               `json:"skip_page" form:"skip_page"`
	Namespace              string             `json:"namespace" form:"namespace" description:"所属空间 code"`
	Status                 []BlueprintStatus  `json:"status,omitempty" form:"status"`
	ScenarioName           []string           `json:"scenario_name,omitempty" form:"scenario_name"`
	Catalog                string             `json:"catalog,omitempty" form:"catalog"`
	Keywords               string             `json:"keywords,omitempty" form:"keywords"`
	PublishType            string             `json:"publish_type,omitempty" form:"publish_type"`
	AppId                  string             `json:"app_id,omitempty" form:"app_id"`
	AppType                string             `json:"app_type,omitempty" form:"app_type"`
	PipelineTemplateID     string             `json:"pipeline_template_id,omitempty" form:"pipeline_template_id" description:"流水线模板 Id"`
	Outcome                []BlueprintOutcome `json:"outcome,omitempty" form:"outcome"`
	WithRefPipelineTasks   bool               `json:"with_ref_pipeline_tasks,omitempty" form:"with_ref_pipeline_tasks"`
	WithRollbackSummary    bool               `json:"with_rollback_summary,omitempty" form:"with_rollback_summary"`
}

type DescribeBlueprintRequest struct {
	BlueprintId           string `json:"blueprint_id" form:"-" description:"blueprint Id"`
	Namespace             string `json:"namespace,omitempty" form:"namespace"`
	WithRefPipelineTasks  bool   `json:"with_ref_pipeline_tasks,omitempty" form:"with_ref_pipeline_tasks"`
	WithEntityStageStates bool   `json:"with_entity_stage_states,omitempty" form:"with_entity_stage_states"`
}

type CreateBlueprintRequest struct {
	Creator string `json:"creator,omitempty" description:"creator"`
	BlueprintSpec
}

type UpdateBlueprintRequest struct {
	BlueprintId   string                         `json:"blueprint_id" form:"-" description:"蓝图 Id（路径已带时可省略）"`
	Namespace     string                         `json:"namespace,omitempty" description:"所属空间 code"`
	Name          string                         `json:"name,omitempty" description:"蓝图名称"`
	Description   string                         `json:"description,omitempty" description:"蓝图描述"`
	InputParams   map[string]any                 `json:"input_params,omitempty" description:"场景输入参数"`
	PipelinePlans []*pipeline.RunPipelineRequest `json:"pipeline_plans,omitempty" description:"流水线计划列表"`
	Labels        map[string]string              `json:"labels,omitempty" description:"标签"`
	ActorEmail    string                         `json:"-"`
	IsAdmin       bool                           `json:"-"`
}

type CloseBlueprintRequest struct {
	BlueprintId string `json:"blueprint_id" form:"-" description:"blueprint Id"`
	Namespace   string `json:"namespace,omitempty" description:"所属空间 code"`
	CloseNote   string `json:"close_note,omitempty" description:"close note"`
	Reason      string `json:"reason,omitempty" description:"原因"`
}

type ComputeBlueprintStatusRequest struct {
	BlueprintId string `json:"blueprint_id" form:"-" description:"blueprint Id"`
	Namespace   string `json:"namespace,omitempty"`
}

type RunBlueprintPipelineRequest struct {
	BlueprintId    string         `json:"blueprint_id" form:"-" description:"blueprint Id"`
	Namespace      string         `json:"namespace,omitempty" description:"所属空间 code"`
	PlanKey        string         `json:"plan_key" form:"plan_key" description:"计划 key"`
	ParamOverrides map[string]any `json:"param_overrides,omitempty" description:"param overrides"`
}

type PreviewBlueprintPlanRunRequest struct {
	BlueprintId string `json:"blueprint_id" form:"-" description:"蓝图 Id"`
	Namespace   string `json:"namespace,omitempty" description:"所属空间 code"`
	PlanKey     string `json:"plan_key" form:"plan_key" description:"计划 key"`
}

type PreviewBlueprintPlansRequest struct {
	ScenarioName string         `json:"scenario_name" description:"场景名"`
	Namespace    string         `json:"namespace,omitempty" description:"所属空间 code"`
	InputParams  map[string]any `json:"input_params" description:"场景输入参数"`
}

type ValidateBlueprintTemplateRequest struct {
	ScenarioName string         `json:"scenario_name" description:"场景名"`
	TemplateId   string         `json:"template_id" description:"待校验的流水线模板 Id"`
	Namespace    string         `json:"namespace,omitempty" description:"所属空间 code"`
	InputParams  map[string]any `json:"input_params,omitempty" description:"场景输入参数（可选）"`
}

// PlanRunPreview 单计划执行前预览。
type PlanRunPreview struct {
	PlanKey           string            `json:"plan_key" description:"计划 key"`
	TemplateId        string            `json:"template_id,omitempty" description:"流水线模板 Id"`
	Namespace         string            `json:"namespace,omitempty" description:"所属空间 code"`
	Params            map[string]string `json:"params,omitempty" description:"已解析参数"`
	MissingParams     []string          `json:"missing_params,omitempty" description:"仍缺失的参数名"`
	GateBlocked       bool              `json:"gate_blocked" description:"门禁是否阻断"`
	GateReason        string            `json:"gate_reason,omitempty" description:"门禁阻断原因"`
	AdmissionBlocked  bool              `json:"admission_blocked,omitempty" description:"准入策略是否阻断"`
	AwaitingConfirm   bool              `json:"awaiting_confirmation,omitempty" description:"是否等待人工确认"`
	Ready             bool              `json:"ready" description:"是否就绪"`
	Labels            map[string]string `json:"labels,omitempty" description:"预览标签"`
}

// ScenarioInfo 场景清单项。
type ScenarioInfo struct {
	Name           string           `json:"name" description:"名称"`
	Title          string           `json:"title" description:"标题"`
	Description    string           `json:"description,omitempty" description:"描述"`
	SupportsStages bool             `json:"supports_stages"`
	Contract       ScenarioContract `json:"contract,omitempty"`
}

// ListEntityStageStatesRequest Phase 2。
type ListEntityStageStatesRequest struct {
	BlueprintId string `json:"blueprint_id" form:"-" description:"blueprint Id"`
	Namespace   string `json:"namespace,omitempty"`
}

// CompleteEntityStageRequest Phase 2。
type CompleteEntityStageRequest struct {
	BlueprintId     string           `json:"blueprint_id" form:"-" description:"蓝图 Id"`
	Namespace       string           `json:"namespace,omitempty" description:"所属空间 code"`
	Entity          string           `json:"entity" description:"实体标识（如服务/模块）"`
	Stage           string           `json:"stage" description:"要确认完成的阶段"`
	HandoffNote     string           `json:"handoff_note,omitempty" description:"交接说明"`
	HandoffURL      string           `json:"handoff_url,omitempty" description:"交接链接"`
	CompletionDoc   string           `json:"completion_doc,omitempty" description:"完成文档"`
	CompletionLinks []CompletionLink `json:"completion_links,omitempty" description:"完成相关链接"`
	ActorEmail      string           `json:"-"`
	IsAdmin         bool             `json:"-"`
}

type CompleteEntityStageResponse struct {
	State *EntityStageState `json:"state,omitempty" description:"完成后的实体阶段状态"`
}
