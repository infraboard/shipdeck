package main

import (
	"os"
	"strings"
	"testing"

	"github.com/infraboard/shipdeck/plugins/artifact_evidence/common"
)

func TestParseGosecJSON(t *testing.T) {
	in := `{
  "Issues": [
    {"severity": "HIGH", "rule_id": "G104", "details": "Errors unhandled", "file": "a.go", "line": "10", "confidence": "HIGH"},
    {"severity": "MEDIUM", "rule_id": "G101", "details": "Hardcoded credentials", "file": "b.go", "line": "3", "confidence": "HIGH",
      "cwe": {"id": "798", "url": "https://cwe.mitre.org/data/definitions/798.html"}},
    {"severity": "LOW", "rule_id": "G103", "details": "Use of unsafe", "file": "c.go", "line": "1"},
    {"severity": "HIGH", "rule_id": "G104", "details": "Errors unhandled", "file": "d.go", "line": "20"}
  ],
  "Stats": {"found": 4}
}`
	m, err := parseGosecJSON(strings.NewReader(in))
	if err != nil {
		t.Fatal(err)
	}
	if m.FindingsCount != 4 || m.High != 2 || m.Medium != 1 || m.Low != 1 {
		t.Fatalf("got %+v", m)
	}
	if len(m.Findings) != 4 {
		t.Fatalf("findings=%d", len(m.Findings))
	}
	if m.Findings[0].RuleID != "G104" || m.Findings[0].Line != 10 {
		t.Fatalf("finding0=%+v", m.Findings[0])
	}
	if !strings.Contains(m.Findings[0].FixHint, "error") {
		t.Fatalf("fix_hint=%q", m.Findings[0].FixHint)
	}
	if m.Findings[1].CWE != "798" {
		t.Fatalf("cwe=%q", m.Findings[1].CWE)
	}
}

func TestBuildSastProductReport(t *testing.T) {
	m, err := parseGosecJSON(strings.NewReader(`{
  "Issues": [
    {"severity": "HIGH", "rule_id": "G104", "details": "Errors unhandled", "file": "a.go", "line": "10"},
    {"severity": "HIGH", "rule_id": "G104", "details": "Errors unhandled", "file": "b.go", "line": "2"}
  ]
}`))
	if err != nil {
		t.Fatal(err)
	}
	rep := buildSastProductReport("gosec", m, common.ReportConfig{Workspace: "/workspace"})
	if len(rep.RuleFixes) != 1 || rep.RuleFixes[0].Count != 2 {
		t.Fatalf("rule_fixes=%+v", rep.RuleFixes)
	}
	path, err := WriteSastProductReport(rep)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	s := string(raw)
	if !strings.Contains(s, `id="sast-findings-data"`) {
		t.Fatalf("missing embed script in %s", path)
	}
	if !strings.Contains(s, "G104") {
		t.Fatal("missing rule in html")
	}
}
