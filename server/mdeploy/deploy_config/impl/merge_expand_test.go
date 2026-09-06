package impl

import (
	"testing"

	deployconfig "github.com/infraboard/shipdeck/server/mdeploy/deploy_config"
)

func TestExpandFileMergeItems_singleFileAttachmentOverride(t *testing.T) {
	it := mergeWorkItem{
		blockName: "nginx",
		mountPath: "/custom/app.conf",
		fileMode:  "0644",
		content: deployconfig.BlockContentSnapshot{
			FileFormat: deployconfig.FILE_FORMAT_NGINX,
			FileEntries: []deployconfig.FileEntry{{
				MountPath: "/etc/nginx/nginx.conf",
				FileMode:  "0644",
				Content:   "events { worker_connections 1024; }",
			}},
		},
	}
	items := expandFileMergeItems(it)
	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}
	if items[0].mountPath != "/custom/app.conf" {
		t.Fatalf("expected attachment mount path, got %s", items[0].mountPath)
	}
}

func TestExpandFileMergeItems_multiFileUsesEntryPaths(t *testing.T) {
	it := mergeWorkItem{
		blockName: "nginx",
		mountPath: "/etc/nginx/nginx.conf",
		content: deployconfig.BlockContentSnapshot{
			FileFormat: deployconfig.FILE_FORMAT_NGINX,
			FileEntries: []deployconfig.FileEntry{
				{MountPath: "/etc/nginx/nginx.conf", Content: "a"},
				{MountPath: "/etc/nginx/conf.d/b.conf", Content: "b"},
			},
		},
	}
	items := expandFileMergeItems(it)
	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}
	if items[0].mountPath != "/etc/nginx/nginx.conf" || items[1].mountPath != "/etc/nginx/conf.d/b.conf" {
		t.Fatalf("unexpected paths: %s, %s", items[0].mountPath, items[1].mountPath)
	}
}
