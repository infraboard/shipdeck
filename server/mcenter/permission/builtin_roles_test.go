package permission_test

import (
	"testing"

	"github.com/infraboard/shipdeck/server/mcenter/authz"
	"github.com/infraboard/shipdeck/server/mcenter/permission"
	"github.com/infraboard/shipdeck/server/mcenter/role"
)

func TestBuiltinRolePermissions_Scheme1ScopeSplit(t *testing.T) {
	packs := permission.BuiltinRolePermissions()
	meta := map[string]permission.Spec{}
	for _, s := range permission.BuiltinPermissions() {
		meta[s.Code] = s
	}

	assertPackScope := func(roleName, wantScope string) {
		t.Helper()
		codes := packs[roleName]
		if len(codes) == 0 && roleName != role.ROLE_ADMIN {
			t.Fatalf("%s pack empty", roleName)
		}
		for _, code := range codes {
			if code == permission.PermAll {
				continue
			}
			s, ok := meta[code]
			if !ok {
				t.Fatalf("%s unknown perm %s", roleName, code)
			}
			if s.Scope != wantScope {
				t.Fatalf("%s binds %s scope=%s, want %s", roleName, code, s.Scope, wantScope)
			}
		}
	}

	assertPackScope(role.ROLE_GUEST, permission.SCOPE_GLOBAL)
	assertPackScope(role.ROLE_USER, permission.SCOPE_GLOBAL)
	assertPackScope(role.ROLE_PLATFORM_OPS, permission.SCOPE_GLOBAL)
	assertPackScope(role.ROLE_MEMBER, permission.SCOPE_NAMESPACE)
	assertPackScope(role.ROLE_NS_ADMIN, permission.SCOPE_NAMESPACE)
	assertPackScope(role.ROLE_BIZ_DEV, permission.SCOPE_NAMESPACE)
	assertPackScope(role.ROLE_BIZ_OPS, permission.SCOPE_NAMESPACE)
	assertPackScope(role.ROLE_BIZ_TEST, permission.SCOPE_NAMESPACE)
	assertPackScope(role.ROLE_AI_READER, permission.SCOPE_NAMESPACE)

	guestUI := authz.BuildUIActions(packs[role.ROLE_GUEST])
	userUI := authz.BuildUIActions(packs[role.ROLE_USER])
	memberUI := authz.BuildUIActions(packs[role.ROLE_MEMBER])
	nsAdmin := packs[role.ROLE_NS_ADMIN]

	if guestUI["ui.flow:pipeline"] || userUI["ui.flow:pipeline"] {
		t.Fatal("global guest/user must not unlock space delivery menus alone")
	}
	if !memberUI["ui.flow:pipeline"] {
		t.Fatal("member should unlock pipeline menu")
	}
	if userUI["ui.settings:view"] {
		t.Fatal("user must not unlock settings")
	}

	has := func(code string) bool {
		for _, c := range nsAdmin {
			if c == code {
				return true
			}
		}
		return false
	}
	if !has(permission.PermMcenterNamespaceMemberManage) ||
		!has(permission.PermMcenterAccessRequestReview) ||
		!has(permission.PermMcenterServiceAccountManage) {
		t.Fatal("ns_admin must include governance perms")
	}
	if has(permission.PermMdeployDeployWrite) || has(permission.PermMdeployReleaseWrite) {
		t.Fatal("ns_admin must not include deploy/release write")
	}

	aiReader := packs[role.ROLE_AI_READER]
	aiHas := func(code string) bool {
		for _, c := range aiReader {
			if c == code {
				return true
			}
		}
		return false
	}
	if !aiHas(permission.PermAiAssistantRead) || !aiHas(permission.PermFlowTaskLogRead) {
		t.Fatal("ai_reader must include assistant read + task_log read")
	}
	if aiHas(permission.PermAiAssistantChat) || aiHas(permission.PermFlowSecretRead) || aiHas(permission.PermFlowPipelineRun) {
		t.Fatal("ai_reader must not include chat / secret / run")
	}
}
