package releasesession_test

import (
	"testing"

	releasesession "github.com/infraboard/shipdeck/server/mdeploy/release_session"
)

func TestComputeAvailableActionsBlueGreen(t *testing.T) {
	sess := &releasesession.ReleaseSession{
		Status: releasesession.SESSION_STATUS_AWAITING_USER,
		CreateReleaseSessionSpec: releasesession.CreateReleaseSessionSpec{
			SessionType: releasesession.SESSION_BLUE_GREEN,
		},
	}
	actions := releasesession.ComputeAvailableActions(sess)
	has := func(want releasesession.SESSION_ACTION) bool {
		for _, a := range actions {
			if a == want {
				return true
			}
		}
		return false
	}
	if !has(releasesession.ACTION_SWITCH_TRAFFIC) {
		t.Fatal("expected switch_traffic for blue_green")
	}
	if !has(releasesession.ACTION_SYNC_CAPACITY_WEIGHTS) {
		t.Fatal("expected sync_capacity_weights for blue_green")
	}
	if !has(releasesession.ACTION_DEPLOY_ROLL) {
		t.Fatal("expected deploy.roll")
	}
	if !has(releasesession.ACTION_DEPLOY_SCALE) {
		t.Fatal("expected deploy.scale for blue_green")
	}
	if !has(releasesession.ACTION_SYNC_UNIT_RUNTIME) {
		t.Fatal("expected sync_unit_runtime for blue_green")
	}
	if !has(releasesession.ACTION_SYNC_LIVE) {
		t.Fatal("expected sync_live for blue_green")
	}
}

func TestComputeAvailableActionsSlotRollout(t *testing.T) {
	sess := &releasesession.ReleaseSession{
		Status: releasesession.SESSION_STATUS_AWAITING_USER,
		CreateReleaseSessionSpec: releasesession.CreateReleaseSessionSpec{
			SessionType: releasesession.SESSION_SLOT_ROLLOUT,
		},
	}
	actions := releasesession.ComputeAvailableActions(sess)
	has := func(want releasesession.SESSION_ACTION) bool {
		for _, a := range actions {
			if a == want {
				return true
			}
		}
		return false
	}
	if !has(releasesession.ACTION_PROMOTE_WEIGHT) {
		t.Fatal("灰度（slot_rollout）应提供 promote_weight 放量")
	}
	if !has(releasesession.ACTION_DEPLOY_SCALE) {
		t.Fatal("灰度（slot_rollout）应提供 deploy.scale 收旧槽")
	}
	if has(releasesession.ACTION_SWITCH_TRAFFIC) {
		t.Fatal("灰度（slot_rollout）不靠手动切流，权重即流量")
	}
}

func TestGrayPhaseOffersWhitelistOnlyWhilePhaseIsGray(t *testing.T) {
	has := func(actions []releasesession.SESSION_ACTION, want releasesession.SESSION_ACTION) bool {
		for _, act := range actions {
			if act == want {
				return true
			}
		}
		return false
	}
	gray := &releasesession.ReleaseSession{
		Status: releasesession.SESSION_STATUS_AWAITING_USER,
	}
	gray.ReleasePhase = "gray"
	gray.SessionType = releasesession.SESSION_GRAY
	grayActions := releasesession.ComputeAvailableActions(gray)
	if !has(grayActions, releasesession.ACTION_APPLY_WHITELIST) {
		t.Fatal("gray phase should offer whitelist")
	}
	if has(grayActions, releasesession.ACTION_SWITCH_TRAFFIC) {
		t.Fatal("gray phase must not switch main traffic")
	}
	formal := &releasesession.ReleaseSession{
		Status: releasesession.SESSION_STATUS_AWAITING_USER,
	}
	formal.ReleasePhase = "formal"
	formal.SessionType = releasesession.SESSION_GRAY
	if actions := releasesession.ComputeAvailableActions(formal); len(actions) != 0 {
		t.Fatalf("leftover gray type in formal must not offer actions, got %v", actions)
	}
}

func TestProgramMemberDoesNotOfferGatewayStamp(t *testing.T) {
	sess := &releasesession.ReleaseSession{
		Status: releasesession.SESSION_STATUS_AWAITING_USER,
		CreateReleaseSessionSpec: releasesession.CreateReleaseSessionSpec{
			SessionType: releasesession.SESSION_CANARY,
			LaneId:      "lane-1",
		},
		Progress: releasesession.SessionProgress{
			ReleaseTag:       "rs-1",
			ReleaseProgramId: "program-1",
		},
	}
	for _, act := range releasesession.ComputeAvailableActions(sess) {
		if act == releasesession.ACTION_SYNC_GATEWAY_TAG {
			t.Fatal("program member must not stamp the gateway from the session")
		}
	}
}

func TestRequiresSessionLane(t *testing.T) {
	spec := releasesession.CreateReleaseSessionSpec{
		ServiceId:     "svc",
		EnvironmentId: "env",
		SessionType:   releasesession.SESSION_BLUE_GREEN,
	}
	if err := spec.Validate(); err == nil {
		t.Fatal("expected lane_id required")
	}
}
