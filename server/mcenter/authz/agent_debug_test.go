package authz

import (
	"testing"

	"github.com/infraboard/shipdeck/server/mcenter/permission"
	"github.com/infraboard/shipdeck/server/mcenter/role"
)

func TestAPIKeyDebugOpensRoute(t *testing.T) {
	t.Cleanup(SetAgentDebugEnabledForTest(true))
	eff := &EffectiveAuthz{Roles: []string{role.ROLE_AI_DEBUG}}
	if !APIKeyDebugOpensRoute(eff, "mdeploy.release:write") {
		t.Fatal("debug should open CD write")
	}
	if APIKeyDebugOpensRoute(eff, permission.PermAiAssistantChat) {
		t.Fatal("debug must not open hard-ban chat")
	}
	if APIKeyDebugOpensRoute(&EffectiveAuthz{Roles: []string{role.ROLE_AI_OPS}}, "mdeploy.release:write") {
		t.Fatal("L3 must not get debug surface")
	}
}

func TestAPIKeyDebugOpensRoute_ConfigOff(t *testing.T) {
	t.Cleanup(SetAgentDebugEnabledForTest(false))
	eff := &EffectiveAuthz{Roles: []string{role.ROLE_AI_DEBUG}}
	if APIKeyDebugOpensRoute(eff, "mdeploy.release:write") {
		t.Fatal("config off must not open debug surface")
	}
	if HasAgentDebug(eff) {
		t.Fatal("config off: leftover ai_debug must be inert")
	}
}

func TestApplyAgentDebugExtras(t *testing.T) {
	t.Cleanup(SetAgentDebugEnabledForTest(true))
	eff := &EffectiveAuthz{
		Roles:       []string{role.ROLE_AI_DEBUG},
		Permissions: []string{"mdeploy.release:write"},
	}
	applyAgentDebugExtras(eff)
	if !HasPermission(eff.Permissions, permission.PermCmdbEnvRead) ||
		!HasPermission(eff.Permissions, permission.PermCmdbFacilityRead) {
		t.Fatalf("extras missing: %v", eff.Permissions)
	}
}

func TestApplyAgentDebugExtras_ConfigOff(t *testing.T) {
	t.Cleanup(SetAgentDebugEnabledForTest(false))
	eff := &EffectiveAuthz{
		Roles:       []string{role.ROLE_AI_DEBUG},
		Permissions: []string{"mdeploy.release:write"},
	}
	applyAgentDebugExtras(eff)
	if HasPermission(eff.Permissions, permission.PermCmdbEnvRead) {
		t.Fatal("config off must not inject cmdb extras")
	}
}
