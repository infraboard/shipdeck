package permission

import "strings"

// AgentHardBanPermCodes 项目 AI SA（绑定 ai_* 用途角色）不得授予的能力。
// 真源：服务端 Enforce；catalog / 前端仅为镜像（见 AI_AGENT_AUTHZ_DESIGN G4）。
func AgentHardBanPermCodes() []string {
	return []string{
		"flow.secret:read",
		"flow.secret:manage",
		"flow.secret:provision_platform_ci",
		"mcenter.service_account:manage",
		"ai.assistant:chat",
		"*",
	}
}

// IsAgentPurposeRole 是否为项目 AI 用途角色（含 ai_ 前缀扩展）。
func IsAgentPurposeRole(name string) bool {
	n := strings.TrimSpace(name)
	switch n {
	case "ai_reader", "ai_knowledge_writer", "ai_dev_definer", "ai_dev_runner", "ai_tester", "ai_ops":
		return true
	}
	return strings.HasPrefix(n, "ai_")
}

// IntersectAgentHardBan 返回 codes 中命中硬禁的子集。
func IntersectAgentHardBan(codes []string) []string {
	ban := map[string]struct{}{}
	for _, c := range AgentHardBanPermCodes() {
		ban[c] = struct{}{}
	}
	var hit []string
	seen := map[string]struct{}{}
	for _, c := range codes {
		c = strings.TrimSpace(c)
		if c == "" {
			continue
		}
		if _, ok := ban[c]; !ok {
			continue
		}
		if _, ok := seen[c]; ok {
			continue
		}
		seen[c] = struct{}{}
		hit = append(hit, c)
	}
	return hit
}
