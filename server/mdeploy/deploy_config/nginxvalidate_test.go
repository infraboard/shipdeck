package deployconfig_test

import (
	"testing"

	deployconfig "github.com/infraboard/shipdeck/server/mdeploy/deploy_config"
)

func TestValidateNginxConfig_ok(t *testing.T) {
	content := `worker_processes auto;
events {
    worker_connections 1024;
}
http {
    include /etc/nginx/mime.types;
    server {
        listen 80;
        location / {
            proxy_pass http://backend;
        }
    }
}`
	if err := deployconfig.ValidateNginxConfig(content); err != nil {
		t.Fatalf("expected ok, got %v", err)
	}
}

func TestValidateNginxConfig_missingSemicolon(t *testing.T) {
	content := `events {
    worker_connections 1024
}`
	if err := deployconfig.ValidateNginxConfig(content); err == nil {
		t.Fatal("expected error for missing semicolon")
	}
}

func TestValidateNginxConfig_unbalancedBrace(t *testing.T) {
	content := `http {
    server {
        listen 80;
`
	if err := deployconfig.ValidateNginxConfig(content); err == nil {
		t.Fatal("expected error for unbalanced brace")
	}
}

func TestValidateNginxConfig_unclosedQuote(t *testing.T) {
	content := `server {
    listen 80;
    server_name "example.com;
}`
	if err := deployconfig.ValidateNginxConfig(content); err == nil {
		t.Fatal("expected error for unclosed quote")
	}
}

func TestValidateNginxConfig_braceOnlyLine(t *testing.T) {
	content := `map $http_upgrade $connection_upgrade {
    default upgrade;
    '' close;
}`
	if err := deployconfig.ValidateNginxConfig(content); err != nil {
		t.Fatalf("expected ok for brace-only closing line, got %v", err)
	}
}

func TestFileEntriesNormalize(t *testing.T) {
	spec := deployconfig.CreateConfigBlockSpec{
		Kind:       deployconfig.BLOCK_KIND_FILE,
		FileFormat: deployconfig.FILE_FORMAT_NGINX,
		FileEntries: []deployconfig.FileEntry{
			{MountPath: "/etc/nginx/nginx.conf", FileMode: "0644", Content: "events { worker_connections 1024; }"},
			{MountPath: "/etc/nginx/conf.d/default.conf", FileMode: "0644", Content: "server { listen 80; }"},
		},
	}
	deployconfig.NormalizeFileBlockFields(&spec)
	if len(spec.FileEntries) != 2 {
		t.Fatalf("expected 2 entries, got %d", len(spec.FileEntries))
	}
	if spec.DefaultMountPath != "/etc/nginx/nginx.conf" {
		t.Fatalf("default mount path = %s", spec.DefaultMountPath)
	}
}
