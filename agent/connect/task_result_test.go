package connect

import (
	"testing"

	"github.com/infraboard/shipdeck/agent/script"
)

// 回归守卫（真实故障 ✓）：**手写结果**（不经过 script.RunScript ⇒ Metadata 为空）也必须能关联回任务 ✓。
//
// 故障现象：probe_runner 探通（err==nil）⇒ 不走补全分支 ✗ ⇒ 上报结果无 task_id ✗
// ⇒ 平台 `agent/handlers/task.go` 记「任务结果缺少 task_id，无法更新状态」并丢弃 ✗
// ⇒ 任务恒"等待处理" ✗ ⇒ clusterproxy.WaitTaskResult 超时 ⇒ 集群内地址恒判"无法判定" ✗。
func TestEnsureResultTaskIDFillsMissingTaskID(t *testing.T) {
	// 模拟 probe 成功路径：只填了 Command/ExitCode，没有任何 Metadata ✓
	res := &script.ExecutionResult{Command: "probe tcp x.y:80", ExitCode: 0, Success: true}
	if got := res.GetTaskId(); got != "" {
		t.Fatalf("前置不成立：手写结果本应没有 task_id，got %q", got)
	}

	ensureResultTaskID(res, "task-123")

	if got := res.GetTaskId(); got != "task-123" {
		t.Fatalf("补全后应能关联回任务，got %q", got)
	}
	if res.Metadata == nil || res.Metadata.RefTask != "task-123" {
		t.Fatalf("RefTask 也应回填（平台两条取值路径都要可用），got %+v", res.Metadata)
	}
}

// 幂等 + 不覆盖：runner 已按约定带上 task_id / 其它 tags 时必须原样保留 ✓（本函数只做"缺则补" ✓）。
func TestEnsureResultTaskIDKeepsExisting(t *testing.T) {
	res := &script.ExecutionResult{
		Metadata: &script.CommandMetadata{
			Tags:    map[string]string{"task_id": "runner-task", "namespace": "system"},
			RefTask: "runner-ref",
		},
	}

	ensureResultTaskID(res, "seam-task")

	if got := res.Metadata.Tags["task_id"]; got != "runner-task" {
		t.Fatalf("已有 task_id 不应被覆盖，got %q", got)
	}
	if got := res.Metadata.RefTask; got != "runner-ref" {
		t.Fatalf("已有 RefTask 不应被覆盖，got %q", got)
	}
	if got := res.Metadata.Tags["namespace"]; got != "system" {
		t.Fatalf("其它 tags 必须保留，got %q", got)
	}
	// 再补一次仍不改值 ⇒ 幂等 ✓
	ensureResultTaskID(res, "seam-task")
	if got := res.Metadata.Tags["task_id"]; got != "runner-task" {
		t.Fatalf("重复调用应幂等，got %q", got)
	}
}

// 边界：nil 结果 / 空 taskID 不得 panic（发送点仍可能拿到空 Id ✓）。
func TestEnsureResultTaskIDEdgeCases(t *testing.T) {
	ensureResultTaskID(nil, "task-123") // 不应 panic

	res := &script.ExecutionResult{}
	ensureResultTaskID(res, "   ")
	if res.Metadata != nil {
		t.Fatalf("空 taskID 不应造出 Metadata，got %+v", res.Metadata)
	}
}
