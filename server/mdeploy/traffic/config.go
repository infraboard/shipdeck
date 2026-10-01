package traffic

import (
	"os"
	"strings"

	"github.com/infraboard/mcube/v2/ioc"
)

func init() {
	ioc.Config().Registry(defaultConfig)
}

var defaultConfig = &Config{
	TimeoutSec: 30,
	Apisix: ApisixConfig{
		TimeoutSec:        10,
		GrayUIDHeader:     "X-Gray-Uid",
		GrayAccountHeader: "X-Gray-Account",
		GrayRoutePriority: 10,
		NodeWeightTotal:   100,
	},
}

// Config P3 流量执行面配置。生产 Admin 地址在网关设施上；yaml 仅本地/CI fallback。
type Config struct {
	ioc.ObjectImpl
	// WebhookURL 全局默认；仅 lb/mesh。历史 backend_ref=https://... 仍可读作 webhook。
	WebhookURL string       `json:"webhook_url" yaml:"webhook_url" env:"MDEPLOY_TRAFFIC_WEBHOOK_URL" description:"WebhookURL 全局默认；仅 lb/mesh。历史 backend_ref=https://... 仍可读作 webhook"`
	TimeoutSec int          `json:"timeout_sec" yaml:"timeout_sec" env:"MDEPLOY_TRAFFIC_TIMEOUT_SEC"`
	Apisix     ApisixConfig `json:"apisix" yaml:"apisix"`
}

type ApisixConfig struct {
	// BaseURL / APIKey 仅本地/CI：环境还没有 Facility 时的 fallback；生产有设施则忽略。
	BaseURL           string `json:"base_url" yaml:"base_url" env:"MDEPLOY_TRAFFIC_APISIX_BASE_URL" description:"BaseURL / APIKey 仅本地/CI：环境还没有 Facility 时的 fallback；生产有设施则忽略"`
	APIKey            string `json:"api_key" yaml:"api_key" env:"MDEPLOY_TRAFFIC_APISIX_API_KEY"`
	TimeoutSec        int    `json:"timeout_sec" yaml:"timeout_sec" env:"MDEPLOY_TRAFFIC_APISIX_TIMEOUT_SEC"`
	GrayUIDHeader     string `json:"gray_uid_header" yaml:"gray_uid_header" description:"灰度 UID Header"`
	GrayAccountHeader string `json:"gray_account_header" yaml:"gray_account_header" description:"灰度账号 Header"`
	GrayRoutePriority int    `json:"gray_route_priority" yaml:"gray_route_priority"`
	NodeWeightTotal   int    `json:"node_weight_total" yaml:"node_weight_total" description:"节点权重总和"`
	// AdmitCallbackBase 数据面能访问到的平台 API 根，含 /api/devops-server/v1。空则同步时挂不上白名单插件。
	AdmitCallbackBase string `json:"admit_callback_base" yaml:"admit_callback_base" env:"MDEPLOY_ADMIT_CALLBACK_BASE" description:"数据面拉取白名单快照的 API 根"`
	// AdmitCallbackToken 平台 PAT，须能读快照并回写确认。插件用 Bearer 带上。
	AdmitCallbackToken string `json:"admit_callback_token" yaml:"admit_callback_token" env:"MDEPLOY_ADMIT_CALLBACK_TOKEN" description:"数据面拉取白名单快照的令牌"`
}

func (c *Config) Name() string { return "mdeploy_traffic" }

func (c *Config) Init() error {
	if c.TimeoutSec <= 0 {
		c.TimeoutSec = 30
	}
	if c.Apisix.TimeoutSec <= 0 {
		c.Apisix.TimeoutSec = 10
	}
	if c.Apisix.GrayUIDHeader == "" {
		c.Apisix.GrayUIDHeader = "X-Gray-Uid"
	}
	if c.Apisix.GrayAccountHeader == "" {
		c.Apisix.GrayAccountHeader = "X-Gray-Account"
	}
	if c.Apisix.GrayRoutePriority <= 0 {
		c.Apisix.GrayRoutePriority = 10
	}
	if c.Apisix.NodeWeightTotal <= 0 {
		c.Apisix.NodeWeightTotal = 100
	}
	applyAdmitCallbackEnv(&c.Apisix)
	return nil
}

// applyAdmitCallbackEnv 读文档里的两个环境变量。
// 配置加载会给字段名再加 MDEPLOY_TRAFFIC_ 前缀，嵌套字段上的全名因此对不上。
func applyAdmitCallbackEnv(cfg *ApisixConfig) {
	if cfg == nil {
		return
	}
	if strings.TrimSpace(cfg.AdmitCallbackBase) == "" {
		cfg.AdmitCallbackBase = strings.TrimSpace(os.Getenv("MDEPLOY_ADMIT_CALLBACK_BASE"))
	}
	if strings.TrimSpace(cfg.AdmitCallbackToken) == "" {
		cfg.AdmitCallbackToken = strings.TrimSpace(os.Getenv("MDEPLOY_ADMIT_CALLBACK_TOKEN"))
	}
}

func GetConfig() *Config { return defaultConfig }
