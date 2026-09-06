package pipeline

import (
	"testing"

	"github.com/infraboard/shipdeck/server/flow/task"
)

func TestNeedsJobHydrate(t *testing.T) {
	if !NeedsJobHydrate(&task.Task{TaskSpec: task.TaskSpec{Name: "build", RefJobName: "j1"}}) {
		t.Fatal("no runner_spec should hydrate")
	}
	ready := &task.Task{TaskSpec: task.TaskSpec{
		Name:       string(task.RUNNER_TYPE_DOCKER_RUNNER),
		RefJobName: "j1",
		RunnerSpec: map[string]string{"docker_runner_spec": "{}"},
	}}
	if NeedsJobHydrate(ready) {
		t.Fatal("materialized runner should not hydrate")
	}
	nodeNamed := &task.Task{TaskSpec: task.TaskSpec{
		Name:       "build",
		NodeName:   "build",
		RefJobName: "j1",
		RunnerSpec: map[string]string{"docker_runner_spec": "{}"},
	}}
	if !NeedsJobHydrate(nodeNamed) {
		t.Fatal("DAG name with ref_job should hydrate")
	}
}
