package main

import (
	"strings"
	"testing"
)

func TestParseJacocoXML(t *testing.T) {
	xml := `<?xml version="1.0"?>
<report name="demo">
  <package name="com/example">
    <sourcefile name="Foo.java">
      <line nr="10" mi="0" ci="5" mb="0" cb="0"/>
      <line nr="11" mi="3" ci="0" mb="0" cb="0"/>
    </sourcefile>
  </package>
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
	if !m.Hits["com/example/Foo.java"][10] {
		t.Fatalf("line 10 should be covered: %#v", m.Hits)
	}
	if m.Hits["com/example/Foo.java"][11] {
		t.Fatalf("line 11 should be uncovered")
	}
	if !m.Hits["src/main/java/com/example/Foo.java"][10] {
		t.Fatalf("expected src/main/java alias")
	}
}
