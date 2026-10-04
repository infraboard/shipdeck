package impl

import (
	"testing"

	releasesession "github.com/infraboard/shipdeck/server/mdeploy/release_session"
)

func TestNeedsAbortTrafficRestore(t *testing.T) {
	t.Parallel()
	if needsAbortTrafficRestore(nil) {
		t.Fatal("nil session")
	}
	direct := &releasesession.ReleaseSession{
		CreateReleaseSessionSpec: releasesession.CreateReleaseSessionSpec{
			SessionType: releasesession.SESSION_DIRECT,
		},
	}
	if needsAbortTrafficRestore(direct) {
		t.Fatal("direct should skip")
	}
	grayOnly := &releasesession.ReleaseSession{
		CreateReleaseSessionSpec: releasesession.CreateReleaseSessionSpec{
			SessionType:  releasesession.SESSION_GRAY,
			ReleasePhase: "gray",
		},
		Progress: releasesession.SessionProgress{AdmitStatus: "effective"},
	}
	if needsAbortTrafficRestore(grayOnly) {
		t.Fatal("gray without cutover should skip")
	}
	grayCut := &releasesession.ReleaseSession{
		CreateReleaseSessionSpec: releasesession.CreateReleaseSessionSpec{
			SessionType: releasesession.SESSION_GRAY,
		},
		Progress: releasesession.SessionProgress{
			GrayVerified: true,
			CanaryWeight: 50,
			TrafficOpIds: []string{"op-1"},
		},
	}
	if !needsAbortTrafficRestore(grayCut) {
		t.Fatal("gray cutover with weight must restore")
	}
	canary := &releasesession.ReleaseSession{
		CreateReleaseSessionSpec: releasesession.CreateReleaseSessionSpec{
			SessionType: releasesession.SESSION_CANARY,
		},
	}
	if !needsAbortTrafficRestore(canary) {
		t.Fatal("canary must restore")
	}
	bgSwitched := &releasesession.ReleaseSession{
		CreateReleaseSessionSpec: releasesession.CreateReleaseSessionSpec{
			SessionType: releasesession.SESSION_BLUE_GREEN,
		},
		Progress: releasesession.SessionProgress{
			BaselinePrimarySlotRole: "blue",
			ActiveSlotRole:          "green",
		},
	}
	if !needsAbortTrafficRestore(bgSwitched) {
		t.Fatal("blue_green switched must restore")
	}
}
