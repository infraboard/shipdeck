package systemcomponent

import (
	"context"
	"strings"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/ioc/config/validator"
	"github.com/infraboard/mcube/v2/types"
)

// GetService 取系统组件服务。
func GetService() Service {
	return ioc.Controller().Get(APP_NAME).(Service)
}

// ListSet 统一构造"带总数"的列表返回。
//
// 为什么必须有这个帮助函数：只设 Items 忘了设 Total 时，接口会返回
// items 正常、total=0 —— 界面显示"0 条"却又列出内容。这个 bug 在本模块
// **真实犯了两次**（组件目录、安装记录），所以收敛成唯一入口。
func ListSet[T any](items []T) *types.Set[T] {
	set := types.New[T]()
	if items == nil {
		items = []T{}
	}
	set.Items = items
	set.Total = int64(len(items))
	return set
}

// Service 系统组件服务。
type Service interface {
	// QueryComponents 组件目录（含参数表与步骤）。
	QueryComponents(context.Context, *QueryComponentsRequest) (*types.Set[*Component], error)
	// InstallComponent 安装：物化单元与配置 → 按序部署 → 健康门禁 → 登记设施。
	InstallComponent(context.Context, *InstallComponentRequest) (*InstallResultView, error)
	// QueryInstalls 安装记录（"已安装的系统组件"的来源，含版本漂移）。
	QueryInstalls(context.Context, *QueryInstallsRequest) (*types.Set[*InstallRecord], error)
	// Rollback 回滚到某次成功安装的内容（用当时的快照重新物化）。
	Rollback(context.Context, *RollbackRequest) (*InstallResultView, error)
	// InspectDrift 主动巡检：当前有哪些已安装组件落后于平台版本。
	InspectDrift(context.Context, *InspectDriftRequest) (*types.Set[*DriftFinding], error)
}

// InspectDriftRequest 巡检请求。
type InspectDriftRequest struct {
	Namespace string `json:"namespace" form:"namespace" description:"平台空间 code"`
}

// RollbackRequest 回滚请求。
type RollbackRequest struct {
	// InstallId 回滚到哪一条成功安装记录（由路径参数填入）。
	InstallId string `json:"install_id" description:"目标安装记录 Id"`
	Namespace string `json:"namespace" form:"namespace" description:"平台空间 code"`
	Operator  string `json:"-" description:"操作人"`
}

// QueryComponentsRequest 查询组件目录。
type QueryComponentsRequest struct {
	Keywords string `json:"keywords" form:"keywords" description:"关键词"`
}

// QueryComponentsRequest 不做校验（无必填项）。
func (r *QueryComponentsRequest) Validate() error { return nil }

// InstallComponentRequest 安装系统组件。
type InstallComponentRequest struct {
	// ComponentId 由路径参数填入。
	ComponentId string `json:"component_id" description:"组件 Id"`
	Namespace   string `json:"namespace" validate:"required" description:"平台空间 code（内置应用/单元落这里）"`
	// EnvironmentId 目标环境：决定用哪套集群与设施。
	EnvironmentId string `json:"environment_id" validate:"required" description:"目标环境 Id"`
	// FacilityRef 可选：钉死某个 k8s 设施（多集群时用）。
	FacilityRef string `json:"facility_ref,omitempty" description:"钉死 k8s 设施 Id"`
	// Params 组件参数（缺省项由组件默认值补全）。
	Params map[string]string `json:"params" description:"组件安装参数"`
	// Operator 操作人（由 api 层从 token 填入，领域/impl 层不依赖 mcenter）。
	Operator string `json:"-" description:"操作人"`
}

func (r *InstallComponentRequest) Validate() error {
	if err := validator.Validate(r); err != nil {
		return err
	}
	if strings.TrimSpace(r.ComponentId) == "" {
		return exception.NewBadRequest("component_id is required")
	}
	return nil
}

// QueryInstallsRequest 查询安装记录。
type QueryInstallsRequest struct {
	Namespace string `json:"namespace" form:"namespace" description:"平台空间 code"`
}

func (r *QueryInstallsRequest) Validate() error { return nil }

func (r *RollbackRequest) Validate() error {
	if strings.TrimSpace(r.InstallId) == "" {
		return exception.NewBadRequest("install_id is required")
	}
	return nil
}

// InstallStepView 单个步骤的安装结果（对外视图）。
type InstallStepView struct {
	UnitName     string `json:"unit_name"`
	UnitId       string `json:"unit_id"`
	DeployId     string `json:"deploy_id,omitempty"`
	DeployStatus string `json:"deploy_status,omitempty"`
	// Ready 集群里工作负载是否真的就绪（这才是健康门禁的结论）。
	Ready   bool   `json:"ready"`
	Message string `json:"message,omitempty"`
	// DeployMs 下发耗时；ReadyMs 健康门禁耗时（毫秒）。
	DeployMs int64 `json:"deploy_ms,omitempty"`
	ReadyMs  int64 `json:"ready_ms,omitempty"`
}

// InitOutcomeView 单个初始化步骤的结果（对外视图）。
type InitOutcomeView struct {
	Name      string   `json:"name"`
	Ran       bool     `json:"ran"`
	Skipped   bool     `json:"skipped"`
	Reason    string   `json:"reason,omitempty"`
	Persisted []string `json:"persisted,omitempty"`
	Message   string   `json:"message,omitempty"`
}

// InstallResultView 安装结果（对外视图；避免领域包反向依赖 impl）。
type InstallResultView struct {
	InstallId   string            `json:"install_id,omitempty"`
	ComponentId string            `json:"component_id"`
	AppId       string            `json:"app_id,omitempty"`
	Steps       []InstallStepView `json:"steps"`
	// 设施登记结果：登记失败不影响安装结论，但必须如实带回原因。
	FacilityId      string `json:"facility_id,omitempty"`
	Registered      bool   `json:"registered"`
	RegisterMessage string `json:"register_message,omitempty"`
	// InitSteps 部署后初始化的结果（Vault 的 init/unseal 这类）。
	InitSteps []InitOutcomeView `json:"init_steps,omitempty"`
	// PhaseMs / TotalMs 各阶段与总耗时（毫秒）。
	//
	// 必须透出到接口：安装慢的时候，第一件事是能看出慢在哪 ——
	// 真实踩到：一次安装 9 分钟，只有一句"成功"，完全无法判断是校验、下发还是门禁。
	PhaseMs map[string]int64 `json:"phase_ms,omitempty"`
	TotalMs int64            `json:"total_ms,omitempty"`
}
