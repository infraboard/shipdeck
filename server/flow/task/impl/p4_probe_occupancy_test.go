package impl

import (
	"context"
	"testing"

	"github.com/infraboard/shipdeck/server/flow/agent/presence"
	"github.com/infraboard/shipdeck/server/flow/task"
)

// p4SeedProbeAgent 建一个**集群 agent 形状**的在线 session ✓（有 namespace、**env 为空** ✓）。
//
// 为什么 env 必须为空（与生产一致 ✓，勿"补"成 dev ✗）：集群 agent 服务**一整个集群** ✓，
// 没有唯一环境归属 ✓（`OPEN_ITEMS.md` **A28** ✓）；正因 `env == ”`，`presence.luaPut`
// **不会**把它 SADD 进 `agent:idx:<ns>:<env>` ✗ ⇒ 它只能被"钉 agent"的任务调度到 ✓
// （探测任务恒带 `ScheduleAgent` ✓）。这条用例同时钉住"未入索引也不影响占槽计算" ✓。
func p4SeedProbeAgent(t *testing.T, ctx context.Context, agentID string, maxRunning int) presence.Presence {
	t.Helper()
	pres := presence.GetService()
	if _, err := pres.Put(ctx, &presence.Session{
		AgentID:    agentID,
		Namespace:  "system",
		Env:        "",
		NodeID:     "node-1",
		MaxRunning: maxRunning,
		Features:   "k8s",
		ProtoVer:   2,
		Indexed:    true,
	}); err != nil {
		t.Fatal(err)
	}
	return pres
}

// TestClusterProbeTaskKeepsOccupancyBalanced 集群内探测任务**不得泄漏占槽** ✓（P0 回归 ✓）。
//
// 真实故障（2026-10-07 ✓）：`clusterproxy.Probe` 一度直调**内层** `agent.Service.RunTask` ✗
// ⇒ 任务落库停在「等待处理」✗ ⇒ 结果回来时 `releaseOccupancy(prev=等待处理)` 直接返回 ✗
// ⇒ Redis 占槽**只增不减** ✗ ⇒ 第 4 次探测起恒被 `SCHEDULE_OCCUPANCY_FULL` 拒 ✗
// ⇒ 切流只能拿到"无法判定"被拒 ✗（且只能人工 `repair_occupancy` ✗）。
//
// 本用例钉住两个不变式（缺任一条都会泄漏 ✓）：
//  1. 下发后**必须落库为占槽态** ✓（= 走平台入口 `task.Service.RunTask` ⇒ `MarkScheduling` ✓）；
//  2. 结果回来**必须归还占槽** ✓。
func TestClusterProbeTaskKeepsOccupancyBalanced(t *testing.T) {
	ctx, svc := p0Ctx(t)
	stub := p1UseAgent(t, nil)
	stub.echoRunTask = true
	pres := p4SeedProbeAgent(t, ctx, "ag-probe", 4)

	// 模拟 `occupySpecified` 的占槽（探测任务恒带 ScheduleAgent ✓ ⇒ 走这条路 ✓）
	if _, err := pres.TryIncrRunning(ctx, "ag-probe"); err != nil {
		t.Fatal(err)
	}

	tk := task.NewTask(task.NewTaskSpec())
	tk.Name = "probe"
	tk.Namespace = "system"
	tk.ScheduleAgent = "ag-probe"
	tk.AgentLable = map[string]string{"env_name": ""}
	tk.InitEmbeddedFields()

	dispatched, err := svc.RunTask(ctx, tk)
	if err != nil {
		t.Fatal(err)
	}
	if dispatched == nil || dispatched.Id == "" {
		t.Fatal("RunTask 必须返回已下发的任务")
	}

	got := p0Load(t, ctx, tk.Id)
	if !got.Status.OccupiesSlot() {
		t.Fatalf("下发后任务必须落库为**占槽态**（否则结果回来不还槽 ✗），got %q", got.Status)
	}

	if err := svc.UpdateTaskStatus(ctx, &task.UpdateTaskStatusRequest{
		DescribeTaskRequest: *task.NewDescribeTaskRequest(tk.Id),
		TaskStatus:          task.TaskStatus{Status: task.STATUS_SUCCESS, Message: "probe reachable"},
	}); err != nil {
		t.Fatal(err)
	}
	n, err := pres.Running(ctx, "ag-probe")
	if err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatalf("探测任务完成必须归还占槽：running=%d（泄漏 ⇒ 第 4 次探测被 SCHEDULE_OCCUPANCY_FULL 拒 ✗）", n)
	}
}
