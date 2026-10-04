package apprelease

import (
	"strings"
	"testing"
)

func TestResolvePreEntryServiceID(t *testing.T) {
	members := []ReleaseMember{
		{ServiceId: "worker", Role: "normal"},
		{ServiceId: "api", Role: "normal"},
		{ServiceId: "web", Role: "entry"},
	}
	if got := ResolvePreEntryServiceID(members, map[string]bool{"api": true, "web": true}); got != "web" {
		t.Fatalf("entry role got %q", got)
	}
	noRole := []ReleaseMember{{ServiceId: "worker"}, {ServiceId: "api"}, {ServiceId: "web"}}
	if got := ResolvePreEntryServiceID(noRole, map[string]bool{"api": true, "web": true}); got != "api" {
		t.Fatalf("first http got %q", got)
	}
}

func TestFormatMissingPreMembers(t *testing.T) {
	got := FormatMissingPreMembers([]string{"api", "order"})
	if !strings.Contains(got, "api") || !strings.Contains(got, "order") {
		t.Fatalf("got %q", got)
	}
}
