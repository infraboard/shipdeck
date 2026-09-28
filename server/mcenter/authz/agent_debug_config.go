package authz

import (
	"github.com/infraboard/mcube/v2/ioc"
)

func init() {
	ioc.Config().Registry(&AgentDebugConfig{})
}

// AgentDebugConfig 平台 AI Debug（Ld）。默认关；生产勿开。
// toml: [ai_agent] debug = true
type AgentDebugConfig struct {
	ioc.ObjectImpl
	Debug bool `json:"debug" toml:"debug" yaml:"debug" env:"AI_AGENT_DEBUG"`
}

func (c *AgentDebugConfig) Name() string { return "ai_agent" }

var agentDebugEnabledOverride *bool

// AgentDebugEnabled 配置开关。未配 / 取配置失败 → false。
func AgentDebugEnabled() bool {
	if agentDebugEnabledOverride != nil {
		return *agentDebugEnabledOverride
	}
	defer func() { _ = recover() }()
	v := ioc.Config().Get("ai_agent")
	if v == nil {
		return false
	}
	c, ok := v.(*AgentDebugConfig)
	return ok && c != nil && c.Debug
}

// SetAgentDebugEnabledForTest 仅单测覆盖配置开关；返回 restore。
func SetAgentDebugEnabledForTest(v bool) func() {
	prev := agentDebugEnabledOverride
	b := v
	agentDebugEnabledOverride = &b
	return func() { agentDebugEnabledOverride = prev }
}
