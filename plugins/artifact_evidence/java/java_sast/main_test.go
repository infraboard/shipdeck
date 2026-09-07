package main

import (
	"strings"
	"testing"
)

func TestParseSpotBugsXML(t *testing.T) {
	xml := `<?xml version="1.0"?>
<BugCollection>
  <BugInstance type="SQL" priority="1" category="SECURITY"/>
  <BugInstance type="NP" priority="2" category="CORRECTNESS"/>
  <BugInstance type="DLS" priority="3" category="STYLE"/>
  <BugInstance type="UC" priority="4" category="STYLE"/>
</BugCollection>`
	m, err := parseSpotBugsXML(strings.NewReader(xml))
	if err != nil {
		t.Fatal(err)
	}
	if m.FindingsCount != 4 || m.Critical != 1 || m.High != 1 || m.Medium != 1 || m.Low != 1 {
		t.Fatalf("%+v", m)
	}
}
