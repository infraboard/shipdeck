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
	assertPackScope(role.ROLE_AI_KNOWLEDGE_WRITER, permission.SCOPE_NAMESPACE)
	assertPackScope(role.ROLE_AI_DEV_DEFINER, permission.SCOPE_NAMESPACE)
	assertPackScope(role.ROLE_AI_DEV_RUNNER, permission.SCOPE_NAMESPACE)
	assertPackScope(role.ROLE_AI_TESTER, permission.SCOPE_NAMESPACE)
	assertPackScope(role.ROLE_AI_OPS, permission.SCOPE_NAMESPACE)
	assertPackScope(role.ROLE_AI_DEBUG, permission.SCOPE_NAMESPACE)

	packHas := func(roleName, code string) bool {
		for _, c := range packs[roleName] {
			if c == code {
				return true
			}
		}
		return false
	}
	if !packHas(role.ROLE_AI_KNOWLEDGE_WRITER, permission.PermAiKnowledgeManage) {
		t.Fatal("ai_knowledge_writer must include knowledge manage")
	}
	if packHas(role.ROLE_AI_DEV_DEFINER, permission.PermFlowPipelineRun) {
		t.Fatal("ai_dev_definer must not include pipeline run")
	}
	if !packHas(role.ROLE_AI_DEV_RUNNER, permission.PermFlowPipelineRun) {
		t.Fatal("ai_dev_runner must include pipeline run")
	}
	if !packHas(role.ROLE_AI_TESTER, permission.PermFlowPipelineRun) {
		t.Fatal("ai_tester must include pipeline run")
	}
	if packHas(role.ROLE_AI_TESTER, permission.PermMdeployReleaseWrite) ||
		packHas(role.ROLE_AI_TESTER, permission.PermAiAssistantChat) {
		t.Fatal("ai_tester must not include release write / chat")
	}
	if !packHas(role.ROLE_AI_OPS, permission.PermMdeployReleaseWrite) ||
		!packHas(role.ROLE_AI_OPS, permission.PermMdeployTrafficWrite) {
		t.Fatal("ai_ops must include release/traffic write")
	}
	if packHas(role.ROLE_AI_OPS, permission.PermFlowSecretRead) ||
		packHas(role.ROLE_AI_OPS, permission.PermMcenterServiceAccountManage) ||
		packHas(role.ROLE_AI_OPS, permission.PermAiAssistantChat) {
		t.Fatal("ai_ops must not include secret / SA manage / chat")
	}
	if !packHas(role.ROLE_AI_DEBUG, permission.PermMdeployReleaseWrite) ||
		!packHas(role.ROLE_AI_DEBUG, permission.PermFlowPipelineRun) ||
		!packHas(role.ROLE_AI_DEBUG, permission.PermFlowPipelineManage) {
		t.Fatal("ai_debug must include CI+CD write/run")
	}
	if packHas(role.ROLE_AI_DEBUG, permission.PermCmdbEnvRead) ||
		packHas(role.ROLE_AI_DEBUG, permission.PermFlowSecretRead) ||
		packHas(role.ROLE_AI_DEBUG, permission.PermMcenterServiceAccountManage) ||
		packHas(role.ROLE_AI_DEBUG, permission.PermAiAssistantChat) {
		t.Fatal("ai_debug pack must not include cmdb/secret/SA/chat")
	}
	for _, rn := range []string{
		role.ROLE_AI_KNOWLEDGE_WRITER, role.ROLE_AI_DEV_DEFINER, role.ROLE_AI_DEV_RUNNER,
		role.ROLE_AI_TESTER, role.ROLE_AI_OPS, role.ROLE_AI_DEBUG,
	} {
		if packHas(rn, permission.PermFlowSecretRead) || packHas(rn, permission.PermFlowSecretManage) {
			t.Fatalf("%s must not include secret", rn)
		}
	}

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
		!has(permission.PermMcenterServiceAccountManage) ||
		!has(permission.PermAiResourceManage) {
		t.Fatal("ns_admin must include governance perms")
	}
	if has(permission.PermMdeployDeployWrite) || has(permission.PermMdeployReleaseWrite) ||
		has(permission.PermAiBaselineManage) {
		t.Fatal("ns_admin must not include deploy/release write or platform baseline manage")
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
	if aiHas(permission.PermAiAssistantChat) || aiHas(permission.PermFlowSecretRead) || aiHas(permission.PermFlowPipelineRun) ||
		aiHas(permission.PermAiResourceManage) || aiHas(permission.PermAiBaselineManage) {
		t.Fatal("ai_reader must not include chat / secret / run / resource manage / baseline manage")
	}
}
