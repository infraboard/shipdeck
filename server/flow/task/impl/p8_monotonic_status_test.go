package impl

import (
	"context"
	"testing"
	"time"

	"github.com/infraboard/shipdeck/server/flow/task"
)

// p8StatusWrite 直击 burst 的真实写路径 ✓：结果回写、下发落库都经此函数 ✓
// （`persistRunTask` 与 `UpdateTaskStatus` 的地基 ✓），
// 也就是"状态机单调"这条规则的**唯一收口点** ✓。
func p8StatusWrite(t *testing.T, ctx context.Context, id string, status task.STATUS) {
	t.Helper()
	st := task.TaskStatus{Status: status}
	if status.IsComplete() {
		now := time.Now()
		st.EndAt = &now
	}
	if err := persistTaskUpdateMergingExtras(ctx, id, &task.TaskUpdate{TaskStatus: &st}); err != nil {
		t.Fatal(err)
	}
}

// TestStatusWriteIsMonotonic 复现并钉死 A37 最后一段真因 ✓（2026-10-07 burst 实测）：
//
//	下发落库（`已下发`）与结果回写（`成功`）由不同 goroutine 并发写同一行 ✓；
//	`http_call` 这类 2ms 级任务会让**结果先落地** ✓，
//	旧实现下随后无守卫的下发写把 `成功` 覆盖回 `已下发` ✗，
//	紧跟着带守卫的 Confirm 看到 `已下发` 就"合法"推进为 `运行中` ⇒ 任务被复活并永久占槽 ✗
//	（表现就是「任务结果回写缺失」+ 队列锁死 ✗）。
//
// 规则：**非终态写入不得覆盖终态** ⇒ 真实乱序（成功 → 已下发 → 运行中）必须停在 `成功` ✓。
func TestStatusWriteIsMonotonic(t *testing.T) {
	ctx, svc := p0Ctx(t)
	tk := p0Occupying(t, ctx, task.STATUS_RUNNING, "ag-monotonic")

	// 1) 结果先落地（Agent 回帧快于平台下发落库）
	p8StatusWrite(t, ctx, tk.Id, task.STATUS_SUCCESS)

	// 2) 迟到的下发落库：不得覆盖终态
	p8StatusWrite(t, ctx, tk.Id, task.STATUS_DISPATCHED)
	if got := p7Status(t, ctx, tk.Id); got != task.STATUS_SUCCESS {
		t.Fatalf("迟到的下发落库覆盖了终态：got %s, want %s", got, task.STATUS_SUCCESS)
	}

	// 3) 迟到的 Confirm：同样不得把终态推进成 `运行中`
	if err := svc.ConfirmSchedule(ctx, tk.Id, "ag-monotonic"); err != nil {
		t.Fatal(err)
	}
	if got := p7Status(t, ctx, tk.Id); got != task.STATUS_SUCCESS {
		t.Fatalf("迟到的 Confirm 复活了终态：got %s, want %s", got, task.STATUS_SUCCESS)
	}
}

// TestStatusWriteStillAppliesOnActiveTask 守卫不能误伤正常路径 ✓：
// 任务仍在占槽态时，下发/确认写入必须照常落地 ✓（否则迁移期会卡在 `调度中` ✗）。
func TestStatusWriteStillAppliesOnActiveTask(t *testing.T) {
	ctx, svc := p0Ctx(t)
	tk := p0Occupying(t, ctx, task.STATUS_SCHEDULING, "ag-active")

	p8StatusWrite(t, ctx, tk.Id, task.STATUS_DISPATCHED)
	if got := p7Status(t, ctx, tk.Id); got != task.STATUS_DISPATCHED {
		t.Fatalf("占槽态下正常下发写入被误伤：got %s, want %s", got, task.STATUS_DISPATCHED)
	}

	if err := svc.ConfirmSchedule(ctx, tk.Id, "ag-active"); err != nil {
		t.Fatal(err)
	}
	if got := p7Status(t, ctx, tk.Id); got != task.STATUS_RUNNING {
		t.Fatalf("确认后应进入运行中：got %s", got)
	}
}

// TestStatusWriteTerminalKeepsEndAt 终态落地后，迟到的非终态写入既不覆盖状态也不丢终态字段 ✓。
func TestStatusWriteTerminalKeepsEndAt(t *testing.T) {
	ctx, _ := p0Ctx(t)
	tk := p0Occupying(t, ctx, task.STATUS_RUNNING, "ag-terminal")

	p8StatusWrite(t, ctx, tk.Id, task.STATUS_FAILED)
	p8StatusWrite(t, ctx, tk.Id, task.STATUS_RUNNING)

	got := p0Load(t, ctx, tk.Id)
	if got.Status != task.STATUS_FAILED {
		t.Fatalf("got %s, want %s", got.Status, task.STATUS_FAILED)
	}
	if got.EndAt == nil {
		t.Fatal("终态写入后 end_at 必须保留（不得被迟到写入清空）")
	}
}
