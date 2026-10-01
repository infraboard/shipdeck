package apprelease_test

import (
	"testing"

	"github.com/infraboard/shipdeck/server/mdeploy/apprelease"
)

func TestFullLinkTrafficText(t *testing.T) {
	reclaimed := []apprelease.MemberExecutionView{
		{SessionId: "a", SessionStatus: "awaiting_user", CanaryWeight: 0},
		{SessionId: "b", SessionStatus: "completed", CanaryWeight: 0},
	}
	if got := apprelease.FullLinkTrafficText("running", "canary", reclaimed); got != "流量已在主版本槽" {
		t.Fatalf("reclaimed canary: %s", got)
	}
	partial := []apprelease.MemberExecutionView{
		{SessionId: "a", CanaryWeight: 20},
		{SessionId: "b", CanaryWeight: 0},
		{SessionId: "c", SessionStatus: "cancelled", CanaryWeight: 0},
	}
	if got := apprelease.FullLinkTrafficText("running", "canary", partial); got != "金丝雀放量中，最高权重 20%" {
		t.Fatalf("partial: %s", got)
	}
	if got := apprelease.FullLinkTrafficText("completed", "canary", reclaimed); got != "已办结 · 流量已在主版本槽" {
		t.Fatalf("closed: %s", got)
	}
	unopened := []apprelease.MemberExecutionView{{ServiceId: "s1"}}
	if got := apprelease.FullLinkTrafficText("running", "canary", unopened); got != "还有服务没开会话" {
		t.Fatalf("unopened: %s", got)
	}
	switched := []apprelease.MemberExecutionView{
		{SessionId: "a", ActiveSlotRole: "slot_b"},
	}
	if got := apprelease.FullLinkTrafficText("running", "blue_green", switched); got != "已切流" {
		t.Fatalf("switched: %s", got)
	}
	if got := apprelease.FullLinkTrafficText("running", "gray", []apprelease.MemberExecutionView{
		{SessionId: "a"},
	}); got != "尚未切流" {
		t.Fatalf("gray pending: %s", got)
	}
}
