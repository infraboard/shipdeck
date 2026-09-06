package main

import (
	"strings"
	"testing"
)

func TestParseGovulncheckJSON(t *testing.T) {
	in := `
{"OSV":{"id":"GO-2024-1","database_specific":{"severity":"HIGH"}}}
{"OSV":{"id":"GO-2024-2","database_specific":{"severity":"LOW"}}}
{"Finding":{"osv":"GO-2024-1","trace":[{"module":"example.com/a"}]}}
{"Finding":{"osv":"GO-2024-2","trace":[{"module":"example.com/b"}]}}
{"Finding":{"osv":"GO-2024-1","trace":[{"module":"example.com/a"}]}}
`
	m, err := parseGovulncheckJSON(strings.NewReader(in))
	if err != nil {
		t.Fatal(err)
	}
	// unique OSVs in findings: 2 (HIGH + LOW)
	if m.High != 1 || m.Low != 1 {
		t.Fatalf("sev got %+v", m)
	}
	if m.ComponentCount != 2 {
		t.Fatalf("components=%d", m.ComponentCount)
	}
}
