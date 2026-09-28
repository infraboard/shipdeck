package pipeline

import (
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"sort"
	"strings"

	"github.com/infraboard/shipdeck/server/mcenter/namespace"
)

// ResolveLockScope 推导锁作用域。
// concurrency_group 非空时强制 group（跨模板资源组优先于 template_app）。
// 否则显式 lock_scope 生效；皆空则 template。
func ResolveLockScope(lockScope LOCK_SCOPE, concurrencyGroup string) LOCK_SCOPE {
	if strings.TrimSpace(concurrencyGroup) != "" {
		return LOCK_SCOPE_GROUP
	}
	if strings.TrimSpace(string(lockScope)) != "" {
		return NormalizeLockScope(lockScope)
	}
	return LOCK_SCOPE_TEMPLATE
}

// ResolveAppKey 从 labels / params 解析应用键（template_app 用）。
// 优先 service_id/service_name：同一 Application 下多服务（shop-api ∥ shop-web）可并行；
// 否则回退 application_id。
func ResolveAppKey(labels map[string]string, params PipelineRunParams) string {
	pick := func(keys []string) string {
		for _, k := range keys {
			if labels != nil {
				if v := strings.TrimSpace(labels[k]); v != "" {
					return v
				}
			}
		}
		if params != nil {
			m := params.ToAnyMap()
			for _, k := range keys {
				if v, ok := m[k]; ok {
					if s, ok := v.(string); ok && strings.TrimSpace(s) != "" {
						return strings.TrimSpace(s)
					}
				}
			}
		}
		return ""
	}
	if v := pick([]string{"service_id", "service_name", "service"}); v != "" {
		return v
	}
	if v := pick([]string{"application_id", "application", "blueprint_entity", "app_id", "app"}); v != "" {
		return v
	}
	if labels != nil {
		if v := strings.TrimSpace(labels["blueprint_plan_key"]); v != "" {
			return v
		}
	}
	return ""
}

// ComputeAdmissionKey 规范化互斥键（含 namespace）。
func ComputeAdmissionKey(ns string, lockScope LOCK_SCOPE, templateID, concurrencyGroup, appKey string) string {
	ns = strings.TrimSpace(ns)
	if ns == "" {
		ns = namespace.DEFAULT_NS_NAME
	}
	scope := ResolveLockScope(lockScope, concurrencyGroup)
	tid := strings.TrimSpace(templateID)
	group := strings.TrimSpace(concurrencyGroup)
	app := strings.TrimSpace(appKey)

	var raw string
	switch scope {
	case LOCK_SCOPE_GROUP:
		if group == "" {
			return ""
		}
		raw = "group|" + ns + "|" + group
	case LOCK_SCOPE_TEMPLATE_APP:
		if tid == "" {
			return ""
		}
		if app == "" {
			// 无 app_key 降级整模板串行
			raw = "template|" + ns + "|" + tid
		} else {
			raw = "template_app|" + ns + "|" + tid + "|" + app
		}
	default:
		if tid == "" {
			return ""
		}
		raw = "template|" + ns + "|" + tid
	}
	sum := sha1.Sum([]byte(raw))
	return hex.EncodeToString(sum[:])
}

// IsAdmissionWaiting 是否处于准入等待（等资源组，未占 Agent）。
func IsAdmissionWaiting(p *PipelineTask) bool {
	if p == nil {
		return false
	}
	return NormalizeAdmissionState(p.AdmissionState) == ADMISSION_STATE_WAITING
}

// AdmissionWaitingDispatchMessage 触发侧派发成功但进入准入等待时的可读说明。
func AdmissionWaitingDispatchMessage(p *PipelineTask) string {
	if !IsAdmissionWaiting(p) {
		return ""
	}
	msg := "已派发：等待资源组（准入闸），未占用 Agent"
	if p != nil {
		if id := strings.TrimSpace(p.AdmissionWaitsOn); id != "" {
			msg += "；持锁运行 " + id
		}
	}
	return msg
}

// AllowReplaceAfterGate nil/true 允许在持锁方待审核时仍 replace。
func AllowReplaceAfterGate(v *bool) bool {
	if v == nil {
		return true
	}
	return *v
}

// AllowsAdmissionReplace 仅 manual 允许真正打断持锁运行；系统触发须降级 queue。
func AllowsAdmissionReplace(src TRIGGER_SOURCE) bool {
	return NormalizeTriggerSource(src) == TRIGGER_SOURCE_MANUAL
}

// SuggestedWebhookAdmission 新建/向导建议：queue + keep_latest（不强制改存量）。
func SuggestedWebhookAdmission() (OVERLAP_POLICY, COALESCE_POLICY) {
	return OVERLAP_QUEUE, COALESCE_KEEP_LATEST
}

// AdmissionBusyMessage 持锁冲突文案。
func AdmissionBusyMessage(keyDisplay, holderID string) string {
	if strings.TrimSpace(keyDisplay) != "" {
		return fmt.Sprintf("%s: 资源组已有未结束的运行 %s，请等待结束或先取消", CodeAdmissionBusy, holderID)
	}
	return fmt.Sprintf("%s: 该模板已有未结束的运行 %s，请等待结束或先取消", CodeAdmissionBusy, holderID)
}

// DefaultCoalesceDims 未配置维度时的常用指纹字段（仅 coalesce_policy≠none 时使用）。
func DefaultCoalesceDims() []string {
	return []string{"application_id", "git_ref", "commit_sha"}
}

// ComputeAdmissionFingerprint 合并指纹：admission_key + trigger_source + coalesce_dims 取值。
// dims 中特殊名 params_hash 表示运行参数稳定哈希。
func ComputeAdmissionFingerprint(admissionKey string, trigger TRIGGER_SOURCE, dims []string, labels map[string]string, params PipelineRunParams) string {
	key := strings.TrimSpace(admissionKey)
	if key == "" {
		return ""
	}
	src := string(NormalizeTriggerSource(trigger))
	parts := []string{key, src}
	paramMap := params.ToMap()
	sorted := append([]string(nil), dims...)
	for i := range sorted {
		sorted[i] = strings.TrimSpace(sorted[i])
	}
	// 稳定顺序，避免模板 dims 顺序影响指纹
	sort.Strings(sorted)
	for _, d := range sorted {
		if d == "" {
			continue
		}
		parts = append(parts, d+"="+coalesceDimValue(d, labels, paramMap, params))
	}
	sum := sha1.Sum([]byte(strings.Join(parts, "|")))
	return hex.EncodeToString(sum[:])
}

func hashPipelineParams(params PipelineRunParams) string {
	m := params.ToMap()
	if len(m) == 0 {
		return ""
	}
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		parts = append(parts, k+"="+m[k])
	}
	sum := sha1.Sum([]byte(strings.Join(parts, "&")))
	return hex.EncodeToString(sum[:8])
}

func coalesceDimValue(dim string, labels map[string]string, paramMap map[string]string, params PipelineRunParams) string {
	if dim == "params_hash" {
		return hashPipelineParams(params)
	}
	aliases := coalesceDimAliases(dim)
	for _, k := range aliases {
		if labels != nil {
			if v := strings.TrimSpace(labels[k]); v != "" {
				return v
			}
		}
		if paramMap != nil {
			if v := strings.TrimSpace(paramMap[k]); v != "" {
				return v
			}
		}
	}
	return ""
}

func coalesceDimAliases(dim string) []string {
	switch dim {
	case "application_id":
		return []string{"application_id", "application", "app_id", "app", "blueprint_entity"}
	case "git_ref":
		return []string{"git_ref", "ref", "branch", "tag"}
	case "commit_sha":
		return []string{"commit_sha", "commit", "sha", "revision"}
	default:
		return []string{dim}
	}
}
