package assistant

import "testing"

func TestParseImageScanPayloadFromHTML(t *testing.T) {
	html := `<html><body><script type="application/json" id="image-scan-data">
{"target_image":"demo:1","critical":1,"high":1,"findings":[{"severity":"CRITICAL","vulnerability_id":"CVE-1","pkg_name":"openssl","fixed_version":"1.1","fix_hint":"升级"}],"package_fixes":[{"pkg_name":"openssl","severity_max":"CRITICAL","vuln_count":1,"fixed_version":"1.1","fix_hint":"升级 openssl"}]}
</script></body></html>`
	m, ok := parseImageScanPayload(html)
	if !ok {
		t.Fatal("parse")
	}
	if m["target_image"] != "demo:1" {
		t.Fatalf("%v", m["target_image"])
	}
}

func TestFetchImageFindingsFilters(t *testing.T) {
	in := &ListImageFindingsRequest{EvidenceID: "e1", Limit: 0, Severities: "critical,high", OnlyFixable: true}
	in.Normalize()
	if in.Limit != 80 || in.Severities != "CRITICAL,HIGH" {
		t.Fatalf("%+v", in)
	}
}

func TestParseSastFindingsPayloadFromHTML(t *testing.T) {
	html := `<html><body><script type="application/json" id="sast-findings-data">
{"tool":"gosec","high":1,"findings":[{"severity":"HIGH","rule_id":"G104","file":"a.go","line":10,"fix_hint":"处理 error"}],"rule_fixes":[{"rule_id":"G104","severity_max":"HIGH","count":1,"fix_hint":"处理 error"}]}
</script></body></html>`
	m, ok := parseSastFindingsPayload(html)
	if !ok {
		t.Fatal("parse")
	}
	if m["tool"] != "gosec" {
		t.Fatalf("%v", m["tool"])
	}
}

func TestListSastFindingsNormalize(t *testing.T) {
	in := &ListSastFindingsRequest{EvidenceID: "e1", Limit: 0, Severities: "high,medium"}
	in.Normalize()
	if in.Limit != 80 || in.Severities != "HIGH,MEDIUM" || in.MaxRuleFixes != 40 {
		t.Fatalf("%+v", in)
	}
}

func TestParseScaFindingsPayloadFromHTML(t *testing.T) {
	html := `<html><body><script type="application/json" id="sca-findings-data">
{"tool":"govulncheck","high":1,"findings":[{"severity":"HIGH","osv_id":"GO-1","module":"a","fixed_version":"v2","fix_hint":"升级"}],"module_fixes":[{"module":"a","severity_max":"HIGH","vuln_count":1,"fixed_version":"v2","fix_hint":"升级"}]}
</script></body></html>`
	m, ok := parseScaFindingsPayload(html)
	if !ok {
		t.Fatal("parse")
	}
	if m["tool"] != "govulncheck" {
		t.Fatalf("%v", m["tool"])
	}
}

func TestListScaFindingsNormalize(t *testing.T) {
	in := &ListScaFindingsRequest{EvidenceID: "e1", Limit: 0, Severities: "critical,high", OnlyFixable: true}
	in.Normalize()
	if in.Limit != 80 || in.Severities != "CRITICAL,HIGH" || in.MaxModuleFixes != 40 {
		t.Fatalf("%+v", in)
	}
}
