package common

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCoverageReportUploadsNames(t *testing.T) {
	t.Setenv("base_ref", "")
	ups, extra := CoverageReportUploads(t.TempDir(), nil, 0, nil)
	if len(ups) != 2 || ups[0].Name != "diff" || ups[0].Sort != 0 || ups[1].Name != "full" || ups[1].Sort != 1 {
		t.Fatalf("%+v", ups)
	}
	if ups[0].Path != "" {
		t.Fatal("diff report should be empty without base_ref")
	}
	if ups[1].Path == "" {
		t.Fatal("full report path empty")
	}
	if extra["diff_status"] != DiffStatusNoBase {
		t.Fatalf("diff_status=%v", extra["diff_status"])
	}
}

func TestWriteCoverageBundleHasBothReports(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "health.go")
	if err := os.WriteFile(src, []byte("package p\nfunc Ok() bool { return true }\nfunc Skip() bool { return false }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	hits := LineHits{
		"health.go": {2: true, 3: false},
	}
	full := BuildFullCoverage(dir, hits, 0.5)
	if full.Instrumented != 2 || full.Covered != 1 || full.Uncovered != 1 {
		t.Fatalf("full counts %+v", full)
	}
	if len(full.Files) != 1 || len(full.Files[0].Lines) == 0 {
		t.Fatalf("expected source lines, files=%d", len(full.Files))
	}
	path, err := WriteFullCoverageReport(full)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	s := string(raw)
	for _, want := range []string{
		`id="full-coverage-data"`,
		"全量覆盖率",
		"func Ok()",
		"func Skip()",
	} {
		if !strings.Contains(s, want) {
			t.Fatalf("missing %q", want)
		}
	}
	if strings.Contains(s, "diff-coverage-data") {
		t.Fatal("full report must not embed the incremental report")
	}
}
