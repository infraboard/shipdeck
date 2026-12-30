package artifact

import "testing"

func TestParseSBOMComponentsFromProductHTML(t *testing.T) {
	html := `<html><script type="application/json" id="sbom-data">{"format":"cyclonedx","component_count":2,"components":[{"name":"openssl","version":"3.0.0","type":"library","purl":"pkg:generic/openssl@3.0.0"}]}</script></html>`
	got, ok := ParseSBOMComponents(html)
	if !ok || len(got) != 1 || got[0].Name != "openssl" || got[0].Version != "3.0.0" {
		t.Fatalf("unexpected parse: ok=%v got=%+v", ok, got)
	}
}

func TestParseSBOMComponentsFromCycloneDXWithSupplierAndHash(t *testing.T) {
	text := `{"bomFormat":"CycloneDX","specVersion":"1.5","components":[{"name":"a","version":"1.0","purl":"pkg:generic/a@1.0","supplier":{"name":"acme"},"hashes":[{"content":"abc"}]},{"name":"a","version":"1.0","purl":"pkg:generic/a@1.0"}]}`
	got, ok := ParseSBOMComponents(text)
	if !ok || len(got) != 1 {
		t.Fatalf("unexpected parse: ok=%v got=%+v", ok, got)
	}
	if got[0].Supplier != "acme" || len(got[0].Hashes) != 1 {
		t.Fatalf("missing supplier/hash: %+v", got[0])
	}
}

func TestParseSBOMComponentsFromSPDX(t *testing.T) {
	got, ok := ParseSBOMComponents(`{"spdxVersion":"SPDX-2.3","packages":[{"name":"b","versionInfo":"2.0"}]}`)
	if !ok || len(got) != 1 || got[0].Name != "b" || got[0].Version != "2.0" {
		t.Fatalf("unexpected parse: ok=%v got=%+v", ok, got)
	}
	if _, ok := ParseSBOMComponents(`<html>not a sbom</html>`); ok {
		t.Fatal("non-SBOM HTML must be rejected")
	}
}

func TestSBOMComponentsFromPluginMetrics(t *testing.T) {
	metrics := map[string]any{
		"component_count": float64(1),
		"components":      []any{map[string]any{"name": "openssl", "version": "3.0", "purl": "pkg:generic/openssl@3.0"}},
	}
	got, ok := SBOMComponentsFromPluginMetrics(metrics)
	if !ok || len(got) != 1 || got[0].Name != "openssl" || got[0].Version != "3.0" {
		t.Fatalf("unexpected plugin components: ok=%v got=%+v", ok, got)
	}
	if _, ok := SBOMComponentsFromPluginMetrics(map[string]any{"component_count": 0}); ok {
		t.Fatal("missing components key must be rejected")
	}
}
