package middleware

import (
	"testing"

	"github.com/infraboard/shipdeck/server/mcenter/endpoint"
)

func TestApprovalAppliesToBody_Subset(t *testing.T) {
	route := &endpoint.RouteEntry{
		RequiredApproval: true,
		Extras: map[string]string{
			endpoint.META_APPROVAL_ACTIONS_KEY: "switch_traffic,promote_weight,apply_whitelist",
		},
	}
	if !approvalAppliesToBody(route, []byte(`{"action":"promote_weight"}`)) {
		t.Fatal("promote_weight must require approval")
	}
	if approvalAppliesToBody(route, []byte(`{"action":"deploy.roll"}`)) {
		t.Fatal("deploy.roll must not require approval")
	}
	if !approvalAppliesToBody(&endpoint.RouteEntry{RequiredApproval: true}, []byte(`{"action":"deploy.roll"}`)) {
		t.Fatal("no action subset: whole route requires approval")
	}
}
