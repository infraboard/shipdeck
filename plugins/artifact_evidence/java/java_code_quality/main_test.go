package main

import (
	"strings"
	"testing"
)

func TestParseCheckstyleXML(t *testing.T) {
	xml := `<?xml version="1.0"?>
<checkstyle version="8.0">
  <file name="A.java">
    <error line="1" severity="error" message="x" source="com.puppycrawl.tools.checkstyle.checks.blocks.NeedBracesCheck"/>
    <error line="2" severity="warning" message="y" source="IndentationCheck"/>
  </file>
</checkstyle>`
	m, err := parseCheckstyleXML(strings.NewReader(xml))
	if err != nil {
		t.Fatal(err)
	}
	if m.SmellCount != 2 || m.GateStatus != "failed" || m.Rating != "B" {
		t.Fatalf("%+v", m)
	}
}
