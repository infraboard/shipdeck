package connect

import (
	"strings"

	"github.com/infraboard/shipdeck/agent/script"
)

// ensureResultTaskID 保证任务结果**一定能关联回任务** ✓。
//
// 为什么必须在这一处保证（真实故障 ✓，会话 6 端到端验收踩到）：
// 平台侧 `agent/handlers/task.go` 只用 `result.GetTaskId()` 把结果写回任务 ✗ ——
// 该值取自 `Metadata.Tags["task_id"]` / `Metadata.RefTask` ✓；
// 两者都空时平台记录「任务结果缺少 task_id，无法更新状态」并**丢弃结果** ✗
// ⇒ 任务永远停在"等待处理" ✗ ⇒ `clusterproxy.WaitTaskResult` **必然超时** ✗
// ⇒ 集群内地址恒被判"无法判定" ✗（探测/切流全被拒 ✓，见 docs/CLUSTER_AGENT_ARCHITECTURE.md §9 ✓）。
//
// 收口（纪律第 1 条 ✓）：这条不变式此前散在多处 —— `script.RunScript` 从 tags 取 ✓，
// 本文件两个**错误**分支又各补一次 ✓ —— 于是任何**手写结果**的 runner 都会漏 ✗
// （新增的 `probe_runner` 的**成功**路径就漏了 ✗：HTTP/TCP 探通 ⇒ err==nil ⇒ 不走补全分支 ✗）。
// 现在只在**发送前**保证一次 ✓，runner 无需重复关心 ✓（后续 exec/observe 等同理受益 ✓）。
//
// taskID 取任务本体的 Id（发送点的权威来源 ✓），不依赖 runner 是否透传 tags ✓。
func ensureResultTaskID(result *script.ExecutionResult, taskID string) {
	taskID = strings.TrimSpace(taskID)
	if result == nil || taskID == "" {
		return
	}
	if result.Metadata == nil {
		result.Metadata = &script.CommandMetadata{}
	}
	if result.Metadata.Tags == nil {
		result.Metadata.Tags = map[string]string{}
	}
	if strings.TrimSpace(result.Metadata.GetTagValue("task_id")) == "" {
		result.Metadata.Tags["task_id"] = taskID
	}
	if strings.TrimSpace(result.Metadata.RefTask) == "" {
		result.Metadata.RefTask = taskID
	}
}
