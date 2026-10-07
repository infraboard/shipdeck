package clusterproxy

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// 设计守门人（纪律第 1 条：一职责一入口 ✓）—— 集群内任务下发**只能**走平台任务入口。
//
// 为什么必须有这条断言（真实故障 ✓，2026-10-07 会话 6 端到端验收踩到 ✗）：
// Probe 一度直接调**内层** `agent.Service.RunTask` ✗ ⇒ 绕过平台入口 `task.Service.RunTask`
// ⇒ ① `MarkScheduling()` 不被调用 ⇒ `CheckpointDispatch` 把任务落成「等待处理」✗
//    ② 结果回来时 `releaseOccupancy(prev=等待处理)` 判「本来就不占槽」⇒ 直接返回 ✗
//    ③ ⇒ Redis `agent:running:` **只增不减** ✗ ⇒ 第 4 次探测起恒被
//       `SCHEDULE_OCCUPANCY_FULL` 拒 ✗（实测 15:29:55 / 15:31:26 两次 ✗）
//    ⇒ 上层只能拿到「无法判定」⇒ 切流被拒 ✗，且**只能人工 repair_occupancy** ✗。
//
// 该断言的形态：全仓 `server/**` 里，只有平台任务入口本体（`flow/task/impl/task.go`）
// 可以出现 `agent.GetService().RunTask(` ✓；其余任何文件出现即为"第二入口" ✗。
const taskEntryFile = "server/flow/task/impl/task.go"

var (
	innerRunTaskCallRe = regexp.MustCompile(`agent\.GetService\(\)\.RunTask\(`)
	entryRunTaskCallRe = regexp.MustCompile(`task\.GetService\(\)\.RunTask\(`)
)

func repoRootForGuard(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatalf("从 %s 向上找不到 go.mod", dir)
		}
		dir = parent
	}
}

// TestTaskDispatchOnlyThroughTaskServiceEntry 任何"直调内层"的新写法都会让它红 ✓。
func TestTaskDispatchOnlyThroughTaskServiceEntry(t *testing.T) {
	root := repoRootForGuard(t)
	var offenders []string
	err := filepath.WalkDir(filepath.Join(root, "server"), func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			// 依赖/构建产物不参与（本仓无 vendor，留作防御 ✓）
			if d.Name() == "vendor" || d.Name() == "node_modules" {
				return fs.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		// 去掉所有空白 ⇒ 换行/缩进的写法差异不会绕过断言 ✓
		flat := strings.Join(strings.Fields(string(raw)), "")
		if !innerRunTaskCallRe.MatchString(flat) {
			return nil
		}
		rel, rerr := filepath.Rel(root, path)
		if rerr != nil {
			rel = path
		}
		rel = filepath.ToSlash(rel)
		if rel != taskEntryFile {
			offenders = append(offenders, rel)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(offenders) > 0 {
		t.Fatalf("集群内任务下发必须走平台入口 `task.GetService().RunTask`（否则状态不推进 ⇒ 占槽不还 ⇒ 探测被 SCHEDULE_OCCUPANCY_FULL 拒 ✗）；"+
			"以下文件绕过了入口（只允许 %s）: %v", taskEntryFile, offenders)
	}
}

// TestProbeDispatchUsesTaskServiceEntry 钉住本包自己的下发点 ✓（与上面全仓断言互补 ✓）。
func TestProbeDispatchUsesTaskServiceEntry(t *testing.T) {
	raw, err := os.ReadFile("agent_executor.go")
	if err != nil {
		t.Fatal(err)
	}
	flat := strings.Join(strings.Fields(string(raw)), "")
	if !entryRunTaskCallRe.MatchString(flat) {
		t.Fatal("Probe 必须经平台任务入口 `task.GetService().RunTask` 下发（唯一入口 ✓）")
	}
	if innerRunTaskCallRe.MatchString(flat) {
		t.Fatal("Probe 不得直调内层 `agent.GetService().RunTask`（会绕过状态推进 ⇒ 占槽泄漏 ✗）")
	}
}
