package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParseTrivyJSON(t *testing.T) {
	in := `{
  "Results": [
    {
      "Target": "debian:12",
      "Vulnerabilities": [
        {
          "VulnerabilityID": "CVE-2024-1",
          "PkgName": "openssl",
          "InstalledVersion": "1.0.0",
          "FixedVersion": "1.0.2",
          "Severity": "CRITICAL",
          "Title": "openssl buffer overflow",
          "PrimaryURL": "https://avd.aquasec.com/nvd/cve-2024-1"
        },
        {"VulnerabilityID": "CVE-2024-2", "PkgName": "curl", "InstalledVersion": "7.0", "FixedVersion": "", "Severity": "HIGH"},
        {"Severity": "HIGH", "VulnerabilityID": "CVE-2024-3", "PkgName": "curl", "InstalledVersion": "7.0", "FixedVersion": "8.0"},
        {"Severity": "LOW", "VulnerabilityID": "CVE-2024-4", "PkgName": "zlib", "InstalledVersion": "1.2"}
      ]
    }
  ]
}`
	m, err := parseTrivyJSON(strings.NewReader(in))
	if err != nil {
		t.Fatal(err)
	}
	if m.Critical != 1 || m.High != 2 || m.Low != 1 {
		t.Fatalf("counts got %+v", m)
	}
	if len(m.Findings) != 4 {
		t.Fatalf("findings=%d", len(m.Findings))
	}
	if m.Findings[0].PkgName != "openssl" || m.Findings[0].FixedVersion != "1.0.2" {
		t.Fatalf("first finding %+v", m.Findings[0])
	}
}

func TestWriteImageScanProductReport(t *testing.T) {
	m := imgMetrics{TargetImage: "demo:tag", Critical: 1, High: 1}
	findings := []ImageFinding{
		{Severity: "CRITICAL", VulnerabilityID: "CVE-1", PkgName: "openssl", InstalledVersion: "1.0", FixedVersion: "1.1", Title: "crit"},
		{Severity: "HIGH", VulnerabilityID: "CVE-2", PkgName: "curl", InstalledVersion: "7", FixedVersion: ""},
	}
	rep := buildProductReport(m, findings)
	if len(rep.PackageFixes) != 2 {
		t.Fatalf("package_fixes=%d", len(rep.PackageFixes))
	}
	if !strings.Contains(rep.PackageFixes[0].FixHint, "升级") {
		t.Fatalf("fix hint: %s", rep.PackageFixes[0].FixHint)
	}
	path, err := WriteImageScanProductReport(rep)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	body := string(raw)
	for _, want := range []string{"image-scan-data", "CVE-1", "openssl", "包升级建议", "list_image_findings"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %q in %s", want, filepath.Base(path))
		}
	}
}
