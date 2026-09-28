package assistant

import (
	"strings"
	"testing"
)

func TestParseDiffCoveragePayload(t *testing.T) {
	html := `<html><script type="application/json" id="diff-coverage-data">
{"diff_rate":0.5,"base_ref":"main","uncovered_changed":2,"files":[
  {"path":"a.go","covered_lines":[1],"uncovered_lines":[2,3],
   "lines":[{"line":2,"status":"missed","text":"return err"}]}
]}
</script></html>`
	obj, ok := parseDiffCoveragePayload(html)
	if !ok {
		t.Fatal("parse failed")
	}
	if obj["diff_rate"].(float64) != 0.5 {
		t.Fatalf("%v", obj["diff_rate"])
	}
}

func TestListUncoveredLinesRequestNormalize(t *testing.T) {
	r := &ListUncoveredLinesRequest{EvidenceID: " e1 ", Limit: 0, MaxFiles: 9999}
	if err := r.Validate(); err != nil {
		t.Fatal(err)
	}
	if r.EvidenceID != "e1" || r.Limit != 80 || r.MaxFiles != 200 {
		t.Fatalf("%+v", r)
	}
}

func TestSampleMissedTexts(t *testing.T) {
	fm := map[string]any{
		"lines": []any{
			map[string]any{"line": 2.0, "status": "missed", "text": "x"},
			map[string]any{"line": 3.0, "status": "covered", "text": "y"},
		},
	}
	got := sampleMissedTexts(fm, []int{2, 3}, 5)
	if len(got) != 1 || got[0].Line != 2 || got[0].Text != "x" {
		t.Fatalf("%+v", got)
	}
	if !strings.Contains("x", got[0].Text) {
		t.Fatal("unexpected")
	}
}
