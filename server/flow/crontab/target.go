package crontab

import (
	"encoding/json"
	"fmt"
	"strings"
)

// JobTarget target_type=job 时的目标配置。
type JobTarget struct {
	// JobId 优先；为空时用 JobName + Namespace 定位。
	JobId string `json:"job_id,omitempty" description:"JobId 优先；为空时用 JobName + Namespace 定位"`
	// JobName 按名称定位 Job（需配合 namespace）。
	JobName string `json:"job_name,omitempty" description:"JobName 按名称定位 Job（需配合 namespace）"`
	// Namespace Job 所属空间；空则回落到调度的 Namespace。
	Namespace string `json:"namespace,omitempty" description:"Namespace Job 所属空间；空则回落到调度的 Namespace"`
	// EnvName 写入 task.agent_lable.env_name（必填）。
	EnvName string `json:"env_name,omitempty" description:"EnvName 写入 task.agent_lable.env_name（必填）"`
	// AgentLabel 额外 Agent 标签（env_name 可被 EnvName 覆盖）。
	AgentLabel map[string]string `json:"agent_label,omitempty" description:"AgentLabel 额外 Agent 标签（env_name 可被 EnvName 覆盖）"`
	// InputParams 覆盖 Job 默认入参。
	InputParams map[string]string `json:"input_params,omitempty" description:"InputParams 覆盖 Job 默认入参"`
	// RunnerValues 覆盖 RunnerSpec 字段值（按参数名）。
	RunnerValues map[string]string `json:"runner_values,omitempty" description:"RunnerValues 覆盖 RunnerSpec 字段值（按参数名）"`
	// Description 任务描述；空则自动生成。
	Description string `json:"description,omitempty" description:"Description 任务描述；空则自动生成"`
	// TimeoutSecond 超时秒数；<=0 时用 Job/默认。
	TimeoutSecond int64 `json:"timeout_second,omitempty" description:"TimeoutSecond 超时秒数；<=0 时用 Job/默认"`
}

// PipelineTemplateTarget target_type=pipeline_template。
type PipelineTemplateTarget struct {
	TemplateId string            `json:"template_id" description:"模板 Id"`
	Params     map[string]string `json:"params,omitempty" description:"参数声明"`
	// EnvName 覆盖模板步骤 agent_lable.env_name（可选；模板步骤已声明时可空）。
	EnvName string `json:"env_name,omitempty" description:"EnvName 覆盖模板步骤 agent_lable.env_name（可选；模板步骤已声明时可空）"`
	// AgentLabel 额外 Agent 标签。
	AgentLabel map[string]string `json:"agent_label,omitempty" description:"AgentLabel 额外 Agent 标签"`
}

// TriggerPolicyTarget target_type=trigger_policy：复用 Webhook 触发策略（模板 + 参数 overlay）。
type TriggerPolicyTarget struct {
	PolicyId string `json:"policy_id" description:"触发策略 Id"`
	// ServiceId 策略绑定多个服务时必填；仅绑一个时可空（FirePolicy 自动填充）。
	ServiceId string `json:"service_id,omitempty" description:"服务 Id"`
	// EnvName 覆盖 Agent 环境（可选）。
	EnvName string `json:"env_name,omitempty" description:"覆盖 Agent 环境名"`
	// EventParams 合并进策略派发参数。
	EventParams map[string]any `json:"event_params,omitempty" description:"事件/运行参数 overlay"`
}

// ParseTarget 将 Target JSON 按类型反序列化为具体结构。
func ParseTarget(targetType TARGET_TYPE, raw map[string]any) (any, error) {
	if err := targetType.Validate(); err != nil {
		return nil, err
	}
	if raw == nil {
		raw = map[string]any{}
	}
	b, err := json.Marshal(raw)
	if err != nil {
		return nil, fmt.Errorf("marshal target: %w", err)
	}
	switch targetType {
	case TARGET_TYPE_JOB:
		var t JobTarget
		if err := json.Unmarshal(b, &t); err != nil {
			return nil, fmt.Errorf("parse job target: %w", err)
		}
		return &t, nil
	case TARGET_TYPE_PIPELINE_TEMPLATE:
		var t PipelineTemplateTarget
		if err := json.Unmarshal(b, &t); err != nil {
			return nil, fmt.Errorf("parse pipeline_template target: %w", err)
		}
		return &t, nil
	case TARGET_TYPE_TRIGGER_POLICY:
		var t TriggerPolicyTarget
		if err := json.Unmarshal(b, &t); err != nil {
			return nil, fmt.Errorf("parse trigger_policy target: %w", err)
		}
		return &t, nil
	default:
		return nil, fmt.Errorf("unsupported target_type: %s", targetType)
	}
}

// ValidateTarget 校验 target_type + target 配置完整性。
func ValidateTarget(targetType TARGET_TYPE, raw map[string]any) error {
	parsed, err := ParseTarget(targetType, raw)
	if err != nil {
		return err
	}
	switch t := parsed.(type) {
	case *JobTarget:
		if strings.TrimSpace(t.JobId) == "" && strings.TrimSpace(t.JobName) == "" {
			return fmt.Errorf("job target 需要 job_id 或 job_name")
		}
		if strings.TrimSpace(t.EnvName) == "" && (t.AgentLabel == nil || strings.TrimSpace(t.AgentLabel["env_name"]) == "") {
			return fmt.Errorf("job target 需要 env_name（或 agent_label.env_name）")
		}
		return nil
	case *PipelineTemplateTarget:
		if strings.TrimSpace(t.TemplateId) == "" {
			return fmt.Errorf("pipeline_template target 需要 template_id")
		}
		return nil // env_name 可由模板步骤提供，或运行时 EnvName/AgentLabel 覆盖
	case *TriggerPolicyTarget:
		if strings.TrimSpace(t.PolicyId) == "" {
			return fmt.Errorf("trigger_policy target 需要 policy_id")
		}
		return nil
	default:
		return fmt.Errorf("unsupported target")
	}
}
