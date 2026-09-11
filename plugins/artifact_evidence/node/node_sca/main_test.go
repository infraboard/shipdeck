package main

import (
	"strings"
	"testing"
)

func TestParseNpmAuditV1DependenciesInt(t *testing.T) {
	raw := `{"metadata":{"vulnerabilities":{"info":0,"low":1,"moderate":2,"high":3,"critical":1},"dependencies":42}}`
	m, err := parseNpmAuditJSON(strings.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	if m.Critical != 1 || m.High != 3 || m.Medium != 2 || m.Low != 1 || m.ComponentCount != 42 {
		t.Fatalf("%+v", m)
	}
}

func TestParseNpmAuditV2DependenciesObject(t *testing.T) {
	raw := `{
	  "auditReportVersion": 2,
	  "vulnerabilities": {"qs": {"severity": "moderate"}},
	  "metadata": {
	    "vulnerabilities": {"info":0,"low":0,"moderate":3,"high":0,"critical":0,"total":3},
	    "dependencies": {"prod":69,"dev":0,"optional":0,"peer":0,"peerOptional":0,"total":68}
	  }
	}`
	m, err := parseNpmAuditJSON(strings.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	if m.Critical != 0 || m.High != 0 || m.Medium != 3 || m.Low != 0 {
		t.Fatalf("sev %+v", m)
	}
	if m.ComponentCount != 68 {
		t.Fatalf("component_count=%d want 68", m.ComponentCount)
	}
}
