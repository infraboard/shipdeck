package script_test

import (
	"github.com/infraboard/shipdeck/agent/script"
	"github.com/infraboard/shipdeck/agent/test"
	"fmt"
	"testing"
	"time"
)

func TestScriptExcutor_ExecuteScript(t *testing.T) {
	// 直接使用单元测试的上下文, 方便取消
	// 用**仓库里真实存在**的脚本 ✓（`agent/shells/debug_task.sh` ✓）——
	// 此前写的是不存在的 `task_debug.sh` ✗，而该包的失败长期被"日志器为 nil ⇒ panic"掩盖 ✗
	//（见 `agent/test/setup.go` 与 OPEN_ITEMS D8 ✓）。
	req := script.NewExecuteScriptRequest("debug_task.sh", []string{})
	req.SetWorkDir("task-02")
	req.SetTimeout(30 * time.Second)
	req.SetDebugScript(true)
	req.SetLogFile("stdout.txt")
	req.SetLogCallback(func(s string) {
		fmt.Print(s)
	})

	resp, err := script.ExecuteScript(t.Context(), req)
	if err != nil {
		t.Fatalf("failed to execute script: %v", err)
	}
	t.Logf("script execution result: %+v", resp)
}

func init() {
	// 设置测试环境
	test.Setup()
}
