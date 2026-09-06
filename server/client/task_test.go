package client_test

import (
	dockerrunner "github.com/infraboard/shipdeck/agent/tasks/docker_runner"
	"github.com/infraboard/shipdeck/server/flow/task"
	"fmt"
	"testing"
)

func TestServerClient_RunTask(t *testing.T) {
	// 创建一个任务请求
	req := task.NewTaskSpec()
	req.Name = dockerrunner.TASK_NAME

	req.Description = "test docker runner task"
	req.RunnerSpec = map[string]string{
		"docker_runner_spec": `{"image":"ghcr.io/ghcr-library/busybox:latest","container_command":"ls /"}`,
	}
	req.SetAgentLable("env_name", "local")
	req.SetInputParams("PARAM_1", "PARAM_1_VALUE")
	req.SetInputParams("PARAM_2", "PARAM_2_VALUE")
	result, err := c.RunTask(t.Context(), req)
	if err != nil {
		t.Fatalf("failed to run task: %v", err)
	}
	t.Log(result)
}

func TestServerClient_DescribeTask(t *testing.T) {
	task, err := c.DescribeTask(t.Context(), "fa4a92ff-0c67-452e-a2fc-b4b289536fb1")
	if err != nil {
		t.Fatalf("failed to describe task: %v", err)
	}
	t.Log(task)
}

func TestServerClient_QueryTaskLog(t *testing.T) {
	logs, err := c.QueryTaskLog(t.Context(), "fa4a92ff-0c67-452e-a2fc-b4b289536fb1")
	if err != nil {
		t.Fatalf("failed to query task log: %v", err)
	}
	for _, log := range logs.Items {
		fmt.Print(log)
	}
}
