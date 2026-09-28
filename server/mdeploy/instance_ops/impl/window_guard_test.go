package impl

import (
	"testing"

	instanceops "github.com/infraboard/shipdeck/server/mdeploy/instance_ops"
)

func TestApplyChangeWindowGuard(t *testing.T) {
	items := []instanceops.ActionItem{
		{Action: instanceops.ActionRestart},
		{Action: instanceops.ActionStop},
		{Action: instanceops.ActionScale},
		{Action: instanceops.ActionRelease},
		{Action: instanceops.ActionDelete, Disabled: false},
	}
	got := applyChangeWindowGuard(items, true, "当前处于封网时段，禁止调整运行态")
	if !got[0].Disabled || got[0].Reason == "" {
		t.Fatalf("restart %+v", got[0])
	}
	if !got[1].Disabled {
		t.Fatalf("stop %+v", got[1])
	}
	if !got[2].Disabled {
		t.Fatalf("scale %+v", got[2])
	}
	if got[3].Disabled {
		t.Fatal("release should stay enabled")
	}
	if got[4].Disabled {
		t.Fatal("delete should stay enabled")
	}

	already := []instanceops.ActionItem{
		{Action: instanceops.ActionScale, Disabled: true, Reason: "有进行中发布会话"},
	}
	kept := applyChangeWindowGuard(already, true, "封网")
	if kept[0].Reason != "有进行中发布会话" {
		t.Fatalf("should keep existing reason, got %q", kept[0].Reason)
	}

	open := applyChangeWindowGuard([]instanceops.ActionItem{{Action: instanceops.ActionScale}}, false, "封网")
	if open[0].Disabled {
		t.Fatal("open window should not disable scale")
	}
}

func TestIsWindowGuardedAction(t *testing.T) {
	if !isWindowGuardedAction(instanceops.ActionScale) || !isWindowGuardedAction(instanceops.ActionRestart) || !isWindowGuardedAction(instanceops.ActionStop) {
		t.Fatal("scale/restart/stop should be guarded")
	}
	if isWindowGuardedAction(instanceops.ActionRelease) || isWindowGuardedAction(instanceops.ActionExec) {
		t.Fatal("release/exec should not be window-guarded")
	}
}
