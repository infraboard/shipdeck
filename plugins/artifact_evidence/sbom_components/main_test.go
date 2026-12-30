package main

import "testing"

func TestParseSBOMComponentsFromHTML(t *testing.T) {
	html := `<script id="sbom-data">{"component_count":1,"components":[{"name":"openssl","version":"3.0","purl":"pkg:generic/openssl@3.0","supplier":{"name":"acme"},"hashes":[{"content":"abc"}]}]}</script>`
	got, ok := parseSBOMComponents(html)
	if !ok || len(got) != 1 || got[0].Name != "openssl" || got[0].Supplier != "acme" || len(got[0].Hashes) != 1 {
		t.Fatalf("unexpected parse: ok=%v got=%+v", ok, got)
	}
	if _, ok := parseSBOMComponents(`<html>no sbom</html>`); ok {
		t.Fatal("non-SBOM HTML should be rejected")
	}
}

func TestParseSBOMComponentsFromSPDX(t *testing.T) {
	got, ok := parseSBOMComponents(`{"spdxVersion":"SPDX-2.3","packages":[{"name":"b","versionInfo":"2.0"}]}`)
	if !ok || len(got) != 1 || got[0].Name != "b" {
		t.Fatalf("unexpected SPDX parse: ok=%v got=%+v", ok, got)
	}
}
