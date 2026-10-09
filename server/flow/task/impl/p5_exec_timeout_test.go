package impl

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/infraboard/shipdeck/server/flow/agent"
	"github.com/infraboard/shipdeck/server/flow/task"

	"github.com/infraboard/mcube/v2/ioc/config/datasource"
)

// p5ConfirmedOccupying 造一个**线上真实形状**的占槽任务 ✓：
// `scheduled_confirmed = true`（Confirm 只写确认位 ✓，**不写 start_at** ✓）、`start_at = NULL`
// —— 即"Agent 已执行、Result 帧在平台侧写库失败"后的残留 ✓（事故 A37 ✓）。
func p5ConfirmedOccupying(t *testing.T, ctx context.Context, status task.STATUS, agentID string, timeoutSecond int64, scheduledAgo time.Duration) *task.Task {
	t.Helper()
	tk := p0Occupying(t, ctx, status, agentID)
	tk.TimeoutSecond = timeoutSecond
	tk.ScheduledConfirmTTL = task.DefaultScheduledConfirmTTL
	past := time.Now().Add(-scheduledAgo)
	tk.ScheduledAt = &past
	tk.SetScheduledConfirmed(true)
	tk.StartAt = nil
	if err := datasource.DBFromCtx(ctx).Save(tk).Error; err != nil {
		t.Fatal(err)
	}
	return tk
}

// TestOccupancyDeadlineBasis 纯函数用例 ✓：基准按 start_at ⇒ scheduled_at ⇒ update_at ✓；
// 退化基准叠加确认窗口宽限 ✓（避免"刚下发还没开始"被误判超时 ✗）。
func TestOccupancyDeadlineBasis(t *testing.T) {
	now := time.Now()
	start := now.Add(-time.Minute)
	scheduled := now.Add(-2 * time.Minute)
	updated := now.Add(-3 * time.Minute)

	mk := func(timeout int64, ttl int64, start, scheduled, update *time.Time) *task.Task {
		out := &task.Task{}
		out.TaskSpec.TimeoutSecond = timeout
		out.StartAt = start
		out.ScheduledAt = scheduled
		out.UpdateAt = update
		out.ScheduledConfirmTTL = ttl
		return out
	}
	qStamp := now.Add(-10 * time.Minute) // MarkCapacityWait 打下的**入队戳** ✓（不是开始执行 ✗）
	cases := []struct {
		name   string
		in     *task.Task
		wantOK bool
		want   time.Time
	}{
		{
			name:   "start_at 更晚则用 start_at",
			in:     mk(10, 15, &start, &scheduled, nil),
			wantOK: true, want: start.Add(10 * time.Second),
		},
		{
			name:   "scheduled_at 更晚则用 scheduled_at（入队戳不得当基准）",
			in:     mk(10, 15, &qStamp, &start, nil),
			wantOK: true, want: start.Add(10 * time.Second),
		},
		{
			name:   "只有 scheduled_at",
			in:     mk(10, 15, nil, &scheduled, nil),
			wantOK: true, want: scheduled.Add(10 * time.Second),
		},
		{
			name:   "只有 start_at",
			in:     mk(10, 15, &start, nil, nil),
			wantOK: true, want: start.Add(10 * time.Second),
		},
		{
			name:   "退化到 update_at 时才加确认窗口宽限",
			in:     mk(5, 15, nil, nil, &updated),
			wantOK: true, want: updated.Add(20 * time.Second),
		},
		{
			name:   "确认窗口缺失取默认",
			in:     mk(10, 0, nil, nil, &updated),
			wantOK: true, want: updated.Add(time.Duration(10+task.DefaultScheduledConfirmTTL) * time.Second),
		},
		{
			name:   "无时间基准不判定",
			in:     mk(10, 15, nil, nil, nil),
			wantOK: false,
		},
		{
			name:   "不超时的任务不判定",
			in:     mk(0, 15, &start, nil, nil),
			wantOK: false,
		},
		{name: "nil 任务不判定", in: nil, wantOK: false},
	}
	for _, tc := range cases {
		got, ok := occupancyDeadline(tc.in)
		if ok != tc.wantOK {
			t.Fatalf("%s: ok=%v want %v", tc.name, ok, tc.wantOK)
		}
		if ok && !got.Equal(tc.want) {
			t.Fatalf("%s: got %s want %s", tc.name, got, tc.want)
		}
	}
}

// TestExecutionTimeoutReclaimsConfirmedWithoutResult 复现并钉死 A37 的永久占槽 ✗ ⇒ 兜底回收 ✓：
// 已确认 + 运行中 + start_at 为空 + 早已过 timeout_second ⇒ 必须出终态并释放槽位 ✓。
func TestExecutionTimeoutReclaimsConfirmedWithoutResult(t *testing.T) {
	ctx, svc := p0Ctx(t)
	tk := p5ConfirmedOccupying(t, ctx, task.STATUS_RUNNING, "ag-a37", 10, time.Minute)

	n, err := svc.CheckExecutionTimeout(ctx)
	if err != nil || n < 1 {
		t.Fatalf("n=%d err=%v", n, err)
	}
	got := p0Load(t, ctx, tk.Id)
	if got.Status != task.STATUS_FAILED {
		t.Fatalf("want failed, got %s", got.Status)
	}
	if got.FailCode() != agent.CodeTaskExecTimeout {
		t.Fatalf("code=%s", got.FailCode())
	}
	if got.Status.OccupiesSlot() {
		t.Fatal("必须离开占槽态（否则 Agent 槽位永久泄漏）")
	}
	raw := got.StatusExtras[task.StatusExtraDispatchTrace]
	if !strings.Contains(raw, `"hop":"reclaim"`) || !strings.Contains(raw, agent.CodeTaskExecTimeout) {
		t.Fatalf("want reclaim hop + %s, got %s", agent.CodeTaskExecTimeout, raw)
	}
}

// TestExecutionTimeoutCoversDispatchedNoStart 已下发（同样 start_at 为空）也要被兜底覆盖 ✓，
// 否则"确认后但未附着"仍是黑洞 ✗。
func TestExecutionTimeoutCoversDispatchedNoStart(t *testing.T) {
	ctx, svc := p0Ctx(t)
	tk := p5ConfirmedOccupying(t, ctx, task.STATUS_DISPATCHED, "ag-a37", 10, time.Minute)

	if _, err := svc.CheckExecutionTimeout(ctx); err != nil {
		t.Fatal(err)
	}
	if got := p0Load(t, ctx, tk.Id); got.Status != task.STATUS_FAILED {
		t.Fatalf("want failed, got %s", got.Status)
	}
}

// TestExecutionTimeoutKeepsFreshTask 正常执行中的长任务不得被误杀 ✗（真实清单里 timeout_second 可达数十分钟 ✓）。
func TestExecutionTimeoutKeepsFreshTask(t *testing.T) {
	ctx, svc := p0Ctx(t)
	tk := p5ConfirmedOccupying(t, ctx, task.STATUS_RUNNING, "ag-live", 1800, time.Second)

	if _, err := svc.CheckExecutionTimeout(ctx); err != nil {
		t.Fatal(err)
	}
	if got := p0Load(t, ctx, tk.Id); got.Status != task.STATUS_RUNNING {
		t.Fatalf("fresh task must stay running, got %s", got.Status)
	}
}

// TestExecutionTimeoutSkipsUnconfirmed 未确认的任务归 CheckScheduleTimeout（CONFIRM_TIMEOUT ✓），
// 两条看门狗职责不重叠 ✓（一处实现一个职责 ✓）。
func TestExecutionTimeoutSkipsUnconfirmed(t *testing.T) {
	ctx, svc := p0Ctx(t)
	tk := p0Occupying(t, ctx, task.STATUS_DISPATCHED, "ag-nc")
	tk.TimeoutSecond = 10
	if err := datasource.DBFromCtx(ctx).Save(tk).Error; err != nil {
		t.Fatal(err)
	}

	if _, err := svc.CheckExecutionTimeout(ctx); err != nil {
		t.Fatal(err)
	}
	if got := p0Load(t, ctx, tk.Id); got.Status != task.STATUS_DISPATCHED {
		t.Fatalf("unconfirmed must be left to CheckScheduleTimeout, got %s", got.Status)
	}
}
