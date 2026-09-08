package template

import (
	"testing"

	"github.com/infraboard/shipdeck/server/mcenter/namespace"
)

func TestResolveForRun_PublicGate(t *testing.T) {
	tpl := &Template{}
	pub := true
	tpl.IsPublic = &pub
	tpl.Namespace = namespace.SYSTEM_NS_CODE
	if !tpl.IsPublicValue() {
		t.Fatal("public")
	}
	priv := false
	tpl.IsPublic = &priv
	if tpl.IsPublicValue() {
		t.Fatal("private")
	}
}
