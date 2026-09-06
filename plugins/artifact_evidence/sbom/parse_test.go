package main

import (
	"strings"
	"testing"
)

func TestParseCycloneDX(t *testing.T) {
	in := `{"bomFormat":"CycloneDX","specVersion":"1.5","components":[{"name":"a"},{"name":"b"}]}`
	m, err := parseSbomJSON(strings.NewReader(in), "")
	if err != nil {
		t.Fatal(err)
	}
	if m.Format != "cyclonedx" || m.ComponentCount != 2 {
		t.Fatalf("got %+v", m)
	}
}

func TestParseSPDX(t *testing.T) {
	in := `{"spdxVersion":"SPDX-2.3","packages":[{"name":"a"}]}`
	m, err := parseSbomJSON(strings.NewReader(in), "")
	if err != nil {
		t.Fatal(err)
	}
	if m.Format != "spdx" || m.ComponentCount != 1 {
		t.Fatalf("got %+v", m)
	}
}
