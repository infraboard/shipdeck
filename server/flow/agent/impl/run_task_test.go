package impl_test

import (
	dockerrunner "github.com/infraboard/shipdeck/agent/tasks/docker_runner"
	"github.com/infraboard/shipdeck/server/flow/task"
	"testing"
)

func TestRunTask(t *testing.T) {
	request := task.NewTask(task.NewTaskSpec())
	request.Name = dockerrunner.TASK_NAME
	request.Description = "test docker runner task"
	request.RunnerSpec = map[string]string{
		"docker_runner_spec": `{"image":"ghcr.io/ghcr-library/busybox:latest","container_command":"ls /"}`,
	}
	request.InputParams = map[string]string{
		"PARAM_1": "PARAM_1_VALUE",
		"PARAM_2": "PARAM_2_VALUE",
	}
	task, err := svc.RunTask(t.Context(), request)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("run task success: %s", task.Id)
}
