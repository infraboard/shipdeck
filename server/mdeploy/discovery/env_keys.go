package discovery

// 平台标准染色 / 注册中心 env（provider 无关部分）。
const (
	EnvReleaseTag            = "MDEPLOY_RELEASE_TAG"
	EnvSlotRole              = "MDEPLOY_SLOT_ROLE"
	EnvLaneID                = "MDEPLOY_LANE_ID"
	EnvServiceID             = "MDEPLOY_SERVICE_ID"
	EnvRegistryFacilityID    = "MDEPLOY_REGISTRY_FACILITY_ID"
	EnvRegistryProvider      = "MDEPLOY_REGISTRY_PROVIDER"
	EnvRegistryServiceName   = "MDEPLOY_REGISTRY_SERVICE_NAME"
	EnvRegistryMetadataTag   = "MDEPLOY_REGISTRY_METADATA_RELEASE_TAG"
	StableReleaseTag         = "stable"
	// HeaderReleaseTag HTTP 链路透传建议头，与 traffic.ReleaseTagHeaderName 一致。
	HeaderReleaseTag = "x-release-tag"
)
