package main

import (
	"strings"
	"testing"
)

func TestParseJacocoXML(t *testing.T) {
	xml := `<?xml version="1.0"?>
<report name="demo">
  <counter type="INSTRUCTION" missed="50" covered="50"/>
  <counter type="BRANCH" missed="2" covered="8"/>
  <counter type="LINE" missed="10" covered="90"/>
</report>`
	m, err := parseJacocoXML(strings.NewReader(xml))
	if err != nil {
		t.Fatal(err)
	}
	if m.LineRate < 0.89 || m.LineRate > 0.91 {
		t.Fatalf("line=%v", m.LineRate)
	}
	if m.BranchRate < 0.79 || m.BranchRate > 0.81 {
		t.Fatalf("branch=%v", m.BranchRate)
	}
}
