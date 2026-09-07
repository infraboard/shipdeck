package main

import (
	"strings"
	"testing"
)

func TestParseSurefireXML(t *testing.T) {
	xml := `<?xml version="1.0"?>
<testsuite name="Demo" tests="5" failures="1" errors="1" skipped="1" time="1.5">
</testsuite>`
	m, err := parseSurefireXML(strings.NewReader(xml))
	if err != nil {
		t.Fatal(err)
	}
	if m.Total != 5 || m.Failed != 2 || m.Skipped != 1 || m.Passed != 2 {
		t.Fatalf("%+v", m)
	}
	if m.status() != "failed" {
		t.Fatal(m.status())
	}
}
