package main

import (
	"strings"
	"testing"
)

func TestParseTrivyJSON(t *testing.T) {
	raw := `{
  "Results": [{
    "Target": "pom.xml",
    "Vulnerabilities": [
      {"Severity": "CRITICAL", "PkgName": "log4j"},
      {"Severity": "HIGH", "PkgName": "jackson"},
      {"Severity": "MEDIUM", "PkgName": "guava"}
    ]
  }]
}`
	m, err := parseSCAReport(strings.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	if m.Critical != 1 || m.High != 1 || m.Medium != 1 || m.ComponentCount != 3 {
		t.Fatalf("%+v", m)
	}
}

func TestParseOWASPJSON(t *testing.T) {
	raw := `{
  "dependencies": [{
    "fileName": "foo.jar",
    "vulnerabilities": [{"severity": "High"}, {"severity": "Low"}]
  }]
}`
	m, err := parseSCAReport(strings.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	if m.High != 1 || m.Low != 1 || m.ComponentCount != 1 {
		t.Fatalf("%+v", m)
	}
}
