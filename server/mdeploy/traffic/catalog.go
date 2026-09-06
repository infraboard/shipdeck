package traffic

import (
	deployunit "github.com/infraboard/shipdeck/server/mdeploy/deploy_unit"
	"github.com/infraboard/shipdeck/server/pkg/catalog"
)

type TrafficCatalog struct {
	Providers         []*catalog.Option `json:"providers" description:"提供方列表"`
	GrayUIDHeader     string            `json:"gray_uid_header" description:"灰度 UID Header"`
	GrayAccountHeader string            `json:"gray_account_header" description:"灰度账号 Header"`
	ReleaseTagHeader  string            `json:"release_tag_header" description:"发布标签 Header"`
	NodeWeightTotal   int               `json:"node_weight_total" description:"节点权重总和"`
}

func DefaultTrafficCatalog() *TrafficCatalog {
	cfg := GetConfig().Apisix
	return &TrafficCatalog{
		Providers: []*catalog.Option{
			catalog.Opt(string(deployunit.TRAFFIC_PROVIDER_APISIX), "APISIX 边缘网关",
				catalog.Hint("默认"),
				catalog.Detail("独立 APISIX Admin API；切流/调权/白名单走网关设施。"),
			),
			catalog.Opt(string(deployunit.TRAFFIC_PROVIDER_LB), "负载均衡 / 云 LB",
				catalog.Hint("Webhook"),
			),
			catalog.Opt(string(deployunit.TRAFFIC_PROVIDER_INGRESS), "Ingress",
				catalog.Hint("仅账本"),
			),
			catalog.Opt(string(deployunit.TRAFFIC_PROVIDER_MESH), "Service Mesh",
				catalog.Hint("Webhook"),
			),
			catalog.Opt(string(deployunit.TRAFFIC_PROVIDER_MANUAL), "手动/内网",
				catalog.Hint("预发"),
			),
		},
		GrayUIDHeader:     cfg.GrayUIDHeader,
		GrayAccountHeader: cfg.GrayAccountHeader,
		ReleaseTagHeader:  ReleaseTagHeaderName,
		NodeWeightTotal:   cfg.NodeWeightTotal,
	}
}
