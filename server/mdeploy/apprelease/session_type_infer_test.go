package apprelease

import "testing"

func TestResolveOpenSessionType_SingleDefaultsDirect(t *testing.T) {
	got, err := ResolveOpenSessionType("", OpenSessionArchive{ReleaseShape: "single", Platform: "k8s"}, "")
	if err != nil || got != "direct" {
		t.Fatalf("got %q err=%v", got, err)
	}
}

func TestResolveOpenSessionType_MultiSlotDefaultsSlotRollout(t *testing.T) {
	// 双槽不再留空等进正式再选：默认「灰度」(slot_rollout)。
	got, err := ResolveOpenSessionType("", OpenSessionArchive{ReleaseShape: "multi_slot"}, "")
	if err != nil || got != "slot_rollout" {
		t.Fatalf("empty multi_slot must default slot_rollout, got %q err=%v", got, err)
	}
	if _, err := ResolveOpenSessionType("direct", OpenSessionArchive{ReleaseShape: "multi_slot", IntendedSessionType: "canary"}, ""); err == nil {
		t.Fatal("direct must not match canary archive")
	}
}

func TestResolveOpenSessionType_MultiSlotDefaultRegardlessOfEnv(t *testing.T) {
	got, err := ResolveOpenSessionType("", OpenSessionArchive{ReleaseShape: "multi_slot"}, "test")
	if err != nil || got != "slot_rollout" {
		t.Fatalf("non-prod multi_slot → slot_rollout, got %q err=%v", got, err)
	}
	got, err = ResolveOpenSessionType("", OpenSessionArchive{ReleaseShape: "multi_slot", IntendedSessionType: "gray"}, "dev")
	if err != nil || got != "slot_rollout" {
		t.Fatalf("intended gray → slot_rollout, got %q err=%v", got, err)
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
	got, err = ResolveOpenSessionType("slot_rollout", OpenSessionArchive{ReleaseShape: "multi_slot"}, "")
	if err != nil || got != "slot_rollout" {
		t.Fatalf("explicit slot_rollout: %q err=%v", got, err)
	}
}

func TestResolveOpenSessionType_MultiSlotUserChoice(t *testing.T) {
	// 档案没声明时默认灰度，但用户显式选金丝雀也允许。
	got, err := ResolveOpenSessionType("canary", OpenSessionArchive{ReleaseShape: "multi_slot", IntendedSessionType: "gray"}, "prod")
	if err != nil || got != "canary" {
		t.Fatalf("user-picked canary on intended-gray archive: got %q err=%v", got, err)
	}
	got, err = ResolveOpenSessionType("", OpenSessionArchive{ReleaseShape: "multi_slot", IntendedSessionType: "gray"}, "prod")
	if err != nil || got != "slot_rollout" {
		t.Fatalf("intended gray defaults slot_rollout: got %q err=%v", got, err)
	}
	// 旧的阶段灰度 gray 不是正式方式，仍拒绝。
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

// 正式方式在开会话时就按正式槽档案定型：能 1:1 推断的必须推出来，不留给 "进正式再选"。
func TestInferFormalSessionType(t *testing.T) {
	cases := []struct {
		name    string
		arch    OpenSessionArchive
		envType string
		want    string
		ok      bool
	}{
		{"single", OpenSessionArchive{ReleaseShape: "single", Platform: "k8s"}, "prod", "direct", true},
		{"stable-rollout", OpenSessionArchive{ReleaseShape: "blue_green"}, "prod", "blue_green", true},
		{"multi-slot-canary", OpenSessionArchive{ReleaseShape: "multi_slot", IntendedSessionType: "canary"}, "prod", "canary", true},
		{"pre-release-slot", OpenSessionArchive{ReleaseShape: "pre_release"}, "prod", "direct", true},
		// 双槽档案未声明放量方式：默认「灰度」(slot_rollout)，开会话即定型。
		{"multi-slot-empty-prod", OpenSessionArchive{ReleaseShape: "multi_slot"}, "prod", "slot_rollout", true},
		{"multi-slot-gray-prod", OpenSessionArchive{ReleaseShape: "multi_slot", IntendedSessionType: "gray"}, "prod", "slot_rollout", true},
		{"multi-slot-empty-test", OpenSessionArchive{ReleaseShape: "multi_slot"}, "test", "slot_rollout", true},
		// 灰度档案（stage gray）本身不是正式方式：生产上不替用户猜。
		{"gray-shape-prod", OpenSessionArchive{ReleaseShape: "gray"}, "prod", "", false},
	}
	for _, tc := range cases {
		got, ok := InferFormalSessionType(tc.arch, tc.envType)
		if ok != tc.ok || got != tc.want {
			t.Fatalf("%s: got (%q,%v) want (%q,%v)", tc.name, got, ok, tc.want, tc.ok)
		}
	}
}
