package assistant

import (
	"strings"

	"github.com/infraboard/shipdeck/server/ai/airesource"
)

// SuggestAudienceFromRoles 按智能体或人类空间角色猜作业角色。
// 仅 ai_reader / 无 biz_* / 多种工种并存 → 不猜。
func SuggestAudienceFromRoles(roles []string) string {
	hits := AudiencesFromRoles(roles)
	if len(hits) == 1 {
		return hits[0]
	}
	return ""
}

// AudiencesFromRoles 登录者/Key 上能对应到的作业角色（去重，多种并存全返回）。
func AudiencesFromRoles(roles []string) []string {
	seen := map[string]struct{}{}
	var hits []string
	for _, r := range roles {
		a := audienceHintFromRole(r)
		if a == "" {
			continue
		}
		if _, ok := seen[a]; ok {
			continue
		}
		seen[a] = struct{}{}
		hits = append(hits, a)
	}
	return hits
}

func audienceHintFromRole(name string) string {
	switch strings.TrimSpace(name) {
	case "ai_tester", "biz_test":
		return "test"
	case "ai_ops", "ai_debug", "biz_ops":
		return "ops"
	case "ai_dev_definer", "ai_dev_runner", "biz_dev":
		return "dev"
	default:
		return ""
	}
}

var purposeRank = map[string]int{
	"L0": 1, "L1": 2, "L2": 3, "L2r": 4, "Lt": 5, "L3": 6, "Ld": 7, "Lx": 8,
}

// HighestAgentPurpose 当前角色里最高的智能体档位；无人机角色则空。
func HighestAgentPurpose(roles []string) string {
	best := ""
	bestN := 0
	for _, r := range roles {
		p := PurposeOfRoleName(r)
		n := purposeRank[p]
		if n > bestN {
			best, bestN = p, n
		}
	}
	return best
}

// SuggestAudienceNote 给 MCP / catalog：猜不到时怎么问人。
func SuggestAudienceNote(audience string) string {
	if strings.TrimSpace(audience) != "" {
		return "这把 Key 的角色暗示作业角色是 " + audience + "；用户仍可改口（例如「切换到运维作业」或「按运维看」）"
	}
	return "仅只读或角色含混时不猜作业角色。请用户说明：我是研发 / 测试 / 运维；页内助手可说「按运维看」"
}

// ParseAudienceHint 识别用户改口（hints.audience 或「按运维看」）。不含糊匹配单独的「运维」二字。
func ParseAudienceHint(s string) string {
	s = strings.TrimSpace(s)
	if airesource.ValidAudience(s) {
		return s
	}
	pairs := []struct {
		needles []string
		aud     string
	}{
		{[]string{"按运维看", "按运维作业", "切换到运维", "我是运维"}, airesource.AudienceOps},
		{[]string{"按测试看", "按测试作业", "切换到测试", "我是测试"}, airesource.AudienceTest},
		{[]string{"按研发看", "按开发看", "切换到研发", "我是研发", "我是开发"}, airesource.AudienceDev},
		{[]string{"按全员看", "只要全员"}, airesource.AudienceAll},
	}
	for _, p := range pairs {
		for _, n := range p.needles {
			if strings.Contains(s, n) {
				return p.aud
			}
		}
	}
	return ""
}

// LivePlaybookQuery 页内助手现取提问手册的检索条件。
type LivePlaybookQuery struct {
	SearchAudience string
	KeepBodies     []string
	Note           string
}

// ResolveLivePlaybookQuery 覆盖优先于角色猜测；多种工种并集；猜不到只取全员手册。
func ResolveLivePlaybookQuery(roles []string, hint string) LivePlaybookQuery {
	if a := ParseAudienceHint(hint); a != "" {
		return LivePlaybookQuery{
			SearchAudience: a,
			Note:           "已按用户指定作业角色 " + a + " 现取提问手册",
		}
	}
	union := AudiencesFromRoles(roles)
	if len(union) == 1 {
		return LivePlaybookQuery{
			SearchAudience: union[0],
			Note:           "已按作业角色 " + union[0] + " 现取提问手册",
		}
	}
	if len(union) > 1 {
		keep := append([]string{airesource.AudienceAll}, union...)
		return LivePlaybookQuery{
			SearchAudience: "",
			KeepBodies:     keep,
			Note:           "已按作业角色 " + strings.Join(union, "/") + " 并集现取提问手册",
		}
	}
	return LivePlaybookQuery{
		SearchAudience: airesource.AudienceAll,
		Note:           "未指定作业角色，只现取全员提问手册。可说「按研发/测试/运维看」",
	}
}

// PurposeOfRoleName 角色名 → 用途档位 L0…Lx。非 AI 角色返回空。
func PurposeOfRoleName(name string) string {
	n := strings.TrimSpace(name)
	if n == "" {
		return ""
	}
	for _, p := range DefaultAgentPurposes() {
		if p == nil {
			continue
		}
		for _, rn := range p.DefaultRoleNames {
			if rn == n {
				return p.Value
			}
		}
	}
	if strings.HasPrefix(n, "ai_") {
		return "Lx"
	}
	return ""
}

func allPurposeValues() []string {
	out := make([]string, 0, 8)
	for _, p := range DefaultAgentPurposes() {
		if p != nil && p.Value != "" && !p.AdminOnly {
			out = append(out, p.Value)
		}
	}
	return out
}

// PurposeAdminOnly 是否仅系统管理员可绑定（不进空间 allowed_purposes）。
func PurposeAdminOnly(value string) bool {
	v := strings.TrimSpace(value)
	if v == "" {
		return false
	}
	for _, p := range DefaultAgentPurposes() {
		if p != nil && p.Value == v {
			return p.AdminOnly
		}
	}
	return false
}
