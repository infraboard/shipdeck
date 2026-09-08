package template

import (
	"strings"

	"github.com/infraboard/shipdeck/server/mcenter/namespace"

	"github.com/infraboard/mcube/v2/ioc"
)

func init() {
	ioc.Config().Registry(defaultPlatformScopeConfig)
}

var defaultPlatformScopeConfig = &PlatformScopeConfig{
	PlatformRunnerNS:           namespace.SYSTEM_NS_CODE,
	PlatformRunnerEnv:          DefaultPlatformRunnerEnv,
	MaxConcurrentPerRuntimeNS:  2,
	CrossNSPlatformSchedule:    false,
}

// PlatformScopeConfig 平台模板 / CI Runner 作用域配置（P0.4）。
// CrossNSPlatformSchedule 默认 false：P1c 开闸前禁止跨 NS 平台选人。
type PlatformScopeConfig struct {
	ioc.ObjectImpl `json:"-" yaml:"-" toml:"-"`

	// PlatformRunnerNS 平台 Runner 所在空间（默认 system）。
	PlatformRunnerNS string `json:"platform_runner_ns" yaml:"platform_runner_ns" toml:"platform_runner_ns" env:"FLOW_PLATFORM_RUNNER_NS"`
	// PlatformRunnerEnv 平台池 env（默认 ci）。
	PlatformRunnerEnv string `json:"platform_runner_env" yaml:"platform_runner_env" toml:"platform_runner_env" env:"FLOW_PLATFORM_RUNNER_ENV"`
	// MaxConcurrentPerRuntimeNS 每 runtime_ns 占用平台 Runner 的并发上限（P1b 配额消费）。
	MaxConcurrentPerRuntimeNS int `json:"max_concurrent_per_runtime_ns" yaml:"max_concurrent_per_runtime_ns" toml:"max_concurrent_per_runtime_ns" env:"FLOW_PLATFORM_MAX_CONCURRENT_PER_RUNTIME_NS"`
	// CrossNSPlatformSchedule 是否允许业务→system:ci 跨 NS 选人；P1c 前必须为 false。
	CrossNSPlatformSchedule bool `json:"cross_ns_platform_schedule" yaml:"cross_ns_platform_schedule" toml:"cross_ns_platform_schedule" env:"FLOW_CROSS_NS_PLATFORM_SCHEDULE"`
}

func (c *PlatformScopeConfig) Name() string { return "flow_platform_scope" }

func (c *PlatformScopeConfig) Init() error {
	if c == nil {
		return nil
	}
	if strings.TrimSpace(c.PlatformRunnerNS) == "" {
		c.PlatformRunnerNS = namespace.SYSTEM_NS_CODE
	}
	if strings.TrimSpace(c.PlatformRunnerEnv) == "" {
		c.PlatformRunnerEnv = DefaultPlatformRunnerEnv
	}
	if c.MaxConcurrentPerRuntimeNS <= 0 {
		c.MaxConcurrentPerRuntimeNS = 2
	}
	return nil
}

// GetPlatformScopeConfig 读取平台作用域配置；未注册时回退默认值。
func GetPlatformScopeConfig() *PlatformScopeConfig {
	obj := ioc.Config().Get("flow_platform_scope")
	if obj == nil {
		return defaultPlatformScopeConfig
	}
	cfg, ok := obj.(*PlatformScopeConfig)
	if !ok || cfg == nil {
		return defaultPlatformScopeConfig
	}
	return cfg
}

// CrossNSPlatformScheduleEnabled 开闸开关（P1c）；默认 false。
func CrossNSPlatformScheduleEnabled() bool {
	return GetPlatformScopeConfig().CrossNSPlatformSchedule
}
