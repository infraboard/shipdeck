package impl

import (
	"context"
	"testing"
	"time"

	"github.com/infraboard/shipdeck/server/flow/task"

	"github.com/infraboard/mcube/v2/ioc/config/datasource"
)

// p7WithLogDone 造出 A37 真实形状 ✓：**占槽运行中 + 日志流已结束（log_upload_done_at 有值）**、
// 但结果帧还没到 ✓ —— 这正是 Agent 的正常时序窗口（日志结束指令 → 结果帧 ✓）。
func p7WithLogDone(t *testing.T, ctx context.Context, agentID string, logDoneAgo time.Duration) *task.Task {
	t.Helper()
	tk := p0Occupying(t, ctx, task.STATUS_RUNNING, agentID)
	done := time.Now().Add(-logDoneAgo)
	tk.LogUploadDoneAt = &done
	if err := datasource.DBFromCtx(ctx).Save(tk).Error; err != nil {
		t.Fatal(err)
	}
	return tk
}

// p7Status 只取 status 列 ✓。**不要**在这里用 `DescribeTask`/`SELECT *` ✗：
// 测试库是 sqlite（`glebarez/sqlite` ✓），它把 `log_upload_done_at`（模型标注 `datetime(3)` ✓）
// 读成 string ⇒ `SELECT *` 会报 `unsupported Scan ... into type *time.Time` ✗ ——
// 这是**测试驱动**的精度解析限制 ✓（线上 MySQL 走 `parseTime=True` ✓ 无此问题 ✓），
// 故"宽限已过"这条分支由纯函数用例钉死 ✓（见 TestOrphanIsReclaimable ✓），这里只按列取 ✓。
func p7Status(t *testing.T, ctx context.Context, id string) task.STATUS {
	t.Helper()
	var statuses []task.STATUS
	if err := datasource.DBFromCtx(ctx).
		Model(&task.Task{}).Where("id = ?", id).Pluck("status", &statuses).Error; err != nil {
		t.Fatal(err)
	}
	if len(statuses) == 0 {
		t.Fatalf("task %s not found", id)
	}
	return statuses[0]
}

// TestOrphanIsReclaimable 纯函数用例 ✓：**规则的唯一定义**。
// 旧实现只判 `log_upload_done_at IS NOT NULL` ✗ ⇒ "日志刚结束、结果帧还在路上"的必然窗口里
// 会把**活着的任务判死** ✗（20 并发突发下实测约 5% 任务被误判为「任务结果回写缺失」✗，
// 而 Agent 侧 `executed_command` 显示它其实成功执行完了 ✓ —— A37 的"结果丢失"根因 ✓）。
func TestOrphanIsReclaimable(t *testing.T) {
	now := time.Now()
	fresh := now.Add(-time.Second)                           // 日志刚结束：结果帧可能还在回写/重试 ✗
	justInside := now.Add(-orphanReclaimGrace + time.Second) // 差 1s 到期 ✗
	onEdge := now.Add(-orphanReclaimGrace)                   // 正好到期 ✓
	stale := now.Add(-orphanReclaimGrace - time.Minute)      // 早已超期 ✓

	cases := []struct {
		name      string
		logDoneAt *time.Time
		want      bool
	}{
		{"日志未结束不是孤儿", nil, false},
		{"日志刚结束：结果帧还在路上，不得判死", &fresh, false},
		{"差 1s 到期：仍不判死", &justInside, false},
		{"正好到宽限：可以判死", &onEdge, true},
		{"远超宽限：必须判死释放槽位", &stale, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := orphanIsReclaimable(c.logDoneAt, now); got != c.want {
				t.Fatalf("orphanIsReclaimable=%v, want %v", got, c.want)
			}
		})
	}
}

// TestOrphanReclaimKeepsFreshLogDone 集成回归 ✓：SQL 预筛必须**先**把"日志刚结束"的任务挡在外面 ✓。
// 旧实现（无宽限 ✗）在这里就会把运行中的任务改成失败 ✗。
func TestOrphanReclaimKeepsFreshLogDone(t *testing.T) {
	ctx, svc := p0Ctx(t)
	tk := p7WithLogDone(t, ctx, "ag-a37-fresh", time.Second)

	if _, err := svc.ReclaimOrphanRunningTasks(ctx); err != nil {
		t.Fatal(err)
	}
	if got := p7Status(t, ctx, tk.Id); got != task.STATUS_RUNNING {
		t.Fatalf("日志刚结束（结果帧可能还在回写/重试）不得判死，got %s", got)
	}
}

// TestOrphanReclaimIgnoresNoLogDone 日志流还没结束 ⇒ 与"孤儿"无关，看门狗不得误伤 ✗。
func TestOrphanReclaimIgnoresNoLogDone(t *testing.T) {
	ctx, svc := p0Ctx(t)
	tk := p0Occupying(t, ctx, task.STATUS_RUNNING, "ag-a37-nolog")

	if _, err := svc.ReclaimOrphanRunningTasks(ctx); err != nil {
		t.Fatal(err)
	}
	if got := p7Status(t, ctx, tk.Id); got != task.STATUS_RUNNING {
		t.Fatalf("日志未结束不是孤儿，got %s", got)
	}
}
