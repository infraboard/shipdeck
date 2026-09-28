package assistant

import (
	"os"
	"path/filepath"
	"testing"
)

func TestResolveMCPBinaryPathEmpty(t *testing.T) {
	t.Setenv(MCPBinaryEnvDir, t.TempDir())
	if _, ok := ResolveMCPBinaryPath("darwin", "arm64"); ok {
		t.Fatal("expected miss in empty dir")
	}
	if AnyMCPBinaryAvailable() {
		t.Fatal("expected no binaries")
	}
}

func TestResolveMCPBinaryPathPrefersArchSuffix(t *testing.T) {
	dir := t.TempDir()
	t.Setenv(MCPBinaryEnvDir, dir)
	generic := filepath.Join(dir, "shipdeck-mcp")
	specific := filepath.Join(dir, "shipdeck-mcp-darwin-arm64")
	if err := os.WriteFile(generic, []byte("generic"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(specific, []byte("arm64"), 0o755); err != nil {
		t.Fatal(err)
	}
	got, ok := ResolveMCPBinaryPath("darwin", "arm64")
	if !ok || got != specific {
		t.Fatalf("got %q ok=%v want %s", got, ok, specific)
	}
	if !AnyMCPBinaryAvailable() {
		t.Fatal("expected available")
	}
}
