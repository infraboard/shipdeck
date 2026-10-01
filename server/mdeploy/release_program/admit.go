package releaseprogram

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
}

type SaveAdmitRequest struct {
	ReleaseProgramId string   `json:"-"`
	Namespace        string   `json:"-"`
	Key              string   `json:"key"`
	Values           []string `json:"values"`
}
