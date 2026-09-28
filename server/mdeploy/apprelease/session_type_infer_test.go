package apprelease

import "testing"

func TestResolveOpenSessionType_SingleDefaultsDirect(t *testing.T) {
	got, err := ResolveOpenSessionType("", OpenSessionArchive{ReleaseShape: "single", Platform: "k8s"})
	if err != nil || got != "direct" {
		t.Fatalf("got %q err=%v", got, err)
	}
}

func TestResolveOpenSessionType_MultiSlotSilentDirectForbidden(t *testing.T) {
	_, err := ResolveOpenSessionType("", OpenSessionArchive{ReleaseShape: "multi_slot"})
	if err == nil {
		t.Fatal("empty session_type on multi_slot must not become direct")
	}
	if _, err := ResolveOpenSessionType("direct", OpenSessionArchive{ReleaseShape: "multi_slot", IntendedSessionType: "canary"}); err == nil {
		t.Fatal("direct must not match canary archive")
	}
}

func TestResolveOpenSessionType_MultiSlotIntended(t *testing.T) {
	got, err := ResolveOpenSessionType("", OpenSessionArchive{ReleaseShape: "multi_slot", IntendedSessionType: "canary"})
	if err != nil || got != "canary" {
		t.Fatalf("got %q err=%v", got, err)
	}
	got, err = ResolveOpenSessionType("canary", OpenSessionArchive{ReleaseShape: "multi_slot", IntendedSessionType: "canary"})
	if err != nil || got != "canary" {
		t.Fatalf("explicit canary: %q err=%v", got, err)
	}
}

func TestResolveOpenSessionType_BlueGreen(t *testing.T) {
	got, err := ResolveOpenSessionType("", OpenSessionArchive{ReleaseShape: "blue_green"})
	if err != nil || got != "blue_green" {
		t.Fatalf("got %q err=%v", got, err)
	}
}

func TestResolveOpenSessionType_VMSequentialRequired(t *testing.T) {
	_, err := ResolveOpenSessionType("", OpenSessionArchive{ReleaseShape: "single", Platform: "vm", Kind: "instance_group"})
	if err == nil {
		t.Fatal("VM sequential must not default to direct")
	}
	got, err := ResolveOpenSessionType("sequential", OpenSessionArchive{ReleaseShape: "single", Platform: "vm", Kind: "instance_group"})
	if err != nil || got != "sequential" {
		t.Fatalf("got %q err=%v", got, err)
	}
}

func TestResolveOpenSessionType_NoCanaryOnSingle(t *testing.T) {
	_, err := ResolveOpenSessionType("canary", OpenSessionArchive{ReleaseShape: "single", Platform: "k8s"})
	if err == nil {
		t.Fatal("single must not accept canary")
	}
}
