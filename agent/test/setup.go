package test

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/infraboard/mcube/v2/ioc"
)

// configRelPath 是 agent 的配置文件相对仓库根的位置。
const configRelPath = "agent/etc/application.toml"

// Setup 用于设置测试环境（日志/配置等）。
//
// ⚠️ **必须尽力初始化 IOC** ✓（2026-10-07 修 ✗→✓）：
// 此前是"找不到配置文件就**静默 return**" ✗ ⇒ IOC 里的组件（如 `script.ScriptExcutor`）
// **从未被执行 `Init()`** ✗ ⇒ 它的 `log` 字段为 **nil** ✗ ⇒ 第一次打日志就
// `zerolog.(*Logger).Info` 空指针 panic ✗ ⇒ **把整包用例的信号一起带走** ✗
// （与 server 侧 `flow/task/impl` "测试桩炸掉整包"是同一类问题 ✗，见 OPEN_ITEMS D8/D4②）。
//
// 判定顺序：`$workspaceFolder` → 从 cwd 逐级向上找仓库根 ✓
// （命令行 `go test ./agent/...` 时 cwd 是包目录、**没有** `workspaceFolder` ✗，
// 这正是此前"只有 IDE 跑得通"的原因 ✗）。
func Setup() {
	if path, ok := resolveConfigPath(); ok {
		ioc.DevelopmentSetupWithPaths(path)
		return
	}
	// 没有配置文件也**必须**让 IOC 用默认值初始化 ✓（否则日志器为空 ✗）。
	ioc.DevelopmentSetup()
}

// resolveConfigPath 找 agent 的 application.toml。
func resolveConfigPath() (string, bool) {
	var candidates []string
	if ws := strings.TrimSpace(os.Getenv("workspaceFolder")); ws != "" {
		candidates = append(candidates, filepath.Join(ws, configRelPath))
	}
	if cwd, err := os.Getwd(); err == nil {
		dir := cwd
		for i := 0; i < 8; i++ {
			candidates = append(candidates, filepath.Join(dir, configRelPath))
			parent := filepath.Dir(dir)
			if parent == dir {
				break
			}
			dir = parent
		}
	}
	for _, p := range candidates {
		if _, err := os.Stat(p); err == nil {
			return p, true
		}
	}
	return "", false
}
