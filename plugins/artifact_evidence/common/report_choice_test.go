package common

import (
	"os"
	"path/filepath"
	"testing"
)

func TestChooseReportFileUserWins(t *testing.T) {
	dir := t.TempDir()
	user := filepath.Join(dir, "mine.html")
	plugin := filepath.Join(dir, "unit_test_report.html")
	if err := os.WriteFile(user, []byte("<h1>业务方</h1>"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(plugin, []byte("<h1>插件</h1>"), 0o644); err != nil {
		t.Fatal(err)
	}
	path, source := chooseReportFile(user, plugin)
	if path != user || source != "user" {
		t.Fatalf("got %s %s", path, source)
	}
}

func TestChooseReportFilePluginWhenUserMissing(t *testing.T) {
	dir := t.TempDir()
	plugin := filepath.Join(dir, "unit_test_report.html")
	if err := os.WriteFile(plugin, []byte("<h1>插件</h1>"), 0o644); err != nil {
		t.Fatal(err)
	}
	path, source := chooseReportFile(filepath.Join(dir, "missing.html"), plugin, filepath.Join(dir, "go_test.json"))
	if path != plugin || source != "plugin" {
		t.Fatalf("got %s %s", path, source)
	}
}
