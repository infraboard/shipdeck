package main

import (
	"strings"
	"testing"
)

func TestParseCoverageSummary(t *testing.T) {
	raw := `{"total":{"lines":{"pct":85.5},"branches":{"pct":70}}}`
	m, err := parseCoverageSummary(strings.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	if m.LineRate < 0.85 || m.LineRate > 0.86 || m.BranchRate != 0.7 {
		t.Fatalf("%+v", m)
	}
}

func TestParseIstanbulFinal(t *testing.T) {
	raw := `{
  "/repo/src/a.js": {
    "path": "/repo/src/a.js",
    "statementMap": {
      "0": {"start":{"line":10,"column":0},"end":{"line":10,"column":5}},
      "1": {"start":{"line":11,"column":0},"end":{"line":12,"column":1}}
    },
    "s": {"0": 1, "1": 0}
  }
}`
	hits, err := parseIstanbulFinal(strings.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	if !hits["/repo/src/a.js"][10] {
		t.Fatalf("line 10 should be covered: %#v", hits)
	}
	if hits["/repo/src/a.js"][11] || hits["/repo/src/a.js"][12] {
		t.Fatalf("lines 11-12 should be uncovered: %#v", hits)
	}
}
