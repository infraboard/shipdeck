package script

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestInjectEnvFileContainsNoSecretKeys(t *testing.T) {
	dir := t.TempDir()
	req := NewExecuteScriptRequest("noop.sh", nil)
	req.SetWorkDir(dir)
	req.SetEnv("GIT_URL", "https://example.com/repo.git")
	req.SetEnv("REGISTRY_TOKEN", "super-secret")
	req.SetEnvFileDenyKeys([]string{"REGISTRY_TOKEN"})

	if err := applyEnvFileVars(req); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, workspaceEnvFileName)
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	body := string(raw)
	if strings.Contains(body, "super-secret") || strings.Contains(strings.ToUpper(body), "REGISTRY_TOKEN=") {
		t.Fatalf("secret leaked into env file: %s", body)
	}
	if !strings.Contains(body, "GIT_URL=") {
		t.Fatalf("expected non-secret param in env file: %s", body)
	}
	if req.envVars["REGISTRY_TOKEN"] != "super-secret" {
		t.Fatal("secret must remain in process env")
	}
}

func TestSecretEnvNeverWrittenUnderSharedDir(t *testing.T) {
	root := t.TempDir()
	work := filepath.Join(root, "task1")
	shared := filepath.Join(root, "shared", "pipe1")
	if err := os.MkdirAll(work, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(shared, 0o755); err != nil {
		t.Fatal(err)
	}
	req := NewExecuteScriptRequest("noop.sh", nil)
	req.SetWorkDir(work)
	req.SetSharedDir(shared)
	req.SetEnv("TOKEN", "secret-value")
	req.SetEnv("BUILD_ID", "1")
	req.SetEnvFileDenyKeys([]string{"TOKEN"})
	if err := applyEnvFileVars(req); err != nil {
		t.Fatal(err)
	}
	entries, err := os.ReadDir(shared)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Fatalf("shared dir should stay empty, got %v", entries)
	}
	raw, err := os.ReadFile(filepath.Join(work, workspaceEnvFileName))
	if err != nil {
		t.Fatalf("expected env file under workDir: %v", err)
	}
	if strings.Contains(string(raw), "secret-value") {
		t.Fatal("secret must not appear in workDir env file")
	}
}
