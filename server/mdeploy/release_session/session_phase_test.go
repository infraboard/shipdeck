package releasesession

import (
	"testing"
	"time"
)

func TestAddProcessEventDedupesByKey(t *testing.T) {
	var progress SessionProgress
	at := time.Date(2026, 10, 1, 19, 0, 0, 0, time.UTC)
	if !progress.AddProcessEvent("ack_verify:gray", "确认验证 · 灰度白名单验证", "灰度白名单验证已通过", at) {
		t.Fatal("first event should be recorded")
	}
	if progress.AddProcessEvent("ack_verify:gray", "确认验证 · 灰度白名单验证", "再次", at) {
		t.Fatal("same key should not be recorded twice")
	}
	if len(progress.ProcessEvents) != 1 || progress.ProcessEvents[0].Detail != "灰度白名单验证已通过" {
		t.Fatalf("events %+v", progress.ProcessEvents)
	}
}

func TestNextRequiredPhase(t *testing.T) {
	phases := []string{"pre", "gray", "formal"}
	if got := NextRequiredPhase(phases, "pre"); got != "gray" {
		t.Fatalf("pre -> %s", got)
	}
	if got := NextRequiredPhase(phases, "gray"); got != "formal" {
		t.Fatalf("gray -> %s", got)
	}
	if got := NextRequiredPhase(phases, "formal"); got != "" {
		t.Fatalf("formal -> %q", got)
	}
	if got := NextRequiredPhase([]string{"formal"}, "formal"); got != "" {
		t.Fatalf("only formal -> %q", got)
	}
}

func TestContinueAfterPhase(t *testing.T) {
	phases := []string{"pre", "gray", "formal"}
	if got := ContinueAfterPhase(phases, "gray"); got != "formal" {
		t.Fatalf("listed gray -> %s", got)
	}
	if got := ContinueAfterPhase(phases, "formal"); got != "" {
		t.Fatalf("formal must be able to close, got %q", got)
	}
	if got := ContinueAfterPhase(nil, "gray"); got != "formal" {
		t.Fatalf("gray without a phase list -> %s", got)
	}
	if got := ContinueAfterPhase(nil, "pre"); got != "formal" {
		t.Fatalf("pre without a phase list -> %s", got)
	}
	if got := ContinueAfterPhase(nil, "formal"); got != "" {
		t.Fatalf("formal without a phase list must close, got %q", got)
	}
	if got := ContinueAfterPhase([]string{"formal"}, "gray"); got != "formal" {
		t.Fatalf("gray missing from the list -> %s", got)
	}
}

func TestPreSlotReady(t *testing.T) {
	if !PreSlotReady(true, "", "art-1") {
		t.Fatal("session success is enough")
	}
	if !PreSlotReady(false, "art-1", "art-1") {
		t.Fatal("slot already on target")
	}
	if PreSlotReady(false, "old", "art-1") || PreSlotReady(false, "", "") {
		t.Fatal("empty or different artifact is not ready")
	}
}

func TestSessionScopeIDs(t *testing.T) {
	unit, lane := SessionScopeIDs(SESSION_DIRECT, "pre-unit", "serving-lane")
	if unit != "pre-unit" || lane != "" {
		t.Fatalf("pre/direct got unit=%q lane=%q", unit, lane)
	}
	unit, lane = SessionScopeIDs(SESSION_SEQUENTIAL, "host-1", "lane-x")
	if unit != "host-1" || lane != "" {
		t.Fatalf("sequential got unit=%q lane=%q", unit, lane)
	}
	unit, lane = SessionScopeIDs(SESSION_CANARY, "pre-unit", "serving-lane")
	if unit != "" || lane != "serving-lane" {
		t.Fatalf("canary got unit=%q lane=%q", unit, lane)
	}
	unit, lane = SessionScopeIDs(SESSION_GRAY, "gray-unit", "serving-lane")
	if unit != "" || lane != "serving-lane" {
		t.Fatalf("gray got unit=%q lane=%q", unit, lane)
	}
	unit, lane = SessionScopeIDs(SESSION_BLUE_GREEN, "u", "bg-lane")
	if unit != "" || lane != "bg-lane" {
		t.Fatalf("blue_green got unit=%q lane=%q", unit, lane)
	}
}

func TestPhaseSessionType(t *testing.T) {
	if got := PhaseSessionType("pre", "canary"); got != SESSION_DIRECT {
		t.Fatalf("pre %s", got)
	}
	if got := PhaseSessionType("gray", "canary"); got != SESSION_GRAY {
		t.Fatalf("gray %s", got)
	}
	if got := PhaseSessionType("formal", "canary"); got != SESSION_CANARY {
		t.Fatalf("formal %s", got)
	}
	if got := PhaseSessionType("formal", ""); got != SESSION_DIRECT {
		t.Fatalf("formal empty %s", got)
	}
	if FormalModeChosen("") || FormalModeChosen("gray") {
		t.Fatal("empty and gray are not a chosen formal mode")
	}
	if !FormalModeChosen("canary") {
		t.Fatal("canary is a formal mode")
	}
}

func TestRejectStandaloneGray(t *testing.T) {
	if err := RejectStandaloneGray(SESSION_GRAY, ""); err == nil {
		t.Fatal("standalone gray must be rejected")
	}
	if err := RejectStandaloneGray(SESSION_GRAY, "formal"); err == nil {
		t.Fatal("gray is not a formal mode")
	}
	if err := RejectStandaloneGray(SESSION_GRAY, "gray"); err != nil {
		t.Fatal(err)
	}
	if err := RejectStandaloneGray(SESSION_CANARY, ""); err != nil {
		t.Fatal(err)
	}
}
