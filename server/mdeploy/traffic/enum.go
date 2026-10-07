package traffic

// OP_KIND 流量操作审计类型（P1 账本）
type OP_KIND string

func (k OP_KIND) String() string { return string(k) }

const (
	OP_SWITCH      OP_KIND = "switch_traffic"
	OP_PROMOTE     OP_KIND = "promote_weight"
	OP_WHITELIST   OP_KIND = "apply_whitelist"
	OP_GATEWAY_TAG OP_KIND = "sync_gateway_tag"
)
