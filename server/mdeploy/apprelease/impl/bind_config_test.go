package impl

import (
	"testing"

	"github.com/infraboard/shipdeck/server/mdeploy/apprelease"
)

func TestMemberConfigReleaseNo(t *testing.T) {
	t.Parallel()
	no := uint64(12)
	rel := &apprelease.ApplicationRelease{
		Members: []apprelease.ReleaseMember{
			{ServiceId: "shop-web", ConfigReleaseNo: &no},
		},
	}
	got := memberConfigReleaseNo(rel, "shop-web")
	if got == nil || *got != 12 {
		t.Fatalf("got %#v", got)
	}
	if memberConfigReleaseNo(rel, "other") != nil {
		t.Fatal("expected nil for other service")
	}
}
