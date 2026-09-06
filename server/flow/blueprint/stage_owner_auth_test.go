package blueprint

import (
	"context"
	"testing"
)

func TestAuthorizeStageAction_OwnerAndAdmin(t *testing.T) {
	rec := &Blueprint{
		Creator: "creator@x.com",
		BlueprintSpec: BlueprintSpec{
			InputParams: map[string]any{
				"dev_owner":  "dev@x.com,dev2@x.com",
				"test_owner": "test@x.com",
			},
		},
	}
	c := DefaultMultiAppContract()

	if err := AuthorizeStageAction(rec, c, StageDev, StageActionPatchEnv, ActorFromFields("dev2@x.com", false, nil)); err != nil {
		t.Fatalf("co-owner: %v", err)
	}
	if err := AuthorizeStageAction(rec, c, StageDev, StageActionPatchEnv, ActorFromFields("test@x.com", false, nil)); err == nil {
		t.Fatal("test owner should not patch dev")
	}
	if err := AuthorizeStageAction(rec, c, StageDev, StageActionPatchEnv, ActorFromFields("creator@x.com", false, nil)); err != nil {
		t.Fatalf("creator: %v", err)
	}
	if err := AuthorizeStageAction(rec, c, StageDev, StageActionRevokeRollback, ActorFromFields("dev@x.com", false, nil)); err == nil {
		t.Fatal("non-admin revoke should fail")
	}
	if err := AuthorizeStageAction(rec, c, StageDev, StageActionRevokeRollback, ActorFromFields("x", true, nil)); err != nil {
		t.Fatalf("admin revoke: %v", err)
	}
}

func TestValidateStageOwnerAssignments(t *testing.T) {
	c := DefaultMultiAppContract()
	err := ValidateStageOwnerAssignments(context.Background(), "default", c, map[string]any{
		"dev_owner": " ",
	}, nil)
	if err == nil {
		t.Fatal("empty email should fail")
	}
	err = ValidateStageOwnerAssignments(context.Background(), "default", c, map[string]any{
		"dev_owner": "a@x.com",
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
}

func TestApplyRollbackToEntityStatesFull(t *testing.T) {
	states := []*EntityStageState{
		{Entity: "pay", Stage: StageDev, Status: EntityStagePassed, Generation: 1},
		{Entity: "pay", Stage: StageTest, Status: EntityStagePassed, Generation: 1},
	}
	stages := []string{StageDev, StageTest, StageProd}
	out := ApplyRollbackToEntityStatesFull(states, "bp1", "default", stages, StageTest, StageDev, "rb1", []string{"pay"}, ResetModeKeep, false)
	by := indexEntityStageStates(out)
	if by["pay@dev"].Status != EntityStageNeedsReverify {
		t.Fatalf("dev status=%s", by["pay@dev"].Status)
	}
	if by["pay@test"].Status != EntityStageRolledBack {
		t.Fatalf("test status=%s", by["pay@test"].Status)
	}
	if by["pay@dev"].Generation != 2 {
		t.Fatalf("generation=%d", by["pay@dev"].Generation)
	}
}
