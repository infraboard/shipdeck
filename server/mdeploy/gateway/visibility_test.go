package gateway

import (
	"strings"
	"testing"

	"github.com/infraboard/mcube/v2/exception"
)

func TestGatewayVisibleInNamespace(t *testing.T) {
	shared := &Gateway{ShareMode: ShareShared, Namespace: "team-a"}
	if !GatewayVisibleInNamespace(shared, "team-b") {
		t.Fatal("shared should be visible everywhere")
	}
	nsGw := &Gateway{ShareMode: ShareNamespace, Namespace: "team-a"}
	if !GatewayVisibleInNamespace(nsGw, "team-a") {
		t.Fatal("same ns")
	}
	if GatewayVisibleInNamespace(nsGw, "team-b") {
		t.Fatal("other ns should hide")
	}
	if GatewayVisibleInNamespace(nsGw, "") {
		t.Fatal("empty ns should hide exclusive")
	}
	legacy := &Gateway{ShareMode: ShareDedicated, Namespace: "team-a"}
	if !GatewayVisibleInNamespace(legacy, "team-a") {
		t.Fatal("legacy dedicated")
	}
}

func TestVisibleInNamespace(t *testing.T) {
	items := []*Gateway{
		{FacilityId: "1", ShareMode: ShareShared, Namespace: "a"},
		{FacilityId: "2", ShareMode: ShareNamespace, Namespace: "a"},
		{FacilityId: "3", ShareMode: ShareNamespace, Namespace: "b"},
	}
	got := VisibleInNamespace(items, "a")
	if len(got) != 2 || got[0].FacilityId != "1" || got[1].FacilityId != "2" {
		t.Fatalf("%v", got)
	}
}

func TestAssertVisibleInNamespace(t *testing.T) {
	nsGw := &Gateway{FacilityId: "gw-x", ShareMode: ShareNamespace, Namespace: "team-a"}
	if err := AssertVisibleInNamespace(nsGw, "team-a"); err != nil {
		t.Fatal(err)
	}
	if err := AssertVisibleInNamespace(nsGw, ""); err != nil {
		t.Fatal("empty viewer ns should skip assert")
	}
	err := AssertVisibleInNamespace(nsGw, "team-b")
	if err == nil {
		t.Fatal("expected not found")
	}
	if !exception.IsNotFoundError(err) && !strings.Contains(err.Error(), "not found") {
		t.Fatalf("want not found, got %v", err)
	}
}
