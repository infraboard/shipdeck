package role

import "testing"

func TestIsBuiltinRoleName_IncludesNsAdmin(t *testing.T) {
	if !IsBuiltinRoleName(ROLE_NS_ADMIN) {
		t.Fatal("ns_admin must be builtin")
	}
	if IsBuiltinRoleName("custom_role_xyz") {
		t.Fatal("unknown name must not be builtin")
	}
}

func TestNamespaceRoleSortKey_Order(t *testing.T) {
	if NamespaceRoleSortKey(ROLE_MEMBER) >= NamespaceRoleSortKey(ROLE_NS_ADMIN) {
		t.Fatal("member should sort before ns_admin")
	}
	if NamespaceRoleSortKey(ROLE_NS_ADMIN) >= NamespaceRoleSortKey(ROLE_BIZ_DEV) {
		t.Fatal("ns_admin should sort before biz_dev")
	}
	if NamespaceRoleSortKey(ROLE_BIZ_OPS) >= NamespaceRoleSortKey("zzz_custom") {
		t.Fatal("builtin biz roles should sort before custom")
	}
}

func TestBuiltinRoles_ContainsNsAdminSpec(t *testing.T) {
	found := false
	for _, s := range BuiltinRoles() {
		if s.Name != ROLE_NS_ADMIN {
			continue
		}
		found = true
		if s.Scope != SCOPE_NAMESPACE {
			t.Fatalf("ns_admin scope=%s", s.Scope)
		}
		if s.DisplayName != "空间管理员" {
			t.Fatalf("display_name=%q", s.DisplayName)
		}
	}
	if !found {
		t.Fatal("BuiltinRoles missing ns_admin")
	}
}
