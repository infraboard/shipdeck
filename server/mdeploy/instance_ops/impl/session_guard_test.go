package impl

import (
	"testing"

	instanceops "github.com/infraboard/shipdeck/server/mdeploy/instance_ops"
)

func TestDisableScaleDuringActiveSession(t *testing.T) {
	items := []instanceops.ActionItem{
		{Action: instanceops.ActionRestart},
		{Action: instanceops.ActionScale},
	}
	got := disableScaleDuringActiveSession(items, true)
	if got[0].Disabled {
		t.Fatal("restart should stay enabled")
	}
	if !got[1].Disabled || got[1].Reason == "" {
		t.Fatalf("scale %+v", got[1])
	}
	unchanged := disableScaleDuringActiveSession([]instanceops.ActionItem{{Action: instanceops.ActionScale}}, false)
	if unchanged[0].Disabled {
		t.Fatal("inactive session should not disable scale")
	}
}
