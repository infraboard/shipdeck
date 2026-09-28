package template

import (
	"context"
	"fmt"
	"maps"
	"strings"

	"github.com/infraboard/shipdeck/server/flow/job"
	"github.com/infraboard/shipdeck/server/flow/pipeline"
	"github.com/infraboard/shipdeck/server/flow/task"
	"github.com/infraboard/shipdeck/server/mcenter/namespace"

	"github.com/google/uuid"
)

// ExpandOptions 展开覆盖项（事件/策略/调用方）。
type ExpandOptions struct {
	ParamOverlay      map[string]any
	LabelOverlay      map[string]string
	Namespace         string
	// JobNamespace Job 物化查询空间；空则同 Namespace。platform_ref：Job 在 system，任务 Namespace 为业务。
	JobNamespace      string
	Description       string
	SkipParamValidate bool
	// AgentLabel 合并到每个步骤（至少需 env_name，可覆盖模板任务上的标签）。
	AgentLabel map[string]string
	// SkipJobHydrate 单测用：跳过 RefJobName→Job 物化。
	SkipJobHydrate bool
}

// ExpandToRunPipelineRequest 将模板展开为可直接调用的 RunPipelineRequest。
// 默认按 RefJobName 物化 Job（Name=runner_type，NodeName=DAG 节点名）。
func ExpandToRunPipelineRequest(ctx context.Context, tpl *Template, opt *ExpandOptions) (*pipeline.RunPipelineRequest, error) {
	if tpl == nil {
		return nil, fmt.Errorf("template is nil")
	}
	tpl.InitDefaults()
	if !tpl.EnabledValue() {
		return nil, fmt.Errorf("template %s is disabled", tpl.ID)
	}
	if opt == nil {
		opt = &ExpandOptions{}
	}

	resolved := MergePipelineRunParams(tpl.Params, opt.ParamOverlay)
	if !opt.SkipParamValidate {
		if err := ValidateResolvedPipelineRunParams(tpl.Params, resolved); err != nil {
			return nil, err
		}
	}

	ns := strings.TrimSpace(opt.Namespace)
	if ns == "" {
		ns = strings.TrimSpace(tpl.Namespace)
	}
	if ns == "" {
		ns = namespace.DEFAULT_NS_NAME
	}

	tasks, err := cloneTasksForRun(tpl.Tasks)
	if err != nil {
		return nil, err
	}
	if !opt.SkipJobHydrate {
		jobNS := strings.TrimSpace(opt.JobNamespace)
		if jobNS == "" {
			jobNS = ns
		}
		tasks, err = hydrateTasksFromJobs(ctx, tasks, jobNS, ns, opt.AgentLabel)
		if err != nil {
			return nil, err
		}
	} else {
		for _, t := range tasks {
			if t == nil {
				continue
			}
			if strings.TrimSpace(t.NodeName) == "" {
				t.NodeName = t.Name
			}
			mergeAgentLabel(t, opt.AgentLabel)
		}
	}

	labels := map[string]string{}
	maps.Copy(labels, tpl.Labels)
	if cat := strings.TrimSpace(tpl.Catalog); cat != "" && cat != CatalogWildcard {
		labels["template_catalog"] = cat
	}
	for k, v := range opt.LabelOverlay {
		labels[k] = v
	}

	desc := strings.TrimSpace(opt.Description)
	if desc == "" {
		desc = strings.TrimSpace(tpl.Name)
		if desc == "" {
			desc = strings.TrimSpace(tpl.Description)
		}
	}

	strict := tpl.StrictValue()
	req := pipeline.NewRunPipelineRequest()
	req.Namespace = ns
	req.TemplateId = tpl.ID
	req.Description = desc
	req.Strict = &strict
	req.Labels = labels
	req.Params = anyMapToPipelineRunParams(resolved)
	req.Tasks = tasks
	req.TimeoutSecond = tpl.TimeoutSecond
	req.ConcurrencyGroup = strings.TrimSpace(tpl.ConcurrencyGroup)
	req.LockScope = pipeline.ResolveLockScope(tpl.LockScope, tpl.ConcurrencyGroup)
	req.OverlapPolicy = pipeline.NormalizeOverlapPolicy(tpl.OverlapPolicy)
	req.CoalescePolicy = pipeline.NormalizeCoalescePolicy(tpl.CoalescePolicy)
	if len(tpl.CoalesceDims) > 0 {
		req.CoalesceDims = append([]string(nil), tpl.CoalesceDims...)
	}
	req.MaxAdmissionWaiting = tpl.MaxAdmissionWaiting
	req.AdmissionWaitSec = tpl.AdmissionWaitSec
	req.ReplaceAfterGate = tpl.ReplaceAfterGate
	req.WorkspaceAffinity = pipeline.NormalizeWorkspaceAffinity(tpl.WorkspaceAffinity)
	req.WorkspaceGC = pipeline.NormalizeWorkspaceGC(tpl.WorkspaceGC)
	req.WorkspaceBackend = pipeline.NormalizeWorkspaceBackend(tpl.WorkspaceBackend)
	req.WorkspaceObjectURI = strings.TrimSpace(tpl.WorkspaceObjectURI)

	StampPlatformEligibility(tasks, tpl.ForkMeta, RunParamNameSet(tpl.Params))
	// platform_ref：直接跑系统空间平台模板（无 fork_meta）时，整图视为平台资格（P1d）
	if tpl.ForkMeta == nil && strings.TrimSpace(tpl.Namespace) == namespace.SYSTEM_NS_CODE {
		cfg := GetPlatformScopeConfig()
		for _, t := range tasks {
			if t == nil {
				continue
			}
			t.InitEmbeddedFields()
			if t.Extras == nil {
				t.Extras = map[string]string{}
			}
			ForcePlatformRunnerEnv(t, cfg.PlatformRunnerEnv)
			t.Extras[ExtraPlatformEligible] = "true"
			t.Extras[ExtraPlatformRunnerNS] = cfg.PlatformRunnerNS
			t.Extras[ExtraPlatformRunnerEnv] = cfg.PlatformRunnerEnv
			StampSecretEnvDenyKeys(t)
		}
	}
	if err := ApplyS2PlatformDeny(ctx, tasks, ns, nil); err != nil {
		return nil, err
	}
	if err := ApplyS1TokenBrokerGate(ctx, tasks, ns, "", DefaultTokenBroker); err != nil {
		return nil, err
	}

	return req, nil
}

func hydrateTasksFromJobs(ctx context.Context, tasks []*task.Task, jobNS, runtimeNS string, agentOverlay map[string]string) ([]*task.Task, error) {
	out := make([]*task.Task, 0, len(tasks))
	for i, t := range tasks {
		if t == nil {
			return nil, fmt.Errorf("tasks[%d] is nil", i)
		}
		nodeName := strings.TrimSpace(t.NodeName)
		if nodeName == "" {
			nodeName = strings.TrimSpace(t.Name)
		}
		refJob := strings.TrimSpace(t.RefJobName)
		if refJob == "" {
			return nil, fmt.Errorf("task %q ref_job_name required", nodeName)
		}
		j, err := job.GetService().DescribeJob(ctx, job.NewDescribeJobRequest(refJob).SetNamespace(jobNS))
		if err != nil {
			return nil, fmt.Errorf("describe job %q for node %q: %w", refJob, nodeName, err)
		}
		if err := AssertPinnedJobVersion(t, j); err != nil {
			return nil, err
		}

		agentLabel := map[string]string{}
		maps.Copy(agentLabel, t.AgentLable)
		for k, v := range agentOverlay {
			agentLabel[k] = v
		}

		var usesWS *bool
		if t.UsesWorkspace {
			v := true
			usesWS = &v
		} else if strings.EqualFold(strings.TrimSpace(t.WorkspaceAffinity), "none") {
			v := false
			usesWS = &v
		}
		pinned := TaskJobVersion(t)
		built, err := job.BuildTaskFromJob(j, &job.BuildTaskOptions{
			NodeName:          nodeName,
			Namespace:         runtimeNS,
			Description:       t.Description,
			InputParams:       t.InputParams,
			RunnerValues:      t.RunnerSpec, // 模板步骤 runner_spec 覆盖/追加 Job 默认（如 cache_langs）
			AgentLabel:        agentLabel,
			DependsTasks:      t.DependsTasks,
			WhenCondition:     t.WhenCondition,
			IgnoreError:       t.IgnoreError,
			OnFailurePolicy:   t.OnFailurePolicy,
			TimeoutSecond:     t.TimeoutSecond,
			Label:             t.Label,
			PipelineTaskId:    "",
			ScheduleAgent:     t.ScheduleAgent,
			UsesWorkspace:     usesWS,
			WorkspaceAffinity: t.WorkspaceAffinity,
		})
		if err != nil {
			return nil, fmt.Errorf("build task from job %q (node %q): %w", refJob, nodeName, err)
		}
		if pinned == "" {
			SetTaskJobVersion(built, "")
		}
		built.Id = t.Id
		if built.Id == "" {
			built.Id = uuid.NewString()
		}
		out = append(out, built)
	}
	return out, nil
}

func mergeAgentLabel(t *task.Task, overlay map[string]string) {
	if t == nil {
		return
	}
	t.InitEmbeddedFields()
	for k, v := range overlay {
		t.AgentLable[k] = v
	}
}

func cloneTasksForRun(src []*task.Task) ([]*task.Task, error) {
	if len(src) == 0 {
		return nil, fmt.Errorf("template tasks is empty")
	}
	out := make([]*task.Task, 0, len(src))
	for i, t := range src {
		if t == nil {
			return nil, fmt.Errorf("tasks[%d] is nil", i)
		}
		out = append(out, cloneTaskDefinition(t))
	}
	return out, nil
}

func cloneTaskDefinition(t *task.Task) *task.Task {
	t.InitEmbeddedFields()
	input := map[string]string{}
	maps.Copy(input, t.InputParams)
	tmpl := map[string]string{}
	if len(t.InputParamsTemplate) > 0 {
		maps.Copy(tmpl, t.InputParamsTemplate)
	} else {
		maps.Copy(tmpl, input)
	}
	runner := map[string]string{}
	maps.Copy(runner, t.RunnerSpec)
	agent := map[string]string{}
	maps.Copy(agent, t.AgentLable)
	label := map[string]string{}
	maps.Copy(label, t.Label)
	extras := map[string]string{}
	maps.Copy(extras, t.Extras)
	depends := append([]string{}, t.DependsTasks...)

	var ignore *bool
	if t.IgnoreError != nil {
		v := *t.IgnoreError
		ignore = &v
	}

	nodeName := strings.TrimSpace(t.NodeName)
	if nodeName == "" {
		nodeName = strings.TrimSpace(t.Name)
	}

	spec := task.NewTaskSpec()
	spec.Id = uuid.NewString()
	spec.Name = t.Name
	spec.NodeName = nodeName
	spec.Namespace = t.Namespace
	spec.Description = t.Description
	spec.RefJobName = t.RefJobName
	spec.TimeoutSecond = t.TimeoutSecond
	spec.IgnoreError = ignore
	spec.OnFailurePolicy = t.OnFailurePolicy
	spec.AgentLable = agent
	spec.ScheduleAgent = t.ScheduleAgent
	spec.UsesWorkspace = t.UsesWorkspace
	spec.WorkspaceAffinity = t.WorkspaceAffinity
	spec.DependsTasks = depends
	spec.WhenCondition = t.WhenCondition
	spec.InputParams = input
	spec.InputParamsTemplate = tmpl
	spec.RunnerSpec = runner
	spec.Extras = extras
	spec.Label = label
	spec.PipelineTaskId = ""
	return task.NewTask(spec)
}

func anyMapToPipelineRunParams(m map[string]any) pipeline.PipelineRunParams {
	if len(m) == 0 {
		return pipeline.PipelineRunParams{}
	}
	out := make(pipeline.PipelineRunParams, 0, len(m))
	for k, v := range m {
		name := strings.TrimSpace(k)
		if name == "" {
			continue
		}
		out = append(out, &pipeline.PipelineRunParam{
			Name:  name,
			Value: fmt.Sprint(v),
		})
	}
	return out
}
