package common

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParseUnifiedDiffAddedLines(t *testing.T) {
	diff := `diff --git a/pkg/a.go b/pkg/a.go
--- a/pkg/a.go
+++ b/pkg/a.go
@@ -10,0 +11,2 @@
+line eleven
+line twelve
diff --git a/pkg/b.go b/pkg/b.go
--- a/pkg/b.go
+++ b/pkg/b.go
@@ -1 +1 @@
-old
+new
`
	got, err := ParseUnifiedDiffAddedLines(bytes.NewReader([]byte(diff)))
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := got["pkg/a.go"][11]; !ok {
		t.Fatalf("missing a.go:11: %#v", got)
	}
	if _, ok := got["pkg/a.go"][12]; !ok {
		t.Fatalf("missing a.go:12: %#v", got)
	}
	if _, ok := got["pkg/b.go"][1]; !ok {
		t.Fatalf("missing b.go:1: %#v", got)
	}
}

func TestComputeDiffRate(t *testing.T) {
	changed := ChangedLines{
		"pkg/a.go": {10: {}, 11: {}, 12: {}},
	}
	hits := LineHits{
		"github.com/demo/pkg/a.go": {
			10: true,
			11: false,
			// 12 not instrumented
		},
	}
	rate, ok := ComputeDiffRate(changed, hits)
	if !ok {
		t.Fatal("expected ok")
	}
	// 10 covered, 11 uncovered → 0.5
	if rate < 0.49 || rate > 0.51 {
		t.Fatalf("rate=%v", rate)
	}
	res := AnalyzeDiffCoverage(changed, hits)
	if res.Uncovered != 1 || len(res.Files) != 1 || res.Files[0].UncoveredLines[0] != 11 {
		t.Fatalf("%+v", res)
	}
}

func TestWriteDiffCoverageReport(t *testing.T) {
	dir := t.TempDir()
	src := "package pkg\n\nfunc A() {\n\treturn\n}\n"
	if err := os.WriteFile(filepath.Join(dir, "a.go"), []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	res := DiffResult{
		BaseRef: "main", CompareRef: "HEAD", Rate: 0.5, OK: true,
		Total: 2, Covered: 1, Uncovered: 1,
		Method: "test",
		Files: []DiffFileDetail{{
			Path: "a.go", CoveredLines: []int{3}, UncoveredLines: []int{4},
			MatchedReportAs: "github.com/x/pkg/a.go",
		}},
	}
	AttachSourceSnippets(dir, &res)
	if len(res.Files[0].Lines) == 0 {
		t.Fatal("expected source snippets")
	}
	path, err := WriteDiffCoverageReport(res)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(path, ".html") {
		t.Fatalf("expected html path, got %s", path)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	s := string(raw)
	for _, want := range []string{
		"diff-coverage-data", "待补测行", "AI digest", "uncovered_files",
		"line covered", "line missed", "func A()",
	} {
		if !strings.Contains(s, want) {
			t.Fatalf("missing %q in report", want)
		}
	}
	if strings.Contains(s, "未覆盖 · 建议补测") {
		t.Fatal("report should show source, not status labels")
	}
}

func TestAttachSourceSnippetsWorkspaceSubdir(t *testing.T) {
	root := t.TempDir()
	mod := filepath.Join(root, "demo-gateway")
	if err := os.MkdirAll(mod, 0o755); err != nil {
		t.Fatal(err)
	}
	src := "package main\n\nfunc A() {}\nfunc B() {}\n"
	if err := os.WriteFile(filepath.Join(mod, "routing.go"), []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	res := DiffResult{
		Files: []DiffFileDetail{{
			Path: "demo-gateway/routing.go", CoveredLines: []int{3}, UncoveredLines: []int{4},
		}},
	}
	AttachSourceSnippets(mod, &res)
	lines := res.Files[0].Lines
	if len(lines) == 0 {
		t.Fatal("expected lines")
	}
	var saw bool
	for _, row := range lines {
		if row.Line == 3 && strings.Contains(row.Text, "func A()") {
			saw = true
		}
	}
	if !saw {
		t.Fatalf("source not attached: %+v", lines)
	}
}

func TestFormatLineRanges(t *testing.T) {
	got := formatLineRanges([]int{1, 2, 3, 5, 7, 8})
	if !strings.Contains(got, "L1–L3") || !strings.Contains(got, "L5") || !strings.Contains(got, "L7–L8") {
		t.Fatalf("%s", got)
	}
}

func TestMatchHitsFileSuffix(t *testing.T) {
	hits := LineHits{
		"github.com/acme/mod/internal/x.go": {1: true},
	}
	m := MatchHitsFile(hits, "internal/x.go")
	if m == nil || !m[1] {
		t.Fatalf("match failed: %v", m)
	}
}

func TestDiffMetricsExtras_Status(t *testing.T) {
	ex := DiffMetricsExtras(DiffResult{Status: DiffStatusGitError, Message: "shallow", BaseRef: "main"})
	if ex["diff_status"] != DiffStatusGitError {
		t.Fatalf("%v", ex)
	}
	if ex["diff_message"] != "shallow" {
		t.Fatalf("%v", ex)
	}
	ex2 := DiffMetricsExtras(DiffResult{OK: true, Total: 3, Covered: 2, BaseRef: "a", CompareRef: "b"})
	if ex2["diff_status"] != DiffStatusOK {
		t.Fatalf("want ok got %v", ex2)
	}
}

func TestWriteUnitProductReport_Anchor(t *testing.T) {
	p, err := WriteUnitProductReport(UnitProductReport{Tool: "t", Total: 1, Passed: 1, PassRate: 1})
	if err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), `id="unit-test-data"`) {
		t.Fatal("missing anchor")
	}
}
