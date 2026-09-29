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
	if !has(releasesession.ACTION_DEPLOY_ROLL) {
		t.Fatal("expected deploy.roll")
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
