package clusterproxy

import (
	"testing"

	// 契约用例**刻意**依赖 agent 侧实现 ✓：平台与 agent 是**同一条通道的两端** ✓，
	// 任务名/参数键/响应键**必须**一致 ✓。改单边 ⇒ 用例红 ✓（不靠口头约定 ✗，见 §10.4-④ ✓）。
	httpcall "github.com/infraboard/shipdeck/agent/tasks/http_call"
)

// 守住"通道两端同名"这条契约：任务名/参数键/响应键任一改单边都会让控制面**静默失配** ✗。
func TestHTTPCallContractWithAgentRunner(t *testing.T) {
	if HTTPCallTaskName != httpcall.TASK_NAME {
		t.Fatalf("任务名不一致：平台 %q != agent %q", HTTPCallTaskName, httpcall.TASK_NAME)
	}
	if httpCallRequestKey != httpcall.ParameterKey {
		t.Fatalf("入参键不一致：平台 %q != agent %q", httpCallRequestKey, httpcall.ParameterKey)
	}
	if httpCallResponseKey != httpcall.ResponseKey {
		t.Fatalf("响应键不一致：平台 %q != agent %q", httpCallResponseKey, httpcall.ResponseKey)
	}
}
