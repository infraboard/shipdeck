package template

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/infraboard/shipdeck/server/flow/job"
	"github.com/infraboard/shipdeck/server/flow/secret"
	"github.com/infraboard/shipdeck/server/flow/task"
	"github.com/infraboard/shipdeck/server/mcenter/namespace"

	"github.com/google/uuid"
	"github.com/infraboard/mcube/v2/exception"
)

// 平台 CI Runner 池默认（§5.5.2b）。
const (
	DefaultPlatformRunnerNS  = namespace.SYSTEM_NS_CODE
	DefaultPlatformRunnerEnv = "ci"
)

// ForkMeta Fork 快照元数据（客户端不可伪造；Update 时服务端保留原值）。
type ForkMeta struct {
	SourceTemplateID      string        `json:"source_template_id" yaml:"source_template_id" description:"源平台模板 Id"`
	SourceTemplateVersion string        `json:"source_template_version,omitempty" yaml:"source_template_version,omitempty" description:"源模板版本钉"`
	ForkedAt              *time.Time    `json:"forked_at,omitempty" yaml:"forked_at,omitempty" description:"Fork 时间"`
	ForkedBy              string        `json:"forked_by,omitempty" yaml:"forked_by,omitempty" description:"Fork 操作者"`
	PlatformRunnerNS      string        `json:"platform_runner_ns" yaml:"platform_runner_ns" description:"平台 Runner 空间"`
	PlatformRunnerEnv     string        `json:"platform_runner_env" yaml:"platform_runner_env" description:"平台 Runner env（冻结步对齐）"`
	FrozenSteps           []*FrozenStep `json:"frozen_steps,omitempty" yaml:"frozen_steps,omitempty" description:"冻结步快照"`
}

// FrozenStep 单步冻结快照（§5.5.1）。
type FrozenStep struct {
	StepKey          string `json:"step_key" yaml:"step_key" description:"稳定节点名"`
	JobID            string `json:"job_id" yaml:"job_id" description:"Job 标识（ref_job_name）"`
	JobVersion       string `json:"job_version,omitempty" yaml:"job_version,omitempty" description:"钉版本"`
	StepFingerprint  string `json:"step_fingerprint" yaml:"step_fingerprint" description:"canonical SHA-256 hex"`
	PlatformRunnerOK bool   `json:"platform_runner_ok" yaml:"platform_runner_ok" description:"快照写入时为 true"`
}

// stepFingerprintPayload 纳入指纹的 canonical 字段（键由 encoding/json 排序）。
type stepFingerprintPayload struct {
	JobID             string            `json:"job_id"`
	JobVersion        string            `json:"job_version"`
	AgentLable        map[string]string `json:"agent_lable"`
	ScheduleAgent     string            `json:"schedule_agent"`
	RunnerSpec        map[string]string `json:"runner_spec"`
	SecretBindings    []string          `json:"secret_bindings"`
	UsesWorkspace     bool              `json:"uses_workspace"`
	WorkspaceAffinity string            `json:"workspace_affinity"`
	FrozenParams      map[string]string `json:"frozen_params"`
}

// TaskJobVersion 读取步骤钉版本（Label / Extras 过渡字段）。
func TaskJobVersion(t *task.Task) string {
	if t == nil {
		return ""
	}
	if v := strings.TrimSpace(t.Label["job_version"]); v != "" {
		return v
	}
	if v := strings.TrimSpace(t.Label["version"]); v != "" {
		return v
	}
	if v := strings.TrimSpace(t.Extras["job_version"]); v != "" {
		return v
	}
	return strings.TrimSpace(t.Extras["version"])
}

// RunParamNameSet 模板级可覆盖运行参数名。
func RunParamNameSet(decls []*job.RunParam) map[string]struct{} {
	out := make(map[string]struct{}, len(decls))
	for _, p := range decls {
		if p == nil {
			continue
		}
		name := strings.TrimSpace(p.Name)
		if name == "" {
			continue
		}
		out[name] = struct{}{}
	}
	return out
}

// CollectStepSecretBindings 步骤入参中的 Secret 名（有序去重）。
func CollectStepSecretBindings(t *task.Task) []string {
	if t == nil {
		return []string{}
	}
	seen := map[string]struct{}{}
	var names []string
	add := func(m map[string]string) {
		for _, v := range m {
			for _, n := range secret.ExtractSecretNames(v) {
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
		}
	}
	add(t.InputParamsTemplate)
	add(t.InputParams)
	sort.Strings(names)
	return names
}

// CollectFrozenParams 非 run_params 的步骤默认入参（模板优先）。
func CollectFrozenParams(t *task.Task, runParams map[string]struct{}) map[string]string {
	out := map[string]string{}
	if t == nil {
		return out
	}
	merge := func(m map[string]string) {
		for k, v := range m {
			key := strings.TrimSpace(k)
			if key == "" {
				continue
			}
			if _, skip := runParams[key]; skip {
				continue
			}
			out[key] = v
		}
	}
	// InputParams 先写，Template 覆盖（与运行解析习惯一致）
	merge(t.InputParams)
	merge(t.InputParamsTemplate)
	return out
}

// ComputeStepFingerprint 对纳入指纹字段做 canonical JSON 后 SHA-256 hex。
func ComputeStepFingerprint(t *task.Task, runParams map[string]struct{}) string {
	if t == nil {
		return ""
	}
	if runParams == nil {
		runParams = map[string]struct{}{}
	}
	agent := map[string]string{}
	for k, v := range t.AgentLable {
		agent[k] = v
	}
	runner := map[string]string{}
	for k, v := range t.RunnerSpec {
		runner[k] = v
	}
	payload := stepFingerprintPayload{
		JobID:             strings.TrimSpace(t.RefJobName),
		JobVersion:        TaskJobVersion(t),
		AgentLable:        agent,
		ScheduleAgent:     strings.TrimSpace(t.ScheduleAgent),
		RunnerSpec:        runner,
		SecretBindings:    CollectStepSecretBindings(t),
		UsesWorkspace:     t.UsesWorkspace,
		WorkspaceAffinity: strings.TrimSpace(t.WorkspaceAffinity),
		FrozenParams:      CollectFrozenParams(t, runParams),
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		return ""
	}
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}

// TemplateSourceVersion 源模板版本钉（过渡：labels/extras）。
func TemplateSourceVersion(tpl *Template) string {
	if tpl == nil {
		return ""
	}
	if v := strings.TrimSpace(tpl.Labels["version"]); v != "" {
		return v
	}
	if v := strings.TrimSpace(tpl.Labels["template_version"]); v != "" {
		return v
	}
	if v := strings.TrimSpace(tpl.Extras["version"]); v != "" {
		return v
	}
	return strings.TrimSpace(tpl.Extras["template_version"])
}

// ForcePlatformRunnerEnv 冻结步 env 钉死为平台池。
func ForcePlatformRunnerEnv(t *task.Task, env string) {
	if t == nil {
		return
	}
	env = strings.TrimSpace(env)
	if env == "" {
		env = DefaultPlatformRunnerEnv
	}
	if t.AgentLable == nil {
		t.AgentLable = map[string]string{}
	}
	t.AgentLable["env_name"] = env
}

// BuildForkMetaFromTasks 为当前 tasks 生成 fork_meta（Fork 时调用）。
func BuildForkMetaFromTasks(source *Template, forkedBy string, tasks []*task.Task, runParams map[string]struct{}) *ForkMeta {
	now := time.Now().UTC()
	cfg := GetPlatformScopeConfig()
	meta := &ForkMeta{
		SourceTemplateID:      "",
		SourceTemplateVersion: "",
		ForkedAt:              &now,
		ForkedBy:              strings.TrimSpace(forkedBy),
		PlatformRunnerNS:      cfg.PlatformRunnerNS,
		PlatformRunnerEnv:     cfg.PlatformRunnerEnv,
		FrozenSteps:           []*FrozenStep{},
	}
	if source != nil {
		meta.SourceTemplateID = strings.TrimSpace(source.ID)
		meta.SourceTemplateVersion = TemplateSourceVersion(source)
	}
	for _, t := range tasks {
		if t == nil {
			continue
		}
		key := t.DAGNodeName()
		if key == "" {
			continue
		}
		meta.FrozenSteps = append(meta.FrozenSteps, &FrozenStep{
			StepKey:          key,
			JobID:            strings.TrimSpace(t.RefJobName),
			JobVersion:       TaskJobVersion(t),
			StepFingerprint:  ComputeStepFingerprint(t, runParams),
			PlatformRunnerOK: true,
		})
	}
	return meta
}

// CloneTasksForFork 深拷贝步骤、新 Id、钉平台 env；保留 node_name / 依赖。
func CloneTasksForFork(src []*task.Task, targetNS, platformEnv string) ([]*task.Task, error) {
	if len(src) == 0 {
		return nil, exception.NewBadRequest("source template tasks is empty")
	}
	targetNS = strings.TrimSpace(targetNS)
	platformEnv = strings.TrimSpace(platformEnv)
	if platformEnv == "" {
		platformEnv = DefaultPlatformRunnerEnv
	}
	raw, err := json.Marshal(src)
	if err != nil {
		return nil, err
	}
	var out []*task.Task
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	now := time.Now()
	for _, t := range out {
		if t == nil {
			continue
		}
		t.InitEmbeddedFields()
		t.Id = uuid.NewString()
		t.CreateAt = now
		t.PipelineTaskId = ""
		t.ClearInputParamsSealed()
		if targetNS != "" {
			t.Namespace = targetNS
		}
		ForcePlatformRunnerEnv(t, platformEnv)
		// Fork 副本清空指定机，避免绑到源空间 Agent
		t.ScheduleAgent = ""
	}
	return out, nil
}

// ValidateFrozenStepsUnchanged 有 fork_meta 时：仍存在的冻结步指纹须与快照一致（§5.5.1）。
func ValidateFrozenStepsUnchanged(meta *ForkMeta, tasks []*task.Task, runParams map[string]struct{}) error {
	if meta == nil || len(meta.FrozenSteps) == 0 {
		return nil
	}
	byKey := map[string]*task.Task{}
	for _, t := range tasks {
		if t == nil {
			continue
		}
		key := t.DAGNodeName()
		if key == "" {
			continue
		}
		byKey[key] = t
	}
	for _, fs := range meta.FrozenSteps {
		if fs == nil {
			continue
		}
		key := strings.TrimSpace(fs.StepKey)
		if key == "" {
			continue
		}
		cur, ok := byKey[key]
		if !ok {
			// 删除冻结步允许
			continue
		}
		got := ComputeStepFingerprint(cur, runParams)
		want := strings.TrimSpace(fs.StepFingerprint)
		if got != want {
			return exception.NewBadRequest(
				"frozen step %q body changed (fingerprint mismatch); delete the step or revert fingerprint fields",
				key,
			)
		}
	}
	return nil
}

// PreserveForkMetaFromStored Update 时强制保留服务端 fork_meta（防客户端伪造/清空）。
func PreserveForkMetaFromStored(spec *TemplateSpec, stored *TemplateSpec) {
	if spec == nil || stored == nil {
		return
	}
	spec.ForkMeta = stored.ForkMeta
}

// ForkMetaFrozenKeySet 返回冻结 step_key 集合。
func ForkMetaFrozenKeySet(meta *ForkMeta) map[string]struct{} {
	out := map[string]struct{}{}
	if meta == nil {
		return out
	}
	for _, fs := range meta.FrozenSteps {
		if fs == nil {
			continue
		}
		k := strings.TrimSpace(fs.StepKey)
		if k == "" {
			continue
		}
		out[k] = struct{}{}
	}
	return out
}

// EnsureForkMetaDefaults 补齐空字段。
func EnsureForkMetaDefaults(meta *ForkMeta) {
	if meta == nil {
		return
	}
	if strings.TrimSpace(meta.PlatformRunnerNS) == "" {
		meta.PlatformRunnerNS = DefaultPlatformRunnerNS
	}
	if strings.TrimSpace(meta.PlatformRunnerEnv) == "" {
		meta.PlatformRunnerEnv = DefaultPlatformRunnerEnv
	}
	if meta.FrozenSteps == nil {
		meta.FrozenSteps = []*FrozenStep{}
	}
}

// FormatForkName 默认副本名。
func FormatForkName(sourceName, override string) string {
	if n := strings.TrimSpace(override); n != "" {
		return n
	}
	base := strings.TrimSpace(sourceName)
	if base == "" {
		base = "template"
	}
	return fmt.Sprintf("%s (fork)", base)
}

// CloneTemplateSpec 深拷贝模板定义（不含运行态）。
func CloneTemplateSpec(src *TemplateSpec) (*TemplateSpec, error) {
	if src == nil {
		return &TemplateSpec{}, nil
	}
	raw, err := json.Marshal(src)
	if err != nil {
		return nil, err
	}
	out := &TemplateSpec{}
	if err := json.Unmarshal(raw, out); err != nil {
		return nil, err
	}
	out.InitDefaults()
	return out, nil
}
