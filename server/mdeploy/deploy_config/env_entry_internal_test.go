package deployconfig

import "testing"

// "文件 → 环境变量"这种改动必须被 diff 检出，否则配置改了却不刷新。
func TestFileEntryEqualCoversAsEnv(t *testing.T) {
	a := FileEntry{MountPath: "/env/FOO", Content: "1", AsEnv: "FOO"}
	b := FileEntry{MountPath: "/env/FOO", Content: "1"}
	if fileEntryEqual(a, b) {
		t.Fatal("AsEnv 不同必须判为不等（否则改成环境变量后配置不会刷新）")
	}
	// 都带相同的 AsEnv 才算相等
	c := FileEntry{MountPath: "/env/FOO", Content: "1", AsEnv: "FOO"}
	if !fileEntryEqual(a, c) {
		t.Fatal("内容相同应判为相等")
	}
}
