package main

import (
	"os"
	"strings"
	"testing"

	"github.com/infraboard/shipdeck/plugins/artifact_evidence/common"
)

func TestParseGovulncheckJSON(t *testing.T) {
	in := `
{"OSV":{"id":"GO-2024-1","summary":"High issue","aliases":["CVE-2024-1"],"database_specific":{"severity":"HIGH"}}}
{"OSV":{"id":"GO-2024-2","summary":"Low issue","database_specific":{"severity":"LOW"}}}
{"Finding":{"osv":"GO-2024-1","fixed_version":"v1.2.3","trace":[{"module":"example.com/a","version":"v1.0.0"},{"module":"example.com/a","package":"example.com/a/pkg","position":{"filename":"/workspace/main.go","line":10}}]}}
{"Finding":{"osv":"GO-2024-2","trace":[{"module":"example.com/b","version":"v0.1.0"}]}}
{"Finding":{"osv":"GO-2024-1","fixed_version":"v1.2.3","trace":[{"module":"example.com/a","version":"v1.0.0","position":{"filename":"/workspace/main.go","line":10}}]}}
`
	m, err := parseGovulncheckJSON(strings.NewReader(in))
	if err != nil {
		t.Fatal(err)
	}
	if m.High != 1 || m.Low != 1 {
		t.Fatalf("sev got %+v", m)
	}
	if m.ComponentCount != 2 {
		t.Fatalf("components=%d", m.ComponentCount)
	}
	if len(m.Findings) != 2 {
		t.Fatalf("findings=%d %+v", len(m.Findings), m.Findings)
	}
	var high *ScaFinding
	for i := range m.Findings {
		if m.Findings[i].OSVID == "GO-2024-1" {
			high = &m.Findings[i]
		}
	}
	if high == nil || high.FixedVersion != "v1.2.3" || high.File == "" || high.Line != 10 {
		t.Fatalf("high finding=%+v", high)
	}
	if len(high.CVEIDs) != 1 || high.CVEIDs[0] != "CVE-2024-1" {
		t.Fatalf("cves=%v", high.CVEIDs)
	}
}

func TestBuildScaProductReport(t *testing.T) {
	m, err := parseGovulncheckJSON(strings.NewReader(`
{"OSV":{"id":"GO-2024-1","summary":"High issue","database_specific":{"severity":"HIGH"}}}
{"Finding":{"osv":"GO-2024-1","fixed_version":"v2.0.0","trace":[{"module":"example.com/a","version":"v1.0.0","position":{"filename":"/workspace/main.go","line":3}}]}}
`))
	if err != nil {
		t.Fatal(err)
	}
	rep := buildScaProductReport(common.ReportConfig{
		Tool:        "govulncheck",
		Workspace:   "/workspace",
		RepoURL:     "https://github.com/acme/demo.git",
		GitSHA:      "abc123",
		RepoSubPath: "demo-gateway",
	}, m)
	if len(rep.ModuleFixes) != 1 || rep.ModuleFixes[0].FixedVersion != "v2.0.0" {
		t.Fatalf("module_fixes=%+v", rep.ModuleFixes)
	}
	if rep.Findings[0].File != "demo-gateway/main.go" {
		t.Fatalf("file=%q", rep.Findings[0].File)
	}
	path, err := WriteScaProductReport(rep)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	s := string(raw)
	if !strings.Contains(s, `id="sca-findings-data"`) {
		t.Fatal("missing embed")
	}
	if !strings.Contains(s, "GO-2024-1") {
		t.Fatal("missing osv")
	}
}
