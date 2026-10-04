package event

import (
	"context"
	"strings"

	"github.com/infraboard/mcube/v2/http/request"
	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/types"
)

const APP_NAME = "pipeline_events"

func GetService() Service {
	return ioc.Controller().Get(APP_NAME).(Service)
}

type Service interface {
	AddEventSync(context.Context, ...*EventSpec) (*types.Set[*Event], error)
	QueryEvent(context.Context, *QueryEventRequest) (*types.Set[*Event], error)
}

func NewQueryEventRequest() *QueryEventRequest {
	return &QueryEventRequest{
		PageRequest: *request.NewDefaultPageRequest(),
		OrderBy:     ORDER_BY_DESC,
	}
}

type QueryEventRequest struct {
	request.PageRequest
	SkipPage     bool              `json:"skip_page" form:"skip_page"`
	Namespace    string            `json:"namespace" form:"namespace" description:"所属空间 code"`
	Label        map[string]string `json:"label" form:"label"`
	OrderBy      ORDER_BY          `json:"order_by" form:"order_by"`
	Type         string            `json:"type" form:"type"`
	ResourceKind string            `json:"resource_kind" form:"resource_kind"`
	// Operator 按操作人过滤（匹配 label.operator / source）
	Operator string `json:"operator" form:"operator" description:"Operator 按操作人过滤（匹配 label.operator / source）"`
	// ActorKind 按主体类型过滤：user | service_account（写入 label.actor_kind）
	ActorKind string `json:"actor_kind" form:"actor_kind" description:"主体类型 user|service_account"`
	// StartTime / EndTime 按事件时间过滤（RFC3339，含端点）
	StartTime string `json:"start_time" form:"start_time" description:"StartTime / EndTime 按事件时间过滤（RFC3339，含端点）"`
	EndTime   string `json:"end_time" form:"end_time"`
	// 便捷过滤。详情页常用的 Id 查独立列，其余仍查 label。
	BlueprintID     string `json:"blueprint_id" form:"blueprint_id" description:"便捷过滤（写入 label 查询）"`
	PipelineTaskID  string `json:"pipeline_task_id" form:"pipeline_task_id" description:"流水线运行 Id"`
	TaskID          string `json:"task_id" form:"task_id" description:"task Id"`
	TemplateID      string `json:"template_id" form:"template_id" description:"模板 Id"`
	JobID           string `json:"job_id" form:"job_id" description:"job Id"`
	TriggerPolicyID string `json:"trigger_policy_id" form:"trigger_policy_id" description:"trigger policy Id"`
	SecretID        string `json:"secret_id" form:"secret_id" description:"secret Id"`
	TokenID         string `json:"token_id" form:"token_id" description:"API Key / token Id"`
	AgentID         string `json:"agent_id" form:"agent_id" description:"agent Id"`
	ApplicationID   string `json:"application_id" form:"application_id" description:"应用 Id"`
	ServiceID       string `json:"service_id" form:"service_id" description:"服务 Id"`
	EnvironmentID   string `json:"environment_id" form:"environment_id" description:"环境 Id"`
	FacilityID      string `json:"facility_id" form:"facility_id" description:"设施 Id"`
	ResourceID      string `json:"resource_id" form:"resource_id" description:"resource Id"`
	NamespaceID     string `json:"namespace_id" form:"namespace_id" description:"namespace Id"`
	CronScheduleID  string `json:"cron_schedule_id" form:"cron_schedule_id" description:"cron schedule Id"`
	DeployUnitID    string `json:"deploy_unit_id" form:"deploy_unit_id" description:"部署单元 Id"`
	// SpaceCode 业务空间编码：开启「空间治理操作记录」聚合查询
	// (system+namespace_id 的空间/成员) OR (该 code 下的凭证/策略等)
	SpaceCode string `json:"space_code" form:"space_code" description:"空间治理审计：业务空间 code"`
}

func (r *QueryEventRequest) SetNamespace(ns string) *QueryEventRequest {
	r.Namespace = ns
	return r
}

func (r *QueryEventRequest) SetLabel(key, value string) *QueryEventRequest {
	if r.Label == nil {
		r.Label = map[string]string{}
	}
	r.Label[key] = value
	return r
}

func (r *QueryEventRequest) ApplyConvenienceFilters() {
	if op := strings.TrimSpace(r.Operator); op != "" {
		r.Operator = op
		r.SetLabel(LabelOperator, op)
	}
	if kind := strings.TrimSpace(r.ActorKind); kind != "" {
		r.SetLabel(LabelActorKind, kind)
	}
	if id := r.BlueprintID; id != "" {
		r.SetLabel(LabelBlueprintID, id)
	}
	if id := r.PipelineTaskID; id != "" {
		r.SetLabel(LabelPipelineTaskID, id)
	}
	if id := r.TaskID; id != "" {
		r.SetLabel(LabelTaskID, id)
	}
	if id := r.TemplateID; id != "" {
		r.SetLabel(LabelTemplateID, id)
	}
	if id := r.JobID; id != "" {
		r.SetLabel(LabelJobID, id)
	}
	if id := r.TriggerPolicyID; id != "" {
		r.SetLabel(LabelTriggerPolicyID, id)
	}
	if id := r.SecretID; id != "" {
		r.SetLabel(LabelSecretID, id)
	}
	if id := strings.TrimSpace(r.TokenID); id != "" {
		r.SetLabel(LabelTokenID, id)
	}
	if id := r.AgentID; id != "" {
		r.SetLabel(LabelAgentID, id)
	}
	if id := r.ApplicationID; id != "" {
		r.SetLabel(LabelApplicationID, id)
	}
	if id := r.ServiceID; id != "" {
		r.SetLabel(LabelServiceID, id)
	}
	if id := r.EnvironmentID; id != "" {
		r.SetLabel(LabelEnvironmentID, id)
	}
	if id := r.FacilityID; id != "" {
		r.SetLabel(LabelFacilityID, id)
	}
	if id := r.ResourceID; id != "" {
		r.SetLabel(LabelResourceID, id)
	}
	if id := r.NamespaceID; id != "" {
		r.SetLabel(LabelNamespaceID, id)
	}
	if id := r.CronScheduleID; id != "" {
		r.SetLabel(LabelCronScheduleID, id)
	}
	if id := r.DeployUnitID; id != "" {
		r.SetLabel(LabelDeployUnitID, id)
	}
}
