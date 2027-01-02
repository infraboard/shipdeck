package artifact

import "testing"

func sastFromRows(rows ...map[string]any) []Finding {
	raw := make([]any, 0, len(rows))
	for _, r := range rows {
		raw = append(raw, r)
	}
	return FindingsFromSastPayload(map[string]any{"findings": raw}, "go_sast")
}

func TestFindingFingerprintIgnoresLineAndNormalizesCode(t *testing.T) {
	a := sastFromRows(map[string]any{"severity": "HIGH", "rule_id": "go-1", "file": "./a.go", "line": 10, "code": "if x { return err }"})
	b := sastFromRows(map[string]any{"severity": "HIGH", "rule_id": "go-1", "file": "a.go", "line": 98, "code": "  if   x { return err }\r\n"})
	if len(a) != 1 || len(b) != 1 {
		t.Fatalf("unexpected rows: %d %d", len(a), len(b))
	}
	if a[0].Fingerprint != b[0].Fingerprint {
		t.Fatalf("line move changed fingerprint: %s != %s", a[0].Fingerprint, b[0].Fingerprint)
	}
	if a[0].Line == b[0].Line {
		t.Fatal("test fixture should keep different line numbers")
	}
	c := sastFromRows(map[string]any{"severity": "HIGH", "rule_id": "go-1", "file": "a.go", "line": 10, "code": "if y { return err }"})
	if c[0].Fingerprint == a[0].Fingerprint {
		t.Fatal("changed code should change fingerprint")
	}
}

func TestScaFingerprintUsesVersionNotLine(t *testing.T) {
	row := func(line int, version string) map[string]any {
		return map[string]any{"severity": "HIGH", "osv_id": "OSV-1", "module": "m", "package": "p", "installed_version": version, "file": "go.mod", "line": line}
	}
	a := FindingsFromScaPayload(map[string]any{"findings": []any{row(4, "1.0.0")}}, "go_sca")
	b := FindingsFromScaPayload(map[string]any{"findings": []any{row(44, "1.0.0")}}, "go_sca")
	c := FindingsFromScaPayload(map[string]any{"findings": []any{row(4, "2.0.0")}}, "go_sca")
	if a[0].Fingerprint != b[0].Fingerprint {
		t.Fatal("SCA line change should not change fingerprint")
	}
	if a[0].Fingerprint == c[0].Fingerprint {
		t.Fatal("SCA installed_version change should change fingerprint")
	}
}

func TestImageScanFingerprintUsesPackageAndTargetNotFixedVersion(t *testing.T) {
	row := func(version, fixed string) map[string]any {
		return map[string]any{"severity": "CRITICAL", "vulnerability_id": "CVE-1", "pkg_name": "openssl", "installed_version": version, "fixed_version": fixed, "target": "app/usr/lib"}
	}
	a := FindingsFromImageScanPayload(map[string]any{"findings": []any{row("1.0", "")}}, "trivy")
	b := FindingsFromImageScanPayload(map[string]any{"findings": []any{row("1.0", "1.0.1")}}, "trivy")
	c := FindingsFromImageScanPayload(map[string]any{"findings": []any{row("1.1", "")}}, "trivy")
	if a[0].Fingerprint != b[0].Fingerprint {
		t.Fatal("fixed_version must not change image finding fingerprint")
	}
	if a[0].Fingerprint == c[0].Fingerprint {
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
