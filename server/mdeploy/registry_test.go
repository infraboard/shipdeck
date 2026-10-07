package mdeploy

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// 结构性守卫：server/mdeploy 下每个 `<模块>/impl` 都必须在 registry.go 里被空导入。
//
// 为什么必须专门测这个：漏注册时**编译通过、单测全绿**，但 `init()` 不会执行 ——
// ioc 对象不注册、表不迁移，只在真实运行时才炸。
// 本模块真实踩过：新加的 system_component/impl 漏注册，安装记录表根本不会被创建。
func TestAllImplModulesRegistered(t *testing.T) {
	reg, err := os.ReadFile("registry.go")
	if err != nil {
		t.Fatalf("读取 registry.go: %v", err)
	}
	content := string(reg)

	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatalf("读取模块目录: %v", err)
	}
	checked := 0
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		info, err := os.Stat(filepath.Join(e.Name(), "impl"))
		if err != nil || !info.IsDir() {
			continue
		}
		checked++
		want := "server/mdeploy/" + e.Name() + "/impl\""
		if !strings.Contains(content, want) {
			t.Errorf("模块 %s 的 impl 包没有在 registry.go 注册（缺 %q）："+
				"init() 不会执行，ioc 不注册、表不迁移，而编译与其它单测都发现不了", e.Name(), want)
		}
	}
	if checked == 0 {
		t.Fatal("没有扫到任何 impl 模块，说明测试本身失效了（路径假设可能不对）")
	}
}
