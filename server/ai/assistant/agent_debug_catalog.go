package assistant

import "github.com/infraboard/shipdeck/server/mcenter/authz"

// ApplyAgentDebugCatalog 按平台配置开关裁剪 Ld，并标记 catalog.agent_debug_enabled。
func ApplyAgentDebugCatalog(c *AICatalog) {
	if c == nil {
		return
	}
	c.AgentDebugEnabled = authz.AgentDebugEnabled()
	if c.AgentDebugEnabled {
		return
	}
	out := make([]*AgentPurpose, 0, len(c.AgentPurposes))
	for _, p := range c.AgentPurposes {
		if p != nil && p.AdminOnly {
			continue
		}
		out = append(out, p)
	}
	c.AgentPurposes = out
}
