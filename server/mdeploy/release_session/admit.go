package releasesession

import "github.com/infraboard/shipdeck/server/mdeploy/gateway"

type AdmitForm struct {
	GatewayId   string                 `json:"gateway_id,omitempty"`
	RouteId     string                 `json:"route_id,omitempty"`
	Mode        string                 `json:"mode,omitempty"`
	Keys        []gateway.AdmitKey     `json:"keys"`
	Rule        *gateway.AdmitRule     `json:"rule,omitempty"`
	Warnings    []gateway.AdmitOverlap `json:"warnings,omitempty"`
	BlockReason string                 `json:"block_reason,omitempty"`
	SyncMessage string                 `json:"sync_message,omitempty"`
	SyncFailed  bool                   `json:"sync_failed,omitempty"`
	// SuggestedValues 按 key 给出**可复用**的建议值（同一网关上这个 key 已经用过的）。
	// 界面据此自动补齐输入框：用户不必知道该填什么（真实诉求）。
	SuggestedValues map[string][]string `json:"suggested_values,omitempty"`
	// SuggestionSource 建议来源说明（人类可读，便于判断要不要用）。
	SuggestionSource string `json:"suggestion_source,omitempty"`
}

type SaveAdmitRequest struct {
	ReleaseSessionId string   `json:"-"`
	Namespace        string   `json:"-"`
	Key              string   `json:"key"`
	Values           []string `json:"values"`
}
