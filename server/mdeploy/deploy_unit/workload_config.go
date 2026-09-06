package deployunit

import (
	"time"

	"github.com/infraboard/shipdeck/server/pkg/kube"
)

const (
	WORKLOAD_CONFIG_MODE_VISUAL = "visual"
	WORKLOAD_CONFIG_MODE_YAML   = "yaml"
)

// WorkloadManifestDoc 单份 K8s 文档（API 层）。
type WorkloadManifestDoc struct {
	Kind string `json:"kind" description:"类型/形态"`
	YAML string `json:"yaml" description:"yaml"`
}

// WorkloadConfigResponse GET 部署配置聚合。
type WorkloadConfigResponse struct {
	DeployUnitId  string            `json:"deploy_unit_id" description:"部署单元 Id"`
	Platform      PLATFORM          `json:"platform" description:"平台"`
	Kind          UNIT_KIND         `json:"kind" description:"类型/形态"`
	ManifestMode  string            `json:"manifest_mode,omitempty" description:"清单渲染模式"`
	WorkloadSpec  WorkloadSpec      `json:"workload_spec" description:"工作负载规格"`
	Exposure      ExposureSpec      `json:"exposure" description:"暴露配置"`
	Manifests     map[string]string `json:"manifests,omitempty" description:"渲染后的工作负载清单"`
	TargetSummary TargetSummary     `json:"target_summary" description:"目标摘要"`
	UpdatedAt     *time.Time        `json:"updated_at,omitempty" description:"配置更新时间"`
}

type TargetSummary struct {
	K8sNamespace string `json:"k8s_namespace,omitempty" description:"k8s namespace"`
	FacilityRef  string `json:"facility_ref,omitempty" description:"facility ref"`
	FacilityPool string `json:"facility_pool,omitempty" description:"facility pool"`
	HostGroupId  string `json:"host_group_id,omitempty" description:"host group id"`
	Region       string `json:"region,omitempty" description:"region"`
	AccountRef   string `json:"account_ref,omitempty" description:"account ref"`
	StackName    string `json:"stack_name,omitempty" description:"stack name"`
}

// ValidateWorkloadConfigRequest POST validate。
type ValidateWorkloadConfigRequest struct {
	DeployUnitId string                `json:"deploy_unit_id" description:"部署单元 Id"`
	Namespace    string                `json:"namespace" description:"所属空间 code"`
	Mode         string                `json:"mode" description:"mode"`
	Documents    []WorkloadManifestDoc `json:"documents,omitempty" description:"documents"`
	WorkloadSpec *WorkloadSpec         `json:"workload_spec,omitempty" description:"workload spec"`
	Exposure     *ExposureSpec         `json:"exposure,omitempty" description:"exposure"`
}

// ValidateWorkloadConfigResponse validate 结果。
type ValidateWorkloadConfigResponse struct {
	OK               bool                           `json:"ok" description:"是否成功"`
	ValidationToken  string                         `json:"validation_token,omitempty" description:"validation token"`
	ExpiresAt        time.Time                      `json:"expires_at,omitempty" description:"过期时间"`
	ContentHash      string                         `json:"content_hash,omitempty" description:"content hash"`
	ClusterReachable bool                           `json:"cluster_reachable" description:"cluster reachable"`
	DryRunLevel      string                         `json:"dry_run_level" description:"dry run level"`
	Errors           []kube.ManifestValidationError `json:"errors,omitempty" description:"错误列表"`
	Warnings         []string                       `json:"warnings,omitempty" description:"警告列表"`
}

// SaveWorkloadConfigRequest PUT 保存。
type SaveWorkloadConfigRequest struct {
	DeployUnitId    string                `json:"deploy_unit_id" description:"部署单元 Id"`
	Namespace       string                `json:"namespace" description:"所属空间 code"`
	ValidationToken string                `json:"validation_token" validate:"required" description:"validation token"`
	Mode            string                `json:"mode" description:"mode"`
	Documents       []WorkloadManifestDoc `json:"documents,omitempty" description:"documents"`
	WorkloadSpec    *WorkloadSpec         `json:"workload_spec,omitempty" description:"workload spec"`
	Exposure        *ExposureSpec         `json:"exposure,omitempty" description:"exposure"`
	UpdateBy        string                `json:"-"`
}

func NewDescribeWorkloadConfigRequest(id string) *DescribeWorkloadConfigRequest {
	return &DescribeWorkloadConfigRequest{DeployUnitId: id}
}

type DescribeWorkloadConfigRequest struct {
	DeployUnitId string `json:"deploy_unit_id" validate:"required" description:"部署单元 Id"`
	Namespace    string `json:"namespace" form:"namespace" description:"所属空间 code"`
}

func NewValidateWorkloadConfigRequest(id string) *ValidateWorkloadConfigRequest {
	return &ValidateWorkloadConfigRequest{DeployUnitId: id}
}

func NewSaveWorkloadConfigRequest(id string) *SaveWorkloadConfigRequest {
	return &SaveWorkloadConfigRequest{DeployUnitId: id}
}
