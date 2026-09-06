package blueprint

import (
	"context"
	"testing"

	"github.com/infraboard/shipdeck/server/flow/pipeline"
)

func TestSyncEntityStageStateFromRun_MainManual(t *testing.T) {
	p := &pipeline.PipelineTask{
		Id: "r1",
		RunPipelineRequest: &pipeline.RunPipelineRequest{
			Labels: map[string]string{
				LabelBlueprintPlanKey:  "pay@dev",
				LabelBlueprintEntity:   "pay",
				LabelBlueprintStage:    "dev",
				LabelBlueprintPlanRole: PlanRoleMain,
			},
		},
		PipelineTaskStatus: &pipeline.PipelineTaskStatus{Status: pipeline.STATUS_SUCCESS},
	}
	states, ok := SyncEntityStageStateFromRun(nil, p, "bp-1", true)
	if !ok || len(states) != 1 {
		t.Fatalf("ok=%v len=%d", ok, len(states))
	}
	if states[0].Status != EntityStageAwaitingConfirm {
		t.Fatalf("status=%s", states[0].Status)
	}
	if states[0].BlueprintID != "bp-1" {
		t.Fatalf("blueprint_id=%s", states[0].BlueprintID)
	}
}

func TestSyncEntityStageStateFromRun_Admission(t *testing.T) {
	p := &pipeline.PipelineTask{
		Id: "a1",
		RunPipelineRequest: &pipeline.RunPipelineRequest{
			Labels: map[string]string{
				LabelBlueprintPlanKey:  "pay@prod-admission",
				LabelBlueprintEntity:   "pay",
				LabelBlueprintStage:    "prod",
				LabelBlueprintPlanRole: PlanRoleAdmission,
			},
		},
		PipelineTaskStatus: &pipeline.PipelineTaskStatus{Status: pipeline.STATUS_SUCCESS},
	}
	states, ok := SyncEntityStageStateFromRun(nil, p, "bp-1", true)
	if !ok || states[0].AdmissionStatus != AdmissionPassed {
		t.Fatalf("ok=%v adm=%s", ok, states[0].AdmissionStatus)
	}
}

func TestApplyBlueprintImmutability_KeepsStarted(t *testing.T) {
	old := []*pipeline.RunPipelineRequest{
		{TemplateId: "tpl-1", Labels: map[string]string{
			LabelBlueprintPlanKey: "pay@dev", LabelBlueprintEntity: "pay", LabelBlueprintStage: "dev",
		}},
	}
	next := []*pipeline.RunPipelineRequest{} // 试图删掉已开始
	started := map[string]struct{}{"pay@dev": {}}
	out, err := ApplyBlueprintImmutability(old, next, started, DefaultMultiAppContract())
	if err != nil {
		t.Fatal(err)
	}
	if len(out) != 1 || PlanKeyFromRunRequest(out[0]) != "pay@dev" {
		t.Fatalf("%+v", out)
	}
}

func TestNotifyPipelineTerminal_Handler(t *testing.T) {
	var got string
	RegisterPipelineTerminalHandler(func(ctx context.Context, ev PipelineTerminalEvent) error {
		got = ev.BlueprintID
		return nil
	})
	t.Cleanup(func() { RegisterPipelineTerminalHandler(nil) })

	NotifyPipelineTerminal(context.TODO(), &pipeline.PipelineTask{
		Id:             "p1",
		RefBlueprintId: "bp-9",
		PipelineTaskStatus: &pipeline.PipelineTaskStatus{
			Status: pipeline.STATUS_SUCCESS,
		},
	})
	if got != "bp-9" {
		t.Fatalf("got=%q", got)
	}
}
