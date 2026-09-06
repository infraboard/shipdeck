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
