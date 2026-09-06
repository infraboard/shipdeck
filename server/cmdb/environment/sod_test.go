package environment

import (
	"testing"

	"github.com/infraboard/shipdeck/server/mcenter/role"
)

func TestResolveApproverRolesDefault(t *testing.T) {
	t.Parallel()
	got := ResolveApproverRoles(nil)
	if len(got) != 2 || got[0] != role.ROLE_NS_ADMIN || got[1] != role.ROLE_BIZ_OPS {
		t.Fatalf("nil env default: %v", got)
	}
	empty := &Environment{}
	got = ResolveApproverRoles(empty)
	if len(got) != 2 {
		t.Fatalf("empty roles should default: %v", got)
	}
	custom := &Environment{}
	custom.ApproverRoles = []string{role.ROLE_BIZ_TEST}
	got = ResolveApproverRoles(custom)
	if len(got) != 1 || got[0] != role.ROLE_BIZ_TEST {
		t.Fatalf("custom roles: %v", got)
	}
}

func TestResolveExecutorRolesDefault(t *testing.T) {
	t.Parallel()
	got := ResolveExecutorRoles(nil)
	if len(got) != 3 {
		t.Fatalf("default executor len=%d want 3: %v", len(got), got)
	}
	custom := &Environment{}
	custom.ExecutorRoles = []string{role.ROLE_BIZ_DEV}
	got = ResolveExecutorRoles(custom)
	if len(got) != 1 || got[0] != role.ROLE_BIZ_DEV {
		t.Fatalf("custom executor: %v", got)
	}
}

func TestResolveForbidSelfApprove(t *testing.T) {
	t.Parallel()
	if !ResolveForbidSelfApprove(nil) {
		t.Fatal("nil should forbid self")
	}
	on := &Environment{}
	on.ForbidSelfApprove = true
	if !ResolveForbidSelfApprove(on) {
		t.Fatal("true should forbid")
	}
	off := &Environment{}
	off.ForbidSelfApprove = false
	if ResolveForbidSelfApprove(off) {
		t.Fatal("false should allow self")
	}
}

func TestRoleIntersection(t *testing.T) {
	t.Parallel()
	inter := RoleIntersection(
		[]string{role.ROLE_NS_ADMIN, role.ROLE_BIZ_OPS},
		[]string{role.ROLE_BIZ_OPS, role.ROLE_BIZ_DEV},
	)
	if len(inter) != 1 || inter[0] != role.ROLE_BIZ_OPS {
		t.Fatalf("intersection: %v", inter)
	}
	if len(RoleIntersection(nil, []string{role.ROLE_BIZ_OPS})) != 0 {
		t.Fatal("empty a should yield empty")
	}
}
