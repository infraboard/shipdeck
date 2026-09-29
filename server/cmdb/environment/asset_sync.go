package environment

import (
	"context"
	"strings"

	"github.com/infraboard/shipdeck/server/flow/task"
	"github.com/infraboard/shipdeck/server/mcenter/namespace"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/http/request"
	"github.com/infraboard/mcube/v2/types"
)

// 资产同步 Task 标签约定（系统内部对接 Job 后用于列表/进度查询）
const (
	AssetSyncLabelSource        = "source"
	AssetSyncLabelSourceValue   = "asset_sync"
	AssetSyncLabelEnvironmentID = "environment_id"
	AssetSyncLabelEnvironment   = "environment"
	AssetSyncLabelEnvironmentNS = "environment_namespace"
	AssetSyncLabelChannel       = "channel"
	AssetSyncLabelChannelKind   = "channel_kind"
	AssetSyncLabelJob           = "job"
	AssetSyncLabelPlugin        = "plugin"
	AssetSyncLabelVendor        = "vendor"
	AssetSyncLabelCategory      = "category"
	AssetSyncLabelDryRun        = "dry_run"
	AssetSyncLabelRegion        = "region"
	AssetSyncLabelResourceID    = "resource_id"
	AssetSyncLabelExternalID    = "external_id"
	AssetSyncLabelSyncMode      = "sync_mode"
	AssetSyncLabelSyncModeFull  = "full"
	AssetSyncLabelSyncModeIDs   = "instance_ids"

	// Job 侧标签：系统空间 resource_sync Job
	JobLabelPurpose         = "purpose"
	JobLabelPurposeSync     = "resource_sync"
	JobLabelVendor          = "vendor"
	JobLabelCategory        = "category"
	JobLabelPlugin          = "plugin"
)

// AssetSyncChannelKind 同步通道类型
type AssetSyncChannelKind string

const (
	AssetSyncChannelSecret   AssetSyncChannelKind = "secret"
	AssetSyncChannelFacility AssetSyncChannelKind = "facility"
)

// ListAssetSyncJobsRequest 列出与通道匹配的系统空间同步 Job
type ListAssetSyncJobsRequest struct {
	EnvironmentId string               `json:"environment_id" description:"环境 Id"`
	Namespace     string               `json:"-" form:"-"`
	ChannelKind   AssetSyncChannelKind `json:"channel_kind" form:"channel_kind"`
	ChannelId     string               `json:"channel_id" form:"channel_id" description:"channel Id"`
}

func (r *ListAssetSyncJobsRequest) Normalize() {
	if r == nil {
		return
	}
	r.EnvironmentId = strings.TrimSpace(r.EnvironmentId)
	r.Namespace = strings.TrimSpace(r.Namespace)
	r.ChannelKind = AssetSyncChannelKind(strings.ToLower(strings.TrimSpace(string(r.ChannelKind))))
	r.ChannelId = strings.TrimSpace(r.ChannelId)
}

func (r *ListAssetSyncJobsRequest) Validate() error {
	if r == nil {
		return exception.NewBadRequest("request is required")
	}
	r.Normalize()
	if r.EnvironmentId == "" {
		return exception.NewBadRequest("environment_id is required")
	}
	return nil
}

// AssetSyncJobView 同步 Job 摘要（来自系统空间）
type AssetSyncJobView struct {
	Id          string            `json:"id" description:"资源 Id"`
	Name        string            `json:"name" description:"名称"`
	DisplayName string            `json:"display_name" description:"展示名称"`
	Status      string            `json:"status" description:"状态"`
	Namespace   string            `json:"namespace" description:"所属空间 code"`
	Vendor      string            `json:"vendor" description:"vendor"`
	Category    string            `json:"category" description:"分类"`
	Plugin      string            `json:"plugin" description:"plugin"`
	YieldLabel  string            `json:"yield_label" description:"yield label"`
	Labels      map[string]string `json:"labels" description:"标签"`
}

type AssetSyncJobSet struct {
	Total int64               `json:"total" description:"总数"`
	Items []*AssetSyncJobView `json:"items" description:"列表项"`
}

// RunAssetSyncRequest 触发环境资产同步（CMDB 内部对接系统空间 Job → RunTask）
type RunAssetSyncRequest struct {
	EnvironmentId string               `json:"environment_id" description:"环境 Id"`
	Namespace     string               `json:"-" form:"-"`
	Operator      string               `json:"-" form:"-"`
	ChannelKind   AssetSyncChannelKind `json:"channel_kind" description:"channel kind"`
	ChannelId     string               `json:"channel_id" description:"channel Id"`
	// JobNames 指定要跑的系统空间 Job 名称；空则跑全部匹配项
	JobNames []string `json:"job_names" description:"JobNames 指定要跑的系统空间 Job 名称；空则跑全部匹配项"`
	// Region 本次同步的云地域，须属于环境 ResourceRegions（或存量 Region）
	Region string `json:"region" description:"Region 本次同步的云地域，须属于环境 ResourceRegions（或存量 Region）"`
	// InstanceIDs 非空时精准同步（写入 Job 入参 instance_ids）；云侧不存在则插件标 phase=deleted
	InstanceIDs []string `json:"instance_ids" description:"InstanceIDs 非空时精准同步（写入 Job 入参 instance_ids）；云侧不存在则插件标 phase=deleted"`
	// ResourceId 单资源同步时写入任务标签，便于回溯
	ResourceId string `json:"resource_id" description:"ResourceId 单资源同步时写入任务标签，便于回溯"`
	// AgentEnvName Agent 标签环境（agent_lable.env_name）
	AgentEnvName string `json:"agent_env_name" description:"AgentEnvName Agent 标签环境（agent_lable.env_name）"`
	DryRun       bool   `json:"dry_run" description:"dry run"`
	// ExtraInputParams 覆盖/注入 Job 入参（仅当 Job 声明了同名参数时写入，如 facility_ref）
	ExtraInputParams map[string]string `json:"extra_input_params,omitempty" description:"ExtraInputParams 覆盖/注入 Job 入参"`
}

func (r *RunAssetSyncRequest) Normalize() {
	if r == nil {
		return
	}
	r.EnvironmentId = strings.TrimSpace(r.EnvironmentId)
	r.Namespace = strings.TrimSpace(r.Namespace)
	r.Operator = strings.TrimSpace(r.Operator)
	r.ChannelKind = AssetSyncChannelKind(strings.ToLower(strings.TrimSpace(string(r.ChannelKind))))
	r.ChannelId = strings.TrimSpace(r.ChannelId)
	r.Region = strings.TrimSpace(r.Region)
	r.ResourceId = strings.TrimSpace(r.ResourceId)
	r.AgentEnvName = strings.TrimSpace(r.AgentEnvName)
	ids := make([]string, 0, len(r.InstanceIDs))
	seenID := map[string]struct{}{}
	for _, id := range r.InstanceIDs {
		id = strings.TrimSpace(id)
		if id == "" {
			continue
		}
		if _, ok := seenID[id]; ok {
			continue
		}
		seenID[id] = struct{}{}
		ids = append(ids, id)
	}
	r.InstanceIDs = ids
	names := make([]string, 0, len(r.JobNames))
	seen := map[string]struct{}{}
	for _, n := range r.JobNames {
		n = strings.TrimSpace(n)
		if n == "" {
			continue
		}
		if _, ok := seen[n]; ok {
			continue
		}
		seen[n] = struct{}{}
		names = append(names, n)
	}
	r.JobNames = names
}

func (r *RunAssetSyncRequest) Validate() error {
	if r == nil {
		return exception.NewBadRequest("request is required")
	}
	r.Normalize()
	if r.EnvironmentId == "" {
		return exception.NewBadRequest("environment_id is required")
	}
	if r.ChannelKind != AssetSyncChannelSecret && r.ChannelKind != AssetSyncChannelFacility {
		return exception.NewBadRequest("channel_kind 须为 secret 或 facility")
	}
	if r.ChannelId == "" {
		return exception.NewBadRequest("channel_id is required")
	}
	if r.AgentEnvName == "" {
		return exception.NewBadRequest("agent_env_name is required")
	}
	if r.Region == "" {
		return exception.NewBadRequest("region is required：请从环境资源地域列表中选择")
	}
	return nil
}

// RunAssetSyncResult 触发结果
type RunAssetSyncResult struct {
	Tasks   []*task.Task `json:"tasks" description:"任务定义"`
	Message string       `json:"message" description:"说明信息"`
}

// QueryAssetSyncTasksRequest 按标签查询本环境资产同步任务
type QueryAssetSyncTasksRequest struct {
	*request.PageRequest
	EnvironmentId string `json:"environment_id" form:"environment_id" description:"环境 Id"`
	Namespace     string `json:"-" form:"-"`
	Channel       string `json:"channel" form:"channel"`
	Status        string `json:"status" form:"status" description:"状态"`
	RefJobName    string `json:"ref_job_name" form:"ref_job_name"`
}

func NewQueryAssetSyncTasksRequest() *QueryAssetSyncTasksRequest {
	return &QueryAssetSyncTasksRequest{PageRequest: request.NewDefaultPageRequest()}
}

func (r *QueryAssetSyncTasksRequest) Normalize() {
	if r == nil {
		return
	}
	if r.PageRequest == nil {
		r.PageRequest = request.NewDefaultPageRequest()
	}
	r.EnvironmentId = strings.TrimSpace(r.EnvironmentId)
	r.Namespace = strings.TrimSpace(r.Namespace)
	r.Channel = strings.TrimSpace(r.Channel)
	r.Status = strings.TrimSpace(r.Status)
	r.RefJobName = strings.TrimSpace(r.RefJobName)
}

func (r *QueryAssetSyncTasksRequest) Validate() error {
	if r == nil {
		return exception.NewBadRequest("request is required")
	}
	r.Normalize()
	if r.EnvironmentId == "" {
		return exception.NewBadRequest("environment_id is required")
	}
	return nil
}

type AssetSyncTaskSet struct {
	Total int64        `json:"total" description:"总数"`
	Items []*task.Task `json:"items" description:"列表项"`
}

// DescribeAssetSyncTaskRequest 查询单次同步任务进度（须属于本环境）
type DescribeAssetSyncTaskRequest struct {
	EnvironmentId string `json:"environment_id" description:"环境 Id"`
	Namespace     string `json:"-" form:"-"`
	TaskId        string `json:"task_id" description:"task Id"`
}

func (r *DescribeAssetSyncTaskRequest) Normalize() {
	if r == nil {
		return
	}
	r.EnvironmentId = strings.TrimSpace(r.EnvironmentId)
	r.Namespace = strings.TrimSpace(r.Namespace)
	r.TaskId = strings.TrimSpace(r.TaskId)
}

func (r *DescribeAssetSyncTaskRequest) Validate() error {
	if r == nil {
		return exception.NewBadRequest("request is required")
	}
	r.Normalize()
	if r.EnvironmentId == "" {
		return exception.NewBadRequest("environment_id is required")
	}
	if r.TaskId == "" {
		return exception.NewBadRequest("task_id is required")
	}
	return nil
}

// AssetSyncService 由 Environment Service 扩展实现
type AssetSyncService interface {
	ListAssetSyncJobs(context.Context, *ListAssetSyncJobsRequest) (*AssetSyncJobSet, error)
	RunAssetSync(context.Context, *RunAssetSyncRequest) (*RunAssetSyncResult, error)
	QueryAssetSyncTasks(context.Context, *QueryAssetSyncTasksRequest) (*types.Set[*task.Task], error)
	DescribeAssetSyncTask(context.Context, *DescribeAssetSyncTaskRequest) (*task.Task, error)
}

// SystemJobNamespace 资源同步 Job 固定归属系统空间
func SystemJobNamespace() string {
	return namespace.SYSTEM_NS_CODE
}
