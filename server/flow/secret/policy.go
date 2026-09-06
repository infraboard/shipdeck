package secret

import (
	"fmt"
	"strings"
	"time"

	"github.com/infraboard/mcube/v2/exception"
)

// AccessPolicy 访问策略
type AccessPolicy struct {
	Mode  ACCESS_MODE  `json:"mode" description:"mode"`
	Rules []AccessRule `json:"rules" description:"规则列表"`
}

type AccessRule struct {
	ResourceKind  RESOURCE_KIND `json:"resource_kind" description:"resource kind"`
	ResourceIds   []string      `json:"resource_ids,omitempty" description:"resource ids"`
	ResourceNames []string      `json:"resource_names,omitempty" description:"resource names"`
}

func (p *AccessPolicy) Normalize() {
	if p == nil {
		return
	}
	p.Mode = NormalizeAccessMode(p.Mode)
	if p.Rules == nil {
		p.Rules = []AccessRule{}
	}
	for i := range p.Rules {
		p.Rules[i].ResourceKind = NormalizeResourceKind(p.Rules[i].ResourceKind)
		p.Rules[i].ResourceIds = trimNonEmpty(p.Rules[i].ResourceIds)
		p.Rules[i].ResourceNames = trimNonEmpty(p.Rules[i].ResourceNames)
	}
}

// DefaultAccessPolicyForCreate 新建 Secret 时按等级注入默认访问策略（细规则走独立配置页）。
// L2/L3：allowlist 且规则为空 = 默认全部拒绝，须在「访问策略」添加规则后才可被取用。
// L4 不可直接新建：须先 L2/L3 创建，再配置具体资源后升至 L4。
func DefaultAccessPolicyForCreate(level SECURITY_LEVEL) (AccessPolicy, error) {
	level = NormalizeSecurityLevel(level)
	switch level {
	case SECURITY_L1:
		return AccessPolicy{Mode: ACCESS_OPEN, Rules: []AccessRule{}}, nil
	case SECURITY_L2, SECURITY_L3:
		return AccessPolicy{Mode: ACCESS_ALLOWLIST, Rules: []AccessRule{}}, nil
	case SECURITY_L4:
		return AccessPolicy{}, exception.NewBadRequest(
			"新建不可直接选 L4：请先以 L2/L3 创建，在「访问策略」配置具体资源后，再于基础信息升至 L4",
		)
	default:
		return AccessPolicy{Mode: ACCESS_OPEN, Rules: []AccessRule{}}, nil
	}
}

// StoragePolicy 存储策略（生命周期由轮转策略负责，不在此配置过期）。
type StoragePolicy struct {
	Engine      STORAGE_ENGINE `json:"engine" description:"引擎"`
	EngineRef   string         `json:"engine_ref,omitempty" description:"engine ref"`
	MaxVersions int            `json:"max_versions" description:"max versions"`
}

func (p *StoragePolicy) Normalize() {
	if p == nil {
		return
	}
	p.Engine = NormalizeStorageEngine(p.Engine)
	p.EngineRef = strings.TrimSpace(p.EngineRef)
	if p.MaxVersions <= 0 {
		p.MaxVersions = 5
	}
}

// RotationPolicy 轮转策略
type RotationPolicy struct {
	Mode          ROTATION_MODE `json:"mode" description:"mode"`
	JobId         string        `json:"job_id,omitempty" description:"job id（Id）"`
	ScheduleId    string        `json:"schedule_id,omitempty" description:"schedule id（Id）"`
	LastRotatedAt *time.Time    `json:"last_rotated_at,omitempty" description:"last rotated at"`
	Note          string        `json:"note,omitempty" description:"备注"`
	// DeleteOldCredential 是否要求 Job 删除外部旧凭证；默认 false；Job 须声明支持
	DeleteOldCredential bool `json:"delete_old_credential,omitempty" description:"DeleteOldCredential 是否要求 Job 删除外部旧凭证；默认 false；Job 须声明支持"`
	// LastRotationStatus succeeded | failed | incomplete
	LastRotationStatus string `json:"last_rotation_status,omitempty" description:"last rotation status"`
	LastRotationTaskId string `json:"last_rotation_task_id,omitempty" description:"last rotation task id（Id）"`
	LastRotationResult string `json:"last_rotation_result,omitempty" description:"last rotation result"`
}

func (p *RotationPolicy) Normalize() {
	if p == nil {
		return
	}
	p.Mode = NormalizeRotationMode(p.Mode)
	p.JobId = strings.TrimSpace(p.JobId)
	p.ScheduleId = strings.TrimSpace(p.ScheduleId)
	p.Note = strings.TrimSpace(p.Note)
	p.LastRotationStatus = strings.TrimSpace(p.LastRotationStatus)
	p.LastRotationTaskId = strings.TrimSpace(p.LastRotationTaskId)
	p.LastRotationResult = strings.TrimSpace(p.LastRotationResult)
	if p.Mode == ROTATION_MANUAL {
		p.JobId = ""
		p.ScheduleId = ""
		p.DeleteOldCredential = false
	}
}

// SharePolicy 跨空间引用授权（目标 Secret 显式授权后，其它空间才能创建一级指针引用）。
type SharePolicy struct {
	Mode               SHARE_MODE `json:"mode" description:"mode"`
	AllowedNamespaces  []string   `json:"allowed_namespaces" description:"allowed namespaces"`
}

func (p *SharePolicy) Normalize() {
	if p == nil {
		return
	}
	p.Mode = NormalizeShareMode(p.Mode)
	p.AllowedNamespaces = uniqueTrimmed(p.AllowedNamespaces)
	if p.Mode == SHARE_NONE {
		p.AllowedNamespaces = []string{}
	}
}

// AllowsNamespace 目标是否允许指定空间创建/持有引用。
func (p *SharePolicy) AllowsNamespace(ns string) bool {
	if p == nil {
		return false
	}
	p.Normalize()
	if p.Mode != SHARE_ALLOWLIST {
		return false
	}
	ns = strings.TrimSpace(ns)
	if ns == "" {
		return false
	}
	for _, item := range p.AllowedNamespaces {
		if strings.EqualFold(item, ns) {
			return true
		}
	}
	return false
}

func uniqueTrimmed(items []string) []string {
	if len(items) == 0 {
		return []string{}
	}
	out := make([]string, 0, len(items))
	seen := map[string]struct{}{}
	for _, item := range items {
		item = strings.TrimSpace(item)
		if item == "" {
			continue
		}
		key := strings.ToLower(item)
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		out = append(out, item)
	}
	return out
}

// AuthorizeDomain 校验 Secret 产品域是否匹配调用方期望。
// expected 为空（未设置）则跳过；allowCrossDomain=true 时跳过硬边界。
func AuthorizeDomain(sec *Secret, expected DOMAIN, allowCrossDomain bool) error {
	if sec == nil {
		return exception.NewNotFound("secret not found")
	}
	if allowCrossDomain {
		return nil
	}
	if strings.TrimSpace(string(expected)) == "" {
		return nil
	}
	want := NormalizeDomain(expected)
	actual := NormalizeDomain(sec.Domain)
	if actual != want {
		return exception.NewPermissionDeny(
			"secret_domain_mismatch: Secret %s 属于域 %s，当前调用期望 %s",
			sec.SecretName, actual, want,
		)
	}
	return nil
}

// AuthorizeAccess 校验资源是否允许取该 Secret 明文。
// resourceNames 可传编码名、展示名等别名（任一命中白名单即可）。
func AuthorizeAccess(sec *Secret, kind RESOURCE_KIND, resourceID string, resourceNames ...string) error {
	if sec == nil {
		return exception.NewNotFound("secret not found")
	}
	kind = NormalizeResourceKind(kind)
	if !IsValidResourceKind(kind) {
		return exception.NewBadRequest("resource_kind 无效")
	}
	resourceID = strings.TrimSpace(resourceID)
	namesToCheck := make([]string, 0, len(resourceNames))
	seen := map[string]struct{}{}
	for _, n := range resourceNames {
		n = strings.TrimSpace(n)
		if n == "" {
			continue
		}
		key := strings.ToLower(n)
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		namesToCheck = append(namesToCheck, n)
	}

	pol := sec.AccessPolicy
	pol.Normalize()
	level := NormalizeSecurityLevel(sec.SecurityLevel)

	// Owner Service Account：以 service_account 身份取密时始终允许
	if sec.OwnerServiceAccountId != 0 && kind == RESOURCE_SERVICE_ACCOUNT {
		ownerID := strings.TrimSpace(fmt.Sprintf("%d", sec.OwnerServiceAccountId))
		if resourceID != "" && resourceID == ownerID {
			return nil
		}
	}

	if pol.Mode == ACCESS_OPEN || (len(pol.Rules) == 0 && pol.Mode != ACCESS_ALLOWLIST) {
		if level == SECURITY_L1 {
			return nil
		}
		return exception.NewPermissionDeny("该 Secret 安全等级要求 allowlist，拒绝未授权访问")
	}

	if pol.Mode != ACCESS_ALLOWLIST {
		return exception.NewPermissionDeny("访问策略无效")
	}

	for _, rule := range pol.Rules {
		if NormalizeResourceKind(rule.ResourceKind) != kind {
			continue
		}
		ids := rule.ResourceIds
		names := rule.ResourceNames
		if len(ids) == 0 && len(names) == 0 {
			return nil
		}
		if resourceID != "" && containsFold(ids, resourceID) {
			return nil
		}
		for _, resourceName := range namesToCheck {
			if containsFold(names, resourceName) {
				return nil
			}
		}
	}
	display := resourceID
	if display == "" && len(namesToCheck) > 0 {
		display = namesToCheck[0]
	}
	return exception.NewPermissionDeny("资源 %s/%s 不在 Secret 访问白名单中", kind, display)
}

// ValidatePoliciesByLevel 按安全等级校验三类策略。
// L2+ 须为 allowlist；规则可为空（默认全部拒绝，需在访问策略页再加规则）。
// L4 若配置了规则，则每条必须落到具体 resource_ids / resource_names。
// allowedEngines 为空时仅允许 application；Service 可传入已启用引擎。
func ValidatePoliciesByLevel(level SECURITY_LEVEL, access *AccessPolicy, storage *StoragePolicy, rotation *RotationPolicy, allowedEngines ...STORAGE_ENGINE) error {
	level = NormalizeSecurityLevel(level)
	if access == nil {
		access = &AccessPolicy{Mode: ACCESS_OPEN, Rules: []AccessRule{}}
	}
	access.Normalize()
	if storage == nil {
		storage = &StoragePolicy{}
	}
	storage.Normalize()
	if rotation != nil {
		rotation.Normalize()
	}

	allowed := map[STORAGE_ENGINE]bool{}
	for _, e := range allowedEngines {
		allowed[NormalizeStorageEngine(e)] = true
	}
	switch storage.Engine {
	case STORAGE_APPLICATION, STORAGE_VAULT:
		if len(allowed) > 0 && !allowed[storage.Engine] {
			return exception.NewBadRequest("存储引擎 %s 尚未对接或未启用", storage.Engine)
		}
	case STORAGE_KMS:
		return exception.NewBadRequest("存储引擎 kms 尚未对接（本期仅支持 application / vault）")
	default:
		return exception.NewBadRequest("存储引擎 %s 无效", storage.Engine)
	}

	switch level {
	case SECURITY_L1:
		// ok：可用 open 或 allowlist
	default:
		if access.Mode != ACCESS_ALLOWLIST {
			return exception.NewBadRequest("%s 及以上访问模式须为 allowlist（无规则时默认拒绝全部访问）", level)
		}
		for _, rule := range access.Rules {
			if !IsValidResourceKind(rule.ResourceKind) {
				return exception.NewBadRequest("access_policy.rules.resource_kind 无效: %s", rule.ResourceKind)
			}
		}
		if level == SECURITY_L4 {
			for _, rule := range access.Rules {
				if len(rule.ResourceIds) == 0 && len(rule.ResourceNames) == 0 {
					return exception.NewBadRequest("L4 每条访问规则必须指定 resource_ids 或 resource_names")
				}
			}
			if storage.MaxVersions < 3 {
				return exception.NewBadRequest("L4 MaxVersions 至少为 3")
			}
		}
		if level == SECURITY_L3 && storage.MaxVersions < 3 {
			storage.MaxVersions = 3
		}
	}

	if rotation != nil && rotation.Mode == ROTATION_AUTOMATIC {
		if rotation.JobId == "" || rotation.ScheduleId == "" {
			return exception.NewBadRequest("automatic 轮转必须同时配置 job_id 与 schedule_id")
		}
	}
	return nil
}

func trimNonEmpty(in []string) []string {
	if len(in) == 0 {
		return []string{}
	}
	out := make([]string, 0, len(in))
	seen := map[string]struct{}{}
	for _, s := range in {
		s = strings.TrimSpace(s)
		if s == "" {
			continue
		}
		k := strings.ToLower(s)
		if _, ok := seen[k]; ok {
			continue
		}
		seen[k] = struct{}{}
		out = append(out, s)
	}
	return out
}

func containsFold(list []string, v string) bool {
	v = strings.TrimSpace(strings.ToLower(v))
	if v == "" {
		return false
	}
	for _, x := range list {
		if strings.ToLower(strings.TrimSpace(x)) == v {
			return true
		}
	}
	return false
}
