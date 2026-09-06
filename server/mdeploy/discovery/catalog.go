package discovery

import "github.com/infraboard/shipdeck/server/pkg/catalog"

type DiscoveryCatalog struct {
	Providers       []*catalog.Option `json:"providers" description:"提供方列表"`
	StandardEnvKeys []string          `json:"standard_env_keys" description:"标准环境变量键"`
	MetadataHints   []*catalog.Option `json:"metadata_hints" description:"元数据提示"`
}

func DefaultDiscoveryCatalog() *DiscoveryCatalog {
	return &DiscoveryCatalog{
		Providers: []*catalog.Option{
			catalog.Opt("nacos", "Nacos", catalog.Desc("Spring Cloud / Dubbo 常用")),
			catalog.Opt("consul", "Consul", catalog.Desc("HashiCorp 服务发现")),
			catalog.Opt("eureka", "Eureka", catalog.Desc("Spring Cloud Netflix")),
		},
		StandardEnvKeys: []string{
			EnvReleaseTag,
			EnvSlotRole,
			EnvLaneID,
			EnvServiceID,
			EnvRegistryFacilityID,
			EnvRegistryProvider,
			EnvRegistryServiceName,
			EnvRegistryMetadataTag,
		},
		MetadataHints: []*catalog.Option{
			catalog.Opt("spring-nacos", "Spring + Nacos",
				catalog.Desc("metadata.release-tag=${MDEPLOY_RELEASE_TAG}；出站透传 x-release-tag")),
			catalog.Opt("dubbo-tag", "Dubbo TagRouter",
				catalog.Desc("provider.parameters.release.tag 与会话 release_tag 一致")),
		},
	}
}
