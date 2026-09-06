package gateway

const APP_NAME = "gateway"

const (
	EngineAPISIX = "apisix"

	ShareShared    = "shared"
	ShareNamespace = "namespace"
	// ShareDedicated 历史别名，Normalize 时归一为 ShareNamespace。
	ShareDedicated = "dedicated"

	LabelManagedBy    = "managed-by"
	LabelManagedValue = "mdeploy"
	LabelLaneID       = "mdeploy-lane-id"
	LabelLaneIDDot    = "mdeploy.lane-id"
	LabelServiceID    = "mdeploy-service-id"
	LabelServiceIDDot = "mdeploy.service-id"

	// 探测回写到 Facility.Labels（Facility 无独立连通字段）
	LabelLastProbeOK = "gateway.last_probe_ok"
	LabelLastProbeAt = "gateway.last_probe_at"
)
