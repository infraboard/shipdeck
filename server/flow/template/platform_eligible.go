package template

import (
	"strings"

	"github.com/infraboard/shipdeck/server/flow/secret"
	"github.com/infraboard/shipdeck/server/flow/task"
)

// Task extras / labels 运行态打标（Expand 写入；调度侧只读）。
const (
	ExtraPlatformEligible   = "platform_eligible"    // "true"
	ExtraPlatformRunnerNS   = "platform_runner_ns"
	ExtraPlatformRunnerEnv  = "platform_runner_env"
	ExtraSecretEnvDenyKeys  = "secret_env_deny_keys" // comma-separated
	ExtraCrossNSSchedule    = "cross_ns_platform_schedule"
	ExtraAffinityLocalOnly  = "platform_affinity_local_only" // sticky 组含本机步
)

// PlatformEligible 步骤是否允许「使用平台 CI Runner」选人（§5.5.2c）。
// 纯函数：fork_meta 指纹 / env；S2（L3+）在 Expand 经 ApplyS2PlatformDeny 打标后撤销。
func PlatformEligible(t *task.Task, meta *ForkMeta, runParams map[string]struct{}) bool {
	if t == nil || meta == nil {
		return false
	}
	EnsureForkMetaDefaults(meta)
	key := t.DAGNodeName()
	if key == "" {
		return false
	}
	var fs *FrozenStep
	for _, s := range meta.FrozenSteps {
		if s == nil {
			continue
		}
		if strings.TrimSpace(s.StepKey) == key {
			fs = s
			break
		}
	}
	if fs == nil || !fs.PlatformRunnerOK {
		return false
	}
	wantFP := strings.TrimSpace(fs.StepFingerprint)
	if wantFP == "" {
		return false
	}
	if ComputeStepFingerprint(t, runParams) != wantFP {
		return false
	}
	env := strings.TrimSpace(t.AgentLable["env_name"])
	wantEnv := strings.TrimSpace(meta.PlatformRunnerEnv)
	if wantEnv == "" {
		wantEnv = DefaultPlatformRunnerEnv
	}
	if env != wantEnv {
		return false
	}
	if strings.TrimSpace(t.RefJobName) == "" {
		return false
	}
	return true
}

// StampPlatformEligibility Expand 时写入步骤 extras，供调度在无模板上下文时判断。
func StampPlatformEligibility(tasks []*task.Task, meta *ForkMeta, runParams map[string]struct{}) {
	if meta == nil {
		for _, t := range tasks {
			clearPlatformStamp(t)
		}
		return
	}
	EnsureForkMetaDefaults(meta)
	for _, t := range tasks {
		if t == nil {
			continue
		}
		t.InitEmbeddedFields()
		if t.Extras == nil {
			t.Extras = map[string]string{}
		}
		if PlatformEligible(t, meta, runParams) {
			t.Extras[ExtraPlatformEligible] = "true"
			t.Extras[ExtraPlatformRunnerNS] = meta.PlatformRunnerNS
			t.Extras[ExtraPlatformRunnerEnv] = meta.PlatformRunnerEnv
		} else {
			clearPlatformStamp(t)
		}
		StampSecretEnvDenyKeys(t)
	}
}

func clearPlatformStamp(t *task.Task) {
	if t == nil {
		return
	}
	t.InitEmbeddedFields()
	if t.Extras == nil {
		t.Extras = map[string]string{}
	}
	delete(t.Extras, ExtraPlatformEligible)
	delete(t.Extras, ExtraPlatformRunnerNS)
	delete(t.Extras, ExtraPlatformRunnerEnv)
}

// TaskStampedPlatformEligible 调度侧：Expand 已打标。
func TaskStampedPlatformEligible(t *task.Task) bool {
	if t == nil {
		return false
	}
	return strings.EqualFold(strings.TrimSpace(t.Extras[ExtraPlatformEligible]), "true")
}

// TaskPlatformRunnerNS/Env 打标的平台池；缺省回退配置。
func TaskPlatformRunnerNS(t *task.Task) string {
	if t != nil {
		if v := strings.TrimSpace(t.Extras[ExtraPlatformRunnerNS]); v != "" {
			return v
		}
	}
	return GetPlatformScopeConfig().PlatformRunnerNS
}

func TaskPlatformRunnerEnv(t *task.Task) string {
	if t != nil {
		if v := strings.TrimSpace(t.Extras[ExtraPlatformRunnerEnv]); v != "" {
			return v
		}
	}
	return GetPlatformScopeConfig().PlatformRunnerEnv
}

// StampSecretEnvDenyKeys 标记不得写入 env 文件的入参键（S0）。
func StampSecretEnvDenyKeys(t *task.Task) {
	if t == nil {
		return
	}
	t.InitEmbeddedFields()
	if t.Extras == nil {
		t.Extras = map[string]string{}
	}
	keys := CollectSensitiveParamKeys(t)
	if len(keys) == 0 {
		delete(t.Extras, ExtraSecretEnvDenyKeys)
		return
	}
	t.Extras[ExtraSecretEnvDenyKeys] = strings.Join(keys, ",")
}

// CollectSensitiveParamKeys 步骤中含 Secret 引用的入参名 + 运行时令牌键。
func CollectSensitiveParamKeys(t *task.Task) []string {
	if t == nil {
		return nil
	}
	seen := map[string]struct{}{}
	var out []string
	add := func(k string) {
		k = strings.TrimSpace(k)
		if k == "" {
			return
		}
		if _, ok := seen[k]; ok {
			return
		}
		seen[k] = struct{}{}
		out = append(out, k)
	}
	for k, tmpl := range t.InputParamsTemplate {
		if secret.ContainsSecretRef(tmpl) {
			add(k)
		}
	}
	for _, k := range []string{"DEVOPS_RUNTIME_TOKEN", task.InputKeyCallbackToken} {
		if strings.TrimSpace(t.InputParams[k]) != "" {
			add(k)
		}
	}
	return out
}

// ParseSecretEnvDenyKeys 解析 extras 打标。
func ParseSecretEnvDenyKeys(t *task.Task) map[string]struct{} {
	out := map[string]struct{}{}
	if t == nil {
		return out
	}
	raw := strings.TrimSpace(t.Extras[ExtraSecretEnvDenyKeys])
	if raw == "" {
		return out
	}
	for _, p := range strings.Split(raw, ",") {
		p = strings.TrimSpace(p)
		if p != "" {
			out[p] = struct{}{}
		}
	}
	return out
}
