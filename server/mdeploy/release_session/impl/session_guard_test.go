package impl

import (
	"testing"

	releasesession "github.com/infraboard/shipdeck/server/mdeploy/release_session"
)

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
