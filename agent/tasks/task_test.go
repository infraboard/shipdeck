package tasks_test

import (
	"github.com/infraboard/shipdeck/agent/tasks"
	debugtask "github.com/infraboard/shipdeck/agent/tasks/debug_task"
	dockerrunner "github.com/infraboard/shipdeck/agent/tasks/docker_runner"
	"github.com/infraboard/shipdeck/agent/test"
	"testing"
)

// Task的日志独立处理
func TestDebugTaskRunner(t *testing.T) {
	req := tasks.NewRunTaskRequest("task-05", debugtask.TASK_NAME)
	req.SetInputParams("PARAM_1", "PARAM_1_VALUE")
	req.SetInputParams("PARAM_2", "PARAM_2_VALUE")
	req.SetSharedDir("pipeline_task_01")

	taskResp, err := tasks.RunTask(t.Context(), req)
	if err != nil {
		t.Fatalf("failed to run task: %v", err)
	}
	t.Log(taskResp)
}

func TestDockerRunner(t *testing.T) {
	req := tasks.NewRunTaskRequest("task-08", dockerrunner.TASK_NAME)
	req.SetRunnerSpec("docker_runner_spec", `{"image":"ghcr.io/ghcr-library/busybox:latest","container_command":"ls /"}`)
	req.SetInputParams("PARAM_1", "PARAM_1_VALUE")
	req.SetInputParams("PARAM_2", "PARAM_2_VALUE")
	req.SetSharedDir("pipeline_task_01")

	taskResp, err := tasks.RunTask(t.Context(), req)
	if err != nil {
		t.Fatalf("failed to run task: %v", err)
	}
	t.Log(taskResp)
}

func init() {
	test.Setup()
}
