package deployconfig_test

import (
	"testing"

	deployconfig "github.com/infraboard/shipdeck/server/mdeploy/deploy_config"
)

func TestDiffFileEntrySnapshots_multiFile(t *testing.T) {
	from := deployconfig.BlockContentSnapshot{
		FileFormat: deployconfig.FILE_FORMAT_NGINX,
		FileEntries: []deployconfig.FileEntry{
			{MountPath: "/etc/nginx/nginx.conf", FileMode: "0644", Content: "events { worker_connections 1024; }"},
			{MountPath: "/etc/nginx/conf.d/a.conf", FileMode: "0644", Content: "server { listen 80; }"},
		},
	}
	to := deployconfig.BlockContentSnapshot{
		FileFormat: deployconfig.FILE_FORMAT_NGINX,
		FileEntries: []deployconfig.FileEntry{
			{MountPath: "/etc/nginx/nginx.conf", FileMode: "0644", Content: "events { worker_connections 2048; }"},
			{MountPath: "/etc/nginx/conf.d/b.conf", FileMode: "0644", Content: "server { listen 8080; }"},
		},
	}
	diff, changed := deployconfig.DiffFileEntrySnapshots(from, to)
	if !changed {
		t.Fatal("expected changed")
	}
	if len(diff.Modified) != 1 || diff.Modified[0].MountPath != "/etc/nginx/nginx.conf" {
		t.Fatalf("modified: %+v", diff.Modified)
	}
	if len(diff.Removed) != 1 || diff.Removed[0].MountPath != "/etc/nginx/conf.d/a.conf" {
		t.Fatalf("removed: %+v", diff.Removed)
	}
	if len(diff.Added) != 1 || diff.Added[0].MountPath != "/etc/nginx/conf.d/b.conf" {
		t.Fatalf("added: %+v", diff.Added)
	}
}

func TestValidateFileBlockEntries_exported(t *testing.T) {
	err := deployconfig.ValidateFileBlockEntries(deployconfig.FILE_FORMAT_NGINX, []deployconfig.FileEntry{
		{MountPath: "/etc/nginx/nginx.conf", FileMode: "0644", Content: "events { worker_connections 1024; }"},
	})
	if err != nil {
		t.Fatalf("expected ok, got %v", err)
	}
}

// 环境变量条目的合成路径：一处定义、一处解析，且有测试兜底 ——
// 配置子系统的键/diff/摘要都建立在"路径"上，这个约定是它的地基。
func TestEnvEntryPathRoundTrip(t *testing.T) {
	p := deployconfig.EnvEntryPath("MINIO_ROOT_USER")
	if p != "/env/MINIO_ROOT_USER" {
		t.Fatalf("合成路径不对: %q", p)
	}
	name, ok := deployconfig.ParseEnvEntryPath(p)
	if !ok || name != "MINIO_ROOT_USER" {
		t.Fatalf("解析失败: %q %v", name, ok)
	}
	// 普通挂载路径不能被误判
	for _, path := range []string{"/etc/app.conf", "/env", "/env/", "", "/environment/x"} {
		if _, ok := deployconfig.ParseEnvEntryPath(path); ok {
			t.Errorf("%q 不该被当成环境变量条目", path)
		}
	}
}

// 只声明环境变量名时，归一化要自动补合成路径（调用方不必知道这个约定）。
func TestFileEntryNormalizeFillsEnvPath(t *testing.T) {
	e := deployconfig.FileEntry{AsEnv: " MINIO_ROOT_PASSWORD ", Content: "x"}
	e.Normalize()
	if e.MountPath != "/env/MINIO_ROOT_PASSWORD" {
		t.Fatalf("应补上合成路径，got %q", e.MountPath)
	}
	if e.AsEnv != "MINIO_ROOT_PASSWORD" {
		t.Fatalf("AsEnv 应去空白，got %q", e.AsEnv)
	}
}
