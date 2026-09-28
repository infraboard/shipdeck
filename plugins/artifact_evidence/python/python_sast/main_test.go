package main

import (
	"strings"
	"testing"
)

func TestParseBandit(t *testing.T) {
	raw := `{"results":[
		{"issue_severity":"HIGH","test_id":"B201","test_name":"flask_debug_true","issue_text":"A Flask app appears to be run with debug=True","filename":"app.py","line_number":10,"issue_confidence":"MEDIUM","code":"app.run(debug=True)"},
		{"issue_severity":"LOW","test_id":"B101","filename":"t.py","line_number":1,"issue_text":"assert used"},
		{"issue_severity":"MEDIUM","test_id":"B105","filename":"c.py","line_number":3,"issue_text":"hardcoded password"}
	]}`
	m, err := parseBanditJSON(strings.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	if m.FindingsCount != 3 || m.High != 1 || m.Medium != 1 || m.Low != 1 {
		t.Fatalf("%+v", m)
	}
	if len(m.Findings) != 3 {
		t.Fatalf("findings=%d", len(m.Findings))
	}
	f0 := m.Findings[0]
	if f0.File != "app.py" || f0.Line != 10 || f0.RuleID != "B201" || f0.FixHint == "" {
		t.Fatalf("%+v", f0)
	}
}
