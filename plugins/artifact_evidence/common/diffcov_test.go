package common

import (
	"bytes"
	"os"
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
	res := DiffResult{
		BaseRef: "main", CompareRef: "HEAD", Rate: 0.5, OK: true,
		Total: 2, Covered: 1, Uncovered: 1,
		Method: "test",
		Files: []DiffFileDetail{{
			Path: "pkg/a.go", CoveredLines: []int{10}, UncoveredLines: []int{11},
			MatchedReportAs: "github.com/x/pkg/a.go",
		}},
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
		"line covered", "line missed", "已覆盖", "未覆盖",
	} {
		if !strings.Contains(s, want) {
			t.Fatalf("missing %q in report", want)
		}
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
