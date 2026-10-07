// 这一包是**对着活的 Agent** 跑的联调用例 ✓（不是单测 ✓）：
// 每个用例都要求某个地址上真的起着一个 agent（默认 `http://127.0.0.1:8848` ✓），
// 且依赖**已存在的**任务 Id / 结果文件 ✓（`TestAgentClient_GetTaskResult`、`GetTaskLog` 都读 task-01 的产物 ✓）。
//
// 所以这里跟仓库既有做法一致（见 `server/client/client_test.go` ✓ 与 `server/flow/agent/impl/impl_test.go` ✓）：
// 没有明确指定目标地址就**整体跳过** ✓ —— 否则 `make test` 会因为"本机没起 agent"长期染红 ✗，
// 真实缺陷会淹在噪声里 ✗（真实教训 ✓，见 OPEN_ITEMS D4③/D8 ✓）。
//
// 用法（需要联调时）：
//
//	SHIPDECK_TEST_AGENT_URL=http://127.0.0.1:8848 go test ./agent/client/ -count=1
package client_test

import (
	"os"
	"strings"
	"testing"

	"github.com/infraboard/shipdeck/agent/client"
	"github.com/infraboard/shipdeck/agent/tasks"
	debugtask "github.com/infraboard/shipdeck/agent/tasks/debug_task"
)

var c *client.AgentClient

func TestMain(m *testing.M) {
	base := strings.TrimSpace(os.Getenv("SHIPDECK_TEST_AGENT_URL"))
	if base == "" {
		os.Exit(0)
	}
	c = client.NewAgentClient(base)
	os.Exit(m.Run())
}

func TestAgentClient_RunTask(t *testing.T) {
	// + 创建一个任务请求
	// 用**注册表里真实存在**的任务名 ✓（此前写死 "task_debug" ✗ —— Debug Runner 实际叫
	// `debug_task` ✓，见 `agent/tasks/debug_task/impl.go` ✓）
	req := tasks.NewRunTaskRequest("task-01", debugtask.TASK_NAME)
	req.SetInputParams("PARAM_1", "PARAM_1_VALUE")
	req.SetInputParams("PARAM_2", "PARAM_2_VALUE")
	result, err := c.RunTask(t.Context(), req)
	if err != nil {
		t.Fatalf("failed to run task: %v", err)
	}
	t.Log(result.ToJson())
}

func TestAgentClient_GetTaskResult(t *testing.T) {
	// + 获取任务执行结果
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
