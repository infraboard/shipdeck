package authz

import (
	"context"
	"testing"
	"time"

	"github.com/infraboard/shipdeck/server/mcenter/namespace"
	"github.com/infraboard/shipdeck/server/mcenter/policy"
	"github.com/infraboard/shipdeck/server/mcenter/role"
)

func TestHasAdminRoleBinding(t *testing.T) {
	if hasAdminRoleBinding(nil) {
		t.Fatal("empty should be false")
	}
	if hasAdminRoleBinding([]OverviewRoleBinding{{Name: role.ROLE_USER}}) {
		t.Fatal("user is not admin")
	}
	if !hasAdminRoleBinding([]OverviewRoleBinding{{Name: role.ROLE_ADMIN}}) {
		t.Fatal("admin binding should match")
	}
}

func TestOverviewBindingFrom_GlobalNamespace(t *testing.T) {
	r := &role.Role{}
	r.Name = role.ROLE_USER
	r.DisplayName = "普通用户"
	r.Description = "d"
	r.Scope = role.SCOPE_GLOBAL
	p := &policy.Policy{}
	p.Id = 9
	p.RoleId = 3
	p.Namespace = namespace.GLOBAL_NS_NAME
	p.GrantType = policy.GrantPermanent
	p.Source = policy.SourceSystem

	b := overviewBindingFrom(p, r)
	if b.Namespace != namespace.GLOBAL_NS_NAME {
		t.Fatalf("namespace=%q", b.Namespace)
	}
	if b.DisplayName != "普通用户" || b.Name != role.ROLE_USER {
		t.Fatalf("role fields: %+v", b)
	}
	if b.GrantType != policy.GrantPermanent {
		t.Fatalf("grant_type=%q", b.GrantType)
	}
	if b.PolicyId != 9 {
		t.Fatalf("policy_id=%d", b.PolicyId)
	}
}

func TestOverviewBindingFrom_TemporaryInfer(t *testing.T) {
	exp := time.Now().Add(time.Hour)
	r := &role.Role{}
	r.Name = role.ROLE_MEMBER
	r.Scope = role.SCOPE_NAMESPACE
	p := &policy.Policy{}
	p.RoleId = 1
	p.Namespace = "demo"
	p.ExpiredAt = &exp

	b := overviewBindingFrom(p, r)
	if b.GrantType != policy.GrantTemporary {
		t.Fatalf("expected temporary, got %q", b.GrantType)
	}
	if b.Namespace != "demo" {
		t.Fatalf("namespace=%q", b.Namespace)
	}
}

func TestOverviewBindingFrom_DisplayNameFallback(t *testing.T) {
	r := &role.Role{}
	r.Name = role.ROLE_BIZ_DEV
	r.Scope = role.SCOPE_NAMESPACE
	p := &policy.Policy{}
	p.RoleId = 2
	p.Namespace = "app"
	p.GrantType = ""
	p.ExpiredAt = nil

	b := overviewBindingFrom(p, r)
	if b.DisplayName != role.ROLE_BIZ_DEV {
		t.Fatalf("display_name fallback got %q", b.DisplayName)
	}
	if b.GrantType != policy.GrantPermanent {
		t.Fatalf("empty grant + no expiry should be permanent, got %q", b.GrantType)
	}
}

func TestOverviewNilToken(t *testing.T) {
	out, err := ResolveAuthzOverview(context.TODO(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if out == nil || len(out.GlobalRoles) != 0 || len(out.Namespaces) != 0 {
		t.Fatalf("nil token should yield empty overview: %+v", out)
	}
}
