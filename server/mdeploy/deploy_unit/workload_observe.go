package deployunit

import (
	"time"

	"github.com/infraboard/shipdeck/server/pkg/kube"
)

// WorkloadHealth 目标侧工作负载健康/发布态（跨平台统一）。
type WorkloadHealth string

const (
	WORKLOAD_HEALTH_UNKNOWN     WorkloadHealth = "unknown"
	WORKLOAD_HEALTH_ABSENT      WorkloadHealth = "absent"
	WORKLOAD_HEALTH_PROGRESSING WorkloadHealth = "progressing"
	WORKLOAD_HEALTH_HEALTHY     WorkloadHealth = "healthy"
	WORKLOAD_HEALTH_DEGRADED    WorkloadHealth = "degraded"
	WORKLOAD_HEALTH_FAILED      WorkloadHealth = "failed"
)

// WorkloadIssueCategory 问题分类（前端与告警统一口径）。
type WorkloadIssueCategory string

const (
	ISSUE_CATEGORY_ROLLOUT    WorkloadIssueCategory = "rollout"
	ISSUE_CATEGORY_SCHEDULING WorkloadIssueCategory = "scheduling"
	ISSUE_CATEGORY_CAPACITY   WorkloadIssueCategory = "capacity"
	ISSUE_CATEGORY_RUNTIME    WorkloadIssueCategory = "runtime"
	ISSUE_CATEGORY_CONFIG     WorkloadIssueCategory = "config"
	ISSUE_CATEGORY_NETWORK    WorkloadIssueCategory = "network"
	ISSUE_CATEGORY_UNKNOWN    WorkloadIssueCategory = "unknown"
)

// WorkloadObserveResponse 部署单元工作负载观测（统一抽象层）。
type WorkloadObserveResponse struct {
	DeployUnitId string                     `json:"deploy_unit_id" description:"部署单元 Id"`
	ObservedAt   time.Time                  `json:"observed_at" description:"观测时间"`
	Basic        WorkloadBasicInfo          `json:"basic" description:"基础信息"`
	Runtime      WorkloadRuntimeView        `json:"runtime" description:"运行时信息"`
	Issues       []WorkloadObserveIssue     `json:"issues,omitempty" description:"观测到的问题"`
	Conditions   []WorkloadObserveCondition `json:"conditions,omitempty" description:"观测条件列表"`
	// PlatformPayload 各平台原始观测（K8s Deployment / VM 集群 / Lambda / Stack 等），供排障与后续适配；前端概览不直接展示。
	PlatformPayload *WorkloadPlatformPayload `json:"platform_payload,omitempty" description:"PlatformPayload 各平台原始观测（K8s Deployment / VM 集群 / Lambda / Stack 等），供排障与后续适配；前端概览不直接展示"`
}

// WorkloadBasicInfo 部署单元基本信息（实例 Tab 顶部展示）。
type WorkloadBasicInfo struct {
	Name          string     `json:"name" description:"名称"`
	EnvName       string     `json:"env_name,omitempty" description:"env name"`
	EnvironmentId string     `json:"environment_id,omitempty" description:"环境 Id"`
	Platform      PLATFORM   `json:"platform" description:"平台"`
	Kind          UNIT_KIND  `json:"kind" description:"类型/形态"`
	Phase         UNIT_PHASE `json:"phase" description:"阶段/运行态"`
	PhaseMessage  string     `json:"phase_message,omitempty" description:"phase message"`
	ArtifactRef   string     `json:"artifact_ref,omitempty" description:"artifact ref"`
	ArtifactTag   string     `json:"artifact_tag,omitempty" description:"artifact tag"`
	// RuntimeScope 运行域：K8s namespace / VM 集群 / AWS region+account 等
	RuntimeScope string `json:"runtime_scope,omitempty" description:"RuntimeScope 运行域：K8s namespace / VM 集群 / AWS region+account 等"`
}

// WorkloadRuntimeView 目标侧工作负载运行摘要（与具体资源类型无关）。
type WorkloadRuntimeView struct {
	Present            bool           `json:"present" description:"present"`
	Health             WorkloadHealth `json:"health" description:"health"`
	Summary            string         `json:"summary,omitempty" description:"summary"`
	ReadyCount         int            `json:"ready_count" description:"ready count"`
	DesiredCount       int            `json:"desired_count" description:"desired count"`
	UpdatedCount       int            `json:"updated_count,omitempty" description:"updated count"`
	AvailableCount     int            `json:"available_count,omitempty" description:"available count"`
	UnavailableCount   int            `json:"unavailable_count,omitempty" description:"unavailable count"`
	RolloutComplete    bool           `json:"rollout_complete" description:"rollout complete"`
	RolloutFailed      bool           `json:"rollout_failed" description:"rollout failed"`
	PublishStrategy    string         `json:"publish_strategy,omitempty" description:"publish strategy"`
	RuntimeRef         string         `json:"runtime_ref,omitempty" description:"runtime ref"`
	PackageRef         string         `json:"package_ref,omitempty" description:"package ref"`
	Generation         int64          `json:"generation,omitempty" description:"generation"`
	ObservedGeneration int64          `json:"observed_generation,omitempty" description:"observed generation"`
}

// WorkloadObserveIssue 统一问题条目。
type WorkloadObserveIssue struct {
	Level    string                `json:"level" description:"level"`
	Category WorkloadIssueCategory `json:"category,omitempty" description:"category"`
	Source   string                `json:"source,omitempty" description:"source"`
	Message  string                `json:"message" description:"说明信息"`
}

// WorkloadObserveCondition 统一条件/门禁（由平台映射而来）。
type WorkloadObserveCondition struct {
	Type    string `json:"type" description:"类型"`
	Status  string `json:"status" description:"状态"`
	Reason  string `json:"reason,omitempty" description:"原因"`
	Message string `json:"message,omitempty" description:"说明信息"`
}

// WorkloadPlatformPayload 平台原始观测快照。
type WorkloadPlatformPayload struct {
	K8s *kube.DeploymentObservation `json:"k8s,omitempty" description:"k8s"`
	// VM    *vm.ClusterObservation    `json:"vm,omitempty"`
	// Lambda *aws.LambdaObservation   `json:"lambda,omitempty"`
	// Stack  *aws.StackObservation    `json:"stack,omitempty"`
}

type ObserveWorkloadRequest struct {
	DeployUnitId string `json:"deploy_unit_id" validate:"required" description:"部署单元 Id"`
	Namespace    string `json:"namespace" description:"所属空间 code"`
}
