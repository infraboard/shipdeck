package artifact

import (
	"strings"
	"testing"
)

func TestFindingFingerprintIgnoresLineAndNormalizesCode(t *testing.T) {
	reportA := `<script id="sast-findings-data">{"findings":[{"severity":"HIGH","rule_id":"go-1","file":"./a.go","line":10,"code":"if x { return err }"}]}</script>`
	reportB := `<script id="sast-findings-data">{"findings":[{"severity":"HIGH","rule_id":"go-1","file":"a.go","line":98,"code":"  if   x { return err }\r\n"}]}</script>`
	a, ok := ParseFindingsReport(EVIDENCE_SAST, "go_sast", reportA)
	if !ok || len(a) != 1 {
		t.Fatalf("parse A: ok=%v len=%d", ok, len(a))
	}
	b, ok := ParseFindingsReport(EVIDENCE_SAST, "go_sast", reportB)
	if !ok || len(b) != 1 {
		t.Fatalf("parse B: ok=%v len=%d", ok, len(b))
	}
	if a[0].Fingerprint != b[0].Fingerprint {
		t.Fatalf("line move changed fingerprint: %s != %s", a[0].Fingerprint, b[0].Fingerprint)
	}
	if a[0].Line == b[0].Line {
		t.Fatal("test fixture should keep different line numbers")
	}

	reportC := `<script id="sast-findings-data">{"findings":[{"severity":"HIGH","rule_id":"go-1","file":"a.go","line":10,"code":"if y { return err }"}]}</script>`
	c, _ := ParseFindingsReport(EVIDENCE_SAST, "go_sast", reportC)
	if c[0].Fingerprint == a[0].Fingerprint {
		t.Fatal("changed code should change fingerprint")
	}
}

func TestScaFingerprintUsesVersionNotLine(t *testing.T) {
	reportA := `<script id="sca-findings-data">{"findings":[{"severity":"HIGH","osv_id":"OSV-1","module":"m","package":"p","installed_version":"1.0.0","file":"go.mod","line":4}]}</script>`
	reportB := `<script id="sca-findings-data">{"findings":[{"severity":"HIGH","osv_id":"OSV-1","module":"m","package":"p","installed_version":"1.0.0","file":"go.mod","line":44}]}</script>`
	reportC := `<script id="sca-findings-data">{"findings":[{"severity":"HIGH","osv_id":"OSV-1","module":"m","package":"p","installed_version":"2.0.0","file":"go.mod","line":4}]}</script>`
	a, ok := ParseFindingsReport(EVIDENCE_SCA, "go_sca", reportA)
	if !ok || len(a) != 1 {
		t.Fatalf("parse A: ok=%v len=%d", ok, len(a))
	}
	b, _ := ParseFindingsReport(EVIDENCE_SCA, "go_sca", reportB)
	c, _ := ParseFindingsReport(EVIDENCE_SCA, "go_sca", reportC)
	if a[0].Fingerprint != b[0].Fingerprint {
		t.Fatal("SCA line change should not change fingerprint")
	}
	if a[0].Fingerprint == c[0].Fingerprint {
		t.Fatal("SCA installed_version change should change fingerprint")
	}
}

func TestParseFindingsReportRejectsMissingAnchor(t *testing.T) {
	if _, ok := ParseFindingsReport(EVIDENCE_SAST, "go_sast", `<html>no data</html>`); ok {
		t.Fatal("missing report anchor must be rejected")
	}
	if _, ok := ParseFindingsReport(EVIDENCE_SBOM, "trivy", `{"findings":[]}`); ok {
		t.Fatal("unsupported kind must not parse as a finding snapshot")
	}
}

func TestImageScanFingerprintUsesPackageAndTargetNotFixedVersion(t *testing.T) {
	report := `<script id="image-scan-data">{"findings":[{"severity":"CRITICAL","vulnerability_id":"CVE-1","pkg_name":"openssl","installed_version":"1.0","fixed_version":"","target":"app/usr/lib"}]}</script>`
	items, ok := ParseFindingsReport(EVIDENCE_IMAGE_SCAN, "trivy", report)
	if !ok || len(items) != 1 {
		t.Fatalf("parse image report: ok=%v len=%d", ok, len(items))
	}
	if items[0].Fingerprint == "" || items[0].Kind != EVIDENCE_IMAGE_SCAN {
		t.Fatalf("bad image finding: %+v", items[0])
	}
	report2 := strings.Replace(report, `"fixed_version":""`, `"fixed_version":"1.0.1"`, 1)
	items2, _ := ParseFindingsReport(EVIDENCE_IMAGE_SCAN, "trivy", report2)
	if items[0].Fingerprint != items2[0].Fingerprint {
		t.Fatal("fixed_version must not change image finding fingerprint")
	}
	report3 := strings.Replace(report, `"installed_version":"1.0"`, `"installed_version":"1.1"`, 1)
	items3, _ := ParseFindingsReport(EVIDENCE_IMAGE_SCAN, "trivy", report3)
	if items[0].Fingerprint == items3[0].Fingerprint {
		t.Fatal("installed_version change must change image finding fingerprint")
	}
}

func TestFindingsFromPluginMetrics(t *testing.T) {
	metrics := map[string]any{
		"tool": "gosec",
		"findings": []any{map[string]any{
			"severity": "HIGH", "rule_id": "r1", "file": "a.go", "line": float64(7), "code": "x := 1",
		}},
	}
	got, ok := FindingsFromPluginMetrics(EVIDENCE_SAST, metrics)
	if !ok || len(got) != 1 || got[0].Fingerprint == "" || got[0].Line != 7 || got[0].Tool != "gosec" {
		t.Fatalf("unexpected plugin findings: ok=%v got=%+v", ok, got)
	}
	if got[0].Fingerprint != SastFindingFingerprint("gosec", "r1", "a.go", "x := 1") {
		t.Fatalf("fingerprint should be computed by core, got %q", got[0].Fingerprint)
	}
	if _, ok := FindingsFromPluginMetrics(EVIDENCE_SBOM, metrics); ok {
		t.Fatal("unsupported finding kind must be rejected")
	}
}
