package impl

import (
	"strings"

	"github.com/infraboard/shipdeck/server/flow/trigger"
	"github.com/infraboard/shipdeck/server/flow/trigger/extract"

	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"github.com/infraboard/mcube/v2/ioc/config/log"
	"github.com/rs/zerolog"
)

func init() {
	ioc.Controller().Registry(&TriggerServiceImpl{
		AllowInsecureWebhook: true, // 未配置 secret 时默认放行，便于本地；生产务必配置 WebhookSecret
	})
}

var _ trigger.Service = (*TriggerServiceImpl)(nil)

type TriggerServiceImpl struct {
	ioc.ObjectImpl
	log        *zerolog.Logger
	extractors map[trigger.EVENT_PROVIDER]trigger.EventExtractor

	// WebhookSecret 平台级 Webhook 共享密钥（env: FLOW_TRIGGER_WEBHOOK_SECRET）
	WebhookSecret string `json:"webhook_secret" toml:"webhook_secret" yaml:"webhook_secret" env:"FLOW_TRIGGER_WEBHOOK_SECRET"`
	// AllowInsecureWebhook 未配置 WebhookSecret 时是否放行（env: FLOW_TRIGGER_WEBHOOK_ALLOW_INSECURE）
	AllowInsecureWebhook bool `json:"allow_insecure_webhook" toml:"allow_insecure_webhook" yaml:"allow_insecure_webhook" env:"FLOW_TRIGGER_WEBHOOK_ALLOW_INSECURE"`
}

func (i *TriggerServiceImpl) Name() string {
	return trigger.APP_NAME
}

func (i *TriggerServiceImpl) Init() error {
	i.log = log.Sub(i.Name())
	i.extractors = map[trigger.EVENT_PROVIDER]trigger.EventExtractor{
		trigger.EVENT_PROVIDER_CUSTOM: &extract.CustomExtractor{},
		trigger.EVENT_PROVIDER_GITLAB: &extract.GitLabExtractor{},
		trigger.EVENT_PROVIDER_GITHUB: &extract.GitHubExtractor{},
	}
	if strings.TrimSpace(i.WebhookSecret) == "" {
		if i.AllowInsecureWebhook {
			i.log.Warn().Msg("FLOW_TRIGGER_WEBHOOK_SECRET empty; webhook auth disabled (set secret for production)")
		} else {
			i.log.Warn().Msg("FLOW_TRIGGER_WEBHOOK_SECRET empty and allow_insecure_webhook=false; webhooks will be rejected")
		}
	}
	if datasource.Get().AutoMigrate {
		if err := datasource.DB().AutoMigrate(&trigger.Policy{}, &trigger.TriggerRecord{}); err != nil {
			i.log.Error().Err(err).Msg("auto migrate trigger failed")
			return err
		}
	}
	return nil
}
