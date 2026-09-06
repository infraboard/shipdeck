package watch_test

import (
	"testing"

	"github.com/infraboard/shipdeck/server/flow/pipeline"
	"github.com/infraboard/shipdeck/server/flow/pipeline/watch"
	"github.com/infraboard/shipdeck/server/flow/task"
)

func TestHubNotifySubscriber(t *testing.T) {
	hub := watch.GetHub()
	ch := hub.Subscribe("pipe-1")
	defer hub.Unsubscribe("pipe-1", ch)

	hub.Notify("pipe-1")
	select {
	case <-ch:
	default:
		t.Fatal("expected notify")
	}
}

func TestFingerprintChangesOnTaskStatus(t *testing.T) {
	p := &pipeline.PipelineTask{
		PipelineTaskStatus: &pipeline.PipelineTaskStatus{Status: pipeline.STATUS_RUNNING},
		RunPipelineRequest: &pipeline.RunPipelineRequest{
			Tasks: []*task.Task{
				{TaskSpec: task.TaskSpec{Id: "t1", Name: "a"}, TaskStatus: task.TaskStatus{Status: task.STATUS_RUNNING}},
			},
		},
	}
	fp1 := watch.Fingerprint(p)
	p.Tasks[0].Status = task.STATUS_SUCCESS
	fp2 := watch.Fingerprint(p)
	if fp1 == fp2 {
		t.Fatal("fingerprint should change when task status changes")
	}
}
