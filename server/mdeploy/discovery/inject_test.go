package discovery_test

import (
	"testing"

	deployunit "github.com/infraboard/shipdeck/server/mdeploy/deploy_unit"
	"github.com/infraboard/shipdeck/server/mdeploy/discovery"
	releasesession "github.com/infraboard/shipdeck/server/mdeploy/release_session"
)

func TestResolveReleaseTagForUnit_CanarySlotB(t *testing.T) {
	sess := &releasesession.ReleaseSession{
		CreateReleaseSessionSpec: releasesession.CreateReleaseSessionSpec{},
		Status:                   releasesession.SESSION_STATUS_AWAITING_USER,
		Progress:                 releasesession.SessionProgress{ReleaseTag: "rs-test-1"},
	}
	sess.SessionType = releasesession.SESSION_CANARY
	unit := &deployunit.DeployUnit{
		CreateDeployUnitSpec: deployunit.CreateDeployUnitSpec{
			SlotRole: deployunit.SLOT_B,
		},
	}
	if got := discovery.ResolveReleaseTagForUnit(sess, unit); got != "rs-test-1" {
		t.Fatalf("tag=%q", got)
	}
	stable := &deployunit.DeployUnit{
		CreateDeployUnitSpec: deployunit.CreateDeployUnitSpec{SlotRole: deployunit.SLOT_A},
	}
	if got := discovery.ResolveReleaseTagForUnit(sess, stable); got != discovery.StableReleaseTag {
		t.Fatalf("stable tag=%q", got)
	}
}

func TestGenerateReleaseTag(t *testing.T) {
	tag := discovery.GenerateReleaseTag("abcdefgh-1234")
	if tag == "" || tag[:3] != "rs-" {
		t.Fatalf("tag=%q", tag)
	}
}

func TestSessionTypesWithReleaseTag(t *testing.T) {
	if !discovery.SessionTypesWithReleaseTag(releasesession.SESSION_CANARY) {
		t.Fatal("canary should need tag")
	}
	if discovery.SessionTypesWithReleaseTag(releasesession.SESSION_DIRECT) {
		t.Fatal("direct should not")
	}
}
