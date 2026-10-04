package apprelease

import "testing"

func TestResolveOpenSessionType_SingleDefaultsDirect(t *testing.T) {
	got, err := ResolveOpenSessionType("", OpenSessionArchive{ReleaseShape: "single", Platform: "k8s"}, "")
	if err != nil || got != "direct" {
		t.Fatalf("got %q err=%v", got, err)
	}
}

func TestResolveOpenSessionType_MultiSlotSilentDirectForbiddenWithoutEnv(t *testing.T) {
	_, err := ResolveOpenSessionType("", OpenSessionArchive{ReleaseShape: "multi_slot"}, "")
	if err == nil {
		t.Fatal("empty multi_slot without env must be ambiguous")
	}
	if _, err := ResolveOpenSessionType("direct", OpenSessionArchive{ReleaseShape: "multi_slot", IntendedSessionType: "canary"}, ""); err == nil {
		t.Fatal("direct must not match canary archive")
	}
}

func TestResolveOpenSessionType_MultiSlotAmbiguousNonProdDefaultsDirect(t *testing.T) {
	got, err := ResolveOpenSessionType("", OpenSessionArchive{ReleaseShape: "multi_slot"}, "test")
	if err != nil || got != "direct" {
		t.Fatalf("non-prod ambiguous → direct, got %q err=%v", got, err)
	}
	got, err = ResolveOpenSessionType("", OpenSessionArchive{ReleaseShape: "multi_slot", IntendedSessionType: "gray"}, "dev")
	if err != nil || got != "direct" {
		t.Fatalf("intended gray non-prod → direct, got %q err=%v", got, err)
	}
}

func TestResolveOpenSessionType_MultiSlotIntended(t *testing.T) {
	got, err := ResolveOpenSessionType("", OpenSessionArchive{ReleaseShape: "multi_slot", IntendedSessionType: "canary"}, "test")
	if err != nil || got != "canary" {
		t.Fatalf("got %q err=%v", got, err)
	}
	got, err = ResolveOpenSessionType("canary", OpenSessionArchive{ReleaseShape: "multi_slot", IntendedSessionType: "canary"}, "")
	if err != nil || got != "canary" {
		t.Fatalf("explicit canary: %q err=%v", got, err)
	}
}

func TestResolveOpenSessionType_MultiSlotIntendedGrayNoSilentCanary(t *testing.T) {
	_, err := ResolveOpenSessionType("", OpenSessionArchive{ReleaseShape: "multi_slot", IntendedSessionType: "gray"}, "prod")
	if err == nil {
		t.Fatal("prod + intended gray must not silently become canary")
	}
	got, err := ResolveOpenSessionType("canary", OpenSessionArchive{ReleaseShape: "multi_slot", IntendedSessionType: "gray"}, "prod")
	if err != nil || got != "canary" {
		t.Fatalf("user-picked canary on intended-gray archive: got %q err=%v", got, err)
	}
	if _, err := ResolveOpenSessionType("gray", OpenSessionArchive{ReleaseShape: "multi_slot", IntendedSessionType: "gray"}, "prod"); err == nil {
		t.Fatal("formal request gray must be rejected here")
	}
}

func TestResolveOpenSessionType_ShapeGrayAmbiguous(t *testing.T) {
	_, err := ResolveOpenSessionType("", OpenSessionArchive{ReleaseShape: "gray"}, "prod")
	if err == nil {
		t.Fatal("prod shape gray formal must be ambiguous")
	}
	got, err := ResolveOpenSessionType("", OpenSessionArchive{ReleaseShape: "gray"}, "test")
	if err != nil || got != "direct" {
		t.Fatalf("non-prod shape gray → direct, got %q err=%v", got, err)
	}
	got, err = ResolveOpenSessionType("direct", OpenSessionArchive{ReleaseShape: "gray"}, "prod")
	if err != nil || got != "direct" {
		t.Fatalf("explicit direct on gray shape: %q err=%v", got, err)
	}
}

func TestResolveOpenSessionType_BlueGreen(t *testing.T) {
	got, err := ResolveOpenSessionType("", OpenSessionArchive{ReleaseShape: "blue_green"}, "")
	if err != nil || got != "blue_green" {
		t.Fatalf("got %q err=%v", got, err)
	}
}

func TestResolveOpenSessionType_VMSequentialRequired(t *testing.T) {
	_, err := ResolveOpenSessionType("", OpenSessionArchive{ReleaseShape: "single", Platform: "vm", Kind: "instance_group"}, "test")
	if err == nil {
		t.Fatal("VM sequential must not default to direct")
	}
	got, err := ResolveOpenSessionType("sequential", OpenSessionArchive{ReleaseShape: "single", Platform: "vm", Kind: "instance_group"}, "")
	if err != nil || got != "sequential" {
		t.Fatalf("got %q err=%v", got, err)
	}
}

func TestResolveOpenSessionType_NoCanaryOnSingle(t *testing.T) {
	_, err := ResolveOpenSessionType("canary", OpenSessionArchive{ReleaseShape: "single", Platform: "k8s"}, "")
	if err == nil {
		t.Fatal("single must not accept canary")
	}
}
