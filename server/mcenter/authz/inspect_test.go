package authz

import (
	"context"
	"testing"

	"github.com/infraboard/shipdeck/server/mcenter/namespace"
	"github.com/infraboard/shipdeck/server/mcenter/token"
)

func TestCanInspectNamespace_Basics(t *testing.T) {
	if CanInspectNamespace(context.TODO(), nil, "demo") {
		t.Fatal("nil token must deny")
	}
	tk := &token.Token{}
	tk.UserId = 1
	tk.NamespaceName = "demo"
	tk.IsAdmin = false

	if !CanInspectNamespace(context.TODO(), tk, "") {
		t.Fatal("empty namespace should allow")
	}
	if !CanInspectNamespace(context.TODO(), tk, "demo") {
		t.Fatal("current namespace should allow")
	}
	if !CanInspectNamespace(context.TODO(), tk, namespace.DEFAULT_NS_NAME) {
		t.Fatal("default namespace should allow")
	}
	tk.IsAdmin = true
	if !CanInspectNamespace(context.TODO(), tk, "any-space") {
		t.Fatal("admin should allow any")
	}
}
