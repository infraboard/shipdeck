package job

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/infraboard/shipdeck/server/flow/task"
	"github.com/infraboard/shipdeck/server/mcenter/namespace"
)

// BuildTaskOptions 从 Job 物化为可调度 Task 的覆盖项。
type BuildTaskOptions struct {
	// NodeName DAG 节点名；流水线步骤必填语义上应非空。
	NodeName string
	// Namespace 覆盖 Job.Namespace。
	Namespace string
	// Description 任务描述。
	Description string
	// InputParams 覆盖 Job 默认入参（同名覆盖）。
	InputParams map[string]string
	// RunnerValues 覆盖 RunnerSpec 声明的默认值。
	RunnerValues map[string]string
	// AgentLabel 合并进 agent_lable（须含 env_name 方可调度）。
	AgentLabel map[string]string
	// DependsTasks DAG 依赖节点名。
	DependsTasks []string
	// WhenCondition when 表达式。
	WhenCondition string
	// IgnoreError 是否忽略错误。
	IgnoreError *bool
	// OnFailurePolicy 覆盖 Job 默认失败策略。
	OnFailurePolicy task.ON_FAILURE_POLICY
	// TimeoutSecond 超时；<=0 用默认 3600。
	TimeoutSecond int64
	// Label 任务标签。
	Label map[string]string
	// PipelineTaskId 所属流水线运行 ID。
	PipelineTaskId string
	// AllowDraft 调试场景允许草案 Job；流水线物化应保持 false。
	AllowDraft bool
	// ScheduleAgent 硬钉 Agent。
	ScheduleAgent string
	// UsesWorkspace 声明读写 Pipeline SharedDir。
	UsesWorkspace *bool
	// WorkspaceAffinity 步骤亲和策略。
	WorkspaceAffinity string
}

// BuildTaskFromJob 将 Job 物化为 Agent 可执行 Task：
// Name=runner_type，RefJobName=job.name，NodeName=DAG 节点名。
func BuildTaskFromJob(j *Job, opt *BuildTaskOptions) (*task.Task, error) {
	if j == nil {
		return nil, fmt.Errorf("job is nil")
	}
	if opt == nil {
		opt = &BuildTaskOptions{}
	}
	st := NormalizeStatus(j.Status)
	if st == STATUS_DEPRECATED {
		return nil, fmt.Errorf("job %s 已废弃，不可使用", j.Name)
	}
	if st != STATUS_PUBLISHED && !opt.AllowDraft {
		return nil, fmt.Errorf("job %s 尚未发布（当前: %s），流水线仅可引用已发布 Job", j.Name, StatusLabel(st))
	}
	runnerType := strings.TrimSpace(string(j.RunnerType))
	if runnerType == "" {
		return nil, fmt.Errorf("job %s 缺少 runner_type", j.Name)
	}

	ns := strings.TrimSpace(opt.Namespace)
	if ns == "" {
		ns = strings.TrimSpace(j.Namespace)
	}
	if ns == "" {
		ns = namespace.DEFAULT_NS_NAME
	}

	inputParams := map[string]string{}
	for _, p := range j.InputParams {
		if p == nil || strings.TrimSpace(p.Name) == "" {
			continue
		}
		inputParams[p.Name] = p.Value
	}
	for k, v := range opt.InputParams {
		inputParams[k] = v
	}

	runnerObj := map[string]any{}
	for _, p := range j.RunnerSpec {
		if p == nil || strings.TrimSpace(p.Name) == "" {
			continue
		}
		raw := p.Value
		if ov, ok := opt.RunnerValues[p.Name]; ok {
			raw = ov
		}
		runnerObj[p.Name] = coerceRunnerValue(p.ValueType, raw)
	}
	for k, v := range opt.RunnerValues {
		if _, ok := runnerObj[k]; !ok {
			runnerObj[k] = v
		}
	}
	specBytes, err := json.Marshal(runnerObj)
	if err != nil {
		return nil, err
	}

	agentLabel := map[string]string{}
	for k, v := range opt.AgentLabel {
		agentLabel[k] = v
	}
	if strings.TrimSpace(agentLabel["env_name"]) == "" {
		return nil, fmt.Errorf("agent_lable.env_name is required")
	}

	timeout := opt.TimeoutSecond
	if timeout <= 0 {
		timeout = 3600
	}
	desc := strings.TrimSpace(opt.Description)
	if desc == "" {
		desc = j.Description
	}
	nodeName := strings.TrimSpace(opt.NodeName)
	if nodeName == "" {
		nodeName = strings.TrimSpace(j.Name)
	}

	label := map[string]string{}
	for k, v := range opt.Label {
		label[k] = v
	}
	if ver := strings.TrimSpace(j.Version); ver != "" {
		label["job_version"] = ver
	}

	tmpl := map[string]string{}
	for k, v := range inputParams {
		tmpl[k] = v
	}

	spec := task.NewTaskSpec()
	spec.Name = runnerType
	spec.NodeName = nodeName
	spec.RefJobName = j.Name
	spec.Namespace = ns
	spec.Description = desc
	spec.TimeoutSecond = timeout
	spec.IgnoreError = opt.IgnoreError
	switch {
	case strings.TrimSpace(string(opt.OnFailurePolicy)) != "":
		spec.OnFailurePolicy = task.NormalizeOnFailurePolicy(opt.OnFailurePolicy)
	case opt.IgnoreError != nil && *opt.IgnoreError:
		spec.OnFailurePolicy = task.ON_FAILURE_CONTINUE
	case strings.TrimSpace(j.OnFailurePolicy) != "":
		spec.OnFailurePolicy = task.NormalizeOnFailurePolicy(task.ON_FAILURE_POLICY(j.OnFailurePolicy))
	}
	spec.AgentLable = agentLabel
	spec.DependsTasks = append([]string{}, opt.DependsTasks...)
	spec.WhenCondition = opt.WhenCondition
	spec.InputParams = inputParams
	spec.InputParamsTemplate = tmpl
	spec.RunnerSpec = map[string]string{
		runnerType + "_spec": string(specBytes),
	}
	spec.Label = label
	spec.PipelineTaskId = opt.PipelineTaskId
	spec.ScheduleAgent = strings.TrimSpace(opt.ScheduleAgent)
	spec.WorkspaceAffinity = strings.TrimSpace(opt.WorkspaceAffinity)
	extUses := ""
	if j.Extension != nil {
		extUses = j.Extension["uses_workspace"]
	}
	switch {
	case opt.UsesWorkspace != nil:
		spec.UsesWorkspace = *opt.UsesWorkspace
	case strings.EqualFold(strings.TrimSpace(extUses), "true"):
		spec.UsesWorkspace = true
	}
	out := task.NewTask(spec)
	if j.MaxRetry > 0 {
		out.SetMaxRetry(j.MaxRetry)
	}
	if j.DefaultPollIntervalSec > 0 {
		out.InitEmbeddedFields()
		out.StatusExtras[task.StatusExtraWakeAfterSec] = fmt.Sprintf("%d", j.DefaultPollIntervalSec)
	}
	if j.AuditTimeoutSec > 0 {
		out.InitEmbeddedFields()
		out.StatusExtras[task.StatusExtraAuditTimeout] = fmt.Sprintf("%d", j.AuditTimeoutSec)
	}
	return out, nil
}

func coerceRunnerValue(valueType PARAM_VALUE_TYPE, raw string) any {
	text := strings.TrimSpace(raw)
	switch valueType {
	case PARAM_VALUE_TYPE_BOOLEAN:
		switch strings.ToLower(text) {
		case "true", "1", "yes":
			return true
		case "false", "0", "no":
			return false
		default:
			return text
		}
	default:
		return raw
	}
}
