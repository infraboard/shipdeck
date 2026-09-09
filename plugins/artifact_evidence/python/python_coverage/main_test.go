package main

import (
	"strings"
	"testing"
)

func TestParseCoverageXML(t *testing.T) {
	raw := `<?xml version="1.0"?><coverage line-rate="0.82" branch-rate="0.71">
  <packages>
    <package>
      <classes>
        <class filename="pkg/foo.py">
          <lines>
            <line number="10" hits="2"/>
            <line number="11" hits="0"/>
          </lines>
        </class>
      </classes>
    </package>
  </packages>
</coverage>`
	m, err := parseCoverageXML(strings.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	if m.LineRate != 0.82 || m.BranchRate != 0.71 {
		t.Fatalf("%+v", m)
	}
	if !m.Hits["pkg/foo.py"][10] {
		t.Fatalf("line 10 covered: %#v", m.Hits)
	}
	if m.Hits["pkg/foo.py"][11] {
		t.Fatalf("line 11 uncovered")
	}
}
