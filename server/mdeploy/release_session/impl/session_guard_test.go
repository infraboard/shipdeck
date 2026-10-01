package impl

import (
	"testing"

	releasesession "github.com/infraboard/shipdeck/server/mdeploy/release_session"
)

func TestSessionInGrayRequiresPhase(t *testing.T) {
	gray := &releasesession.ReleaseSession{}
	gray.ReleasePhase = "gray"
	if !sessionInGray(gray) {
		t.Fatal("gray phase should accept a whitelist")
	}
	formal := &releasesession.ReleaseSession{}
	formal.ReleasePhase = "formal"
	formal.SessionType = releasesession.SESSION_GRAY
	if sessionInGray(formal) {
		t.Fatal("formal phase must not accept a whitelist")
	}
	pre := &releasesession.ReleaseSession{}
	pre.ReleasePhase = "pre"
	if sessionInGray(pre) {
		t.Fatal("pre phase must not accept a whitelist")
	}
}

func TestAssertNoActiveSessionOnServiceScope_SkipsWhenLaneOrUnitSet(t *testing.T) {
	i := &ReleaseSessionServiceImpl{}
	err := i.assertNoActiveSessionOnServiceScope(
		t.Context(),
		"ns",
		"svc",
		"env",
		releasesession.SESSION_DIRECT,
		"lane-a",
		"",
	)
	if err != nil {
		t.Fatalf("expected nil when lane set, got %v", err)
	}
	err = i.assertNoActiveSessionOnServiceScope(
		t.Context(),
		"ns",
		"svc",
		"env",
		releasesession.SESSION_DIRECT,
		"",
		"unit-1",
	)
	if err != nil {
		t.Fatalf("expected nil when unit set, got %v", err)
	}
}

func TestAssertNoActiveSessionOnServiceScope_SkipsNonDirect(t *testing.T) {
	i := &ReleaseSessionServiceImpl{}
	err := i.assertNoActiveSessionOnServiceScope(
		t.Context(),
		"ns",
		"svc",
		"env",
		releasesession.SESSION_BLUE_GREEN,
		"",
		"",
	)
	if err != nil {
		t.Fatalf("expected nil for non-direct, got %v", err)
	}
}
