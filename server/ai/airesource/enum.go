package airesource

import "strings"

const (
	OwnerScopeRole      = "role"
	OwnerScopeNamespace = "namespace"

	KindStandard   = "standard"
	KindPlaybook   = "playbook"
	KindSkill      = "skill"
	KindKnowledge  = "knowledge"
	KindMcpSnippet = "mcp_snippet"

	AudienceAll  = "all"
	AudienceDev  = "dev"
	AudienceTest = "test"
	AudienceOps  = "ops"

	ConsumeLive = "live"
	ConsumePin  = "pin"
	ConsumeBoth = "both"

	LogicalNameDefault = "default"

	// PlatformNamespace 平台改角色基线占用的保留空间编码（非租户，避免空字符串撞唯一索引）。
	PlatformNamespace = "_platform"
)

func IsPlatformNamespace(ns string) bool {
	return strings.TrimSpace(ns) == PlatformNamespace
}

func IsPlatformResource(r *Resource) bool {
	return r != nil && r.OwnerScope == OwnerScopeRole && r.Namespace == PlatformNamespace
}

func ValidOwnerScope(v string) bool {
	switch v {
	case OwnerScopeRole, OwnerScopeNamespace:
		return true
	default:
		return false
	}
}

func ValidKind(v string) bool {
	switch v {
	case KindStandard, KindPlaybook, KindSkill, KindKnowledge, KindMcpSnippet:
		return true
	default:
		return false
	}
}

func ValidGrantHint(v string) bool {
	v = strings.TrimSpace(v)
	if v == "" {
		return true
	}
	need, ok := strings.CutPrefix(v, "needs_purpose=")
	if !ok {
		return false
	}
	switch need {
	case "L0", "L1", "L2", "L2r", "Lt", "L3":
		return true
	default:
		return false
	}
}

func DefaultConsumeForKind(kind string) string {
	switch kind {
	case KindPlaybook, KindKnowledge:
		return ConsumeLive
	case KindMcpSnippet:
		return ConsumePin
	default:
		return ConsumeBoth
	}
}

func ValidAudience(v string) bool {
	switch v {
	case AudienceAll, AudienceDev, AudienceTest, AudienceOps:
		return true
	default:
		return false
	}
}

func ValidConsume(v string) bool {
	switch v {
	case ConsumeLive, ConsumePin, ConsumeBoth:
		return true
	default:
		return false
	}
}

// MatchesAudienceFilter 检索过滤：空=全部；指定工种时含该工种 + 全员底线。
func MatchesAudienceFilter(resourceAudience, want string) bool {
	if want == "" {
		return true
	}
	if resourceAudience == want {
		return true
	}
	if want != AudienceAll && resourceAudience == AudienceAll {
		return true
	}
	return false
}
