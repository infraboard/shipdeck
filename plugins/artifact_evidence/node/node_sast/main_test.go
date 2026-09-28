package main

import (
	"strings"
	"testing"
)

func TestParseSemgrep(t *testing.T) {
	raw := `{"results":[{
		"check_id":"javascript.lang.security.audit.xss",
		"path":"src/app.js",
		"start":{"line":12,"col":3},
		"extra":{"severity":"ERROR","message":"Possible XSS"}
	},{
		"check_id":"javascript.lang.security.audit.warn",
		"path":"src/b.js",
		"start":{"line":4,"col":1},
		"extra":{"severity":"WARNING","message":"weak crypto"}
	}]}`
	m, err := parseSastReport(strings.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	if m.FindingsCount != 2 || m.High != 1 || m.Medium != 1 {
		t.Fatalf("%+v", m)
	}
	if len(m.Findings) != 2 {
		t.Fatalf("findings=%d", len(m.Findings))
	}
	if m.Findings[0].File != "src/app.js" || m.Findings[0].Line != 12 {
		t.Fatalf("%+v", m.Findings[0])
	}
	if m.Findings[0].RuleID == "" || m.Findings[0].FixHint == "" {
		t.Fatalf("missing rule/hint: %+v", m.Findings[0])
	}
}

func TestParseESLintSev(t *testing.T) {
	raw := `[{"filePath":"a.js","messages":[{"severity":2,"ruleId":"security/detect-eval","message":"eval","line":9,"column":2}]}]`
	m, err := parseSastReport(strings.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	if m.FindingsCount != 1 || m.High != 1 || len(m.Findings) != 1 {
		t.Fatalf("%+v", m)
	}
	if m.Findings[0].File != "a.js" || m.Findings[0].Line != 9 {
		t.Fatalf("%+v", m.Findings[0])
	}
}
