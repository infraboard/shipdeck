package client_test

import (
	"github.com/infraboard/shipdeck/agent/client"
	"github.com/infraboard/shipdeck/agent/tasks"
	"testing"
)

var (
	// 初始化一个 AgentClient 对象
	c = client.NewAgentClient("http://127.0.0.1:8848")
)

func TestAgentClient_RunTask(t *testing.T) {
	// 创建一个任务请求
	req := tasks.NewRunTaskRequest("task-01", "task_debug")
	req.SetInputParams("PARAM_1", "PARAM_1_VALUE")
	req.SetInputParams("PARAM_2", "PARAM_2_VALUE")
	result, err := c.RunTask(t.Context(), req)
	if err != nil {
		t.Fatalf("failed to run task: %v", err)
	}
	t.Log(result.ToJson())
}

func TestAgentClient_GetTaskResult(t *testing.T) {
	// 获取任务执行结果
	result, err := c.GetTaskResult(t.Context(), "task-01")
	if err != nil {
		t.Fatalf("failed to get task result: %v", err)
	}
	t.Log(result.ToJson())
}

func TestAgentClient_GetTaskLog(t *testing.T) {
	log, err := c.GetTaskLog(t.Context(), "task-01")
	if err != nil {
		t.Fatalf("failed to get task log: %v", err)
	}
	t.Log(log)
}
