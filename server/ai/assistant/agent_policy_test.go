package assistant_test

import (
	"testing"

	"github.com/infraboard/shipdeck/server/ai/assistant"
	"github.com/infraboard/shipdeck/server/mcenter/role"
)

func TestValidateAllowedPurposes_RequiresL0(t *testing.T) {
	if err := assistant.ValidateAllowedPurposes([]string{"L3"}); err == nil {
		t.Fatal("must require L0")
	}
	if err := assistant.ValidateAllowedPurposes([]string{"L0", "L1"}); err != nil {
		t.Fatal(err)
	}
	if err := assistant.ValidateAllowedPurposes(nil); err != nil {
		t.Fatal(err)
	}
}

func TestSpaceAgentPolicy_Allows(t *testing.T) {
	open := &assistant.SpaceAgentPolicy{}
	if !open.Allows("L3") {
		t.Fatal("empty = unrestricted")
	}
	ban := &assistant.SpaceAgentPolicy{AllowedPurposes: []string{"L0", "L1", "L2"}}
	if !ban.Allows("L0") || ban.Allows("L3") {
		t.Fatal("L3 should be banned")
	}
}

func TestAssertAgentPurposesAllowed(t *testing.T) {
	pol := &assistant.SpaceAgentPolicy{AllowedPurposes: []string{"L0", "L1"}}
	if err := assistant.AssertAgentPurposesAllowed(pol, []*role.Role{
		{CreateRoleRequest: role.CreateRoleRequest{Name: "ai_reader"}},
	}); err != nil {
		t.Fatal(err)
	}
	if err := assistant.AssertAgentPurposesAllowed(pol, []*role.Role{
		{CreateRoleRequest: role.CreateRoleRequest{Name: "ai_ops"}},
	}); err == nil {
		t.Fatal("L3 must be denied")
	}
	if err := assistant.AssertAgentPurposesAllowed(nil, []*role.Role{
		{CreateRoleRequest: role.CreateRoleRequest{Name: "ai_ops"}},
	}); err != nil {
		t.Fatal("nil policy unrestricted")
	}
}

func TestAdminOnlyPurposeNotInSpacePolicy(t *testing.T) {
	if !assistant.PurposeAdminOnly("Ld") {
		t.Fatal("Ld is admin-only")
	}
	if assistant.PurposeAdminOnly("L3") {
		t.Fatal("L3 is space-grantable")
	}
	if assistant.IsAllPurposes([]string{"L0", "L1", "L2", "L2r", "Lt", "L3", "Lx"}) {
		// allPurposeValues excludes Ld; this list should match
	} else {
		t.Fatal("space-selectable purposes should count as all")
	}
	pol := &assistant.SpaceAgentPolicy{AllowedPurposes: []string{"L0", "L3"}}
	if err := assistant.AssertAgentPurposesAllowed(pol, []*role.Role{
		{CreateRoleRequest: role.CreateRoleRequest{Name: "ai_debug"}},
	}); err != nil {
		t.Fatal("Ld is not space-gated")
	}
}
