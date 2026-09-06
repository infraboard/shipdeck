package main

import (
	"strings"
	"testing"
)

func TestParseGolangCIJSON(t *testing.T) {
	in := `{
  "Issues": [
    {"FromLinter": "errcheck"},
    {"FromLinter": "errcheck"},
    {"FromLinter": "staticcheck"}
  ]
}`
	m, err := parseGolangCIJSON(strings.NewReader(in))
	if err != nil {
		t.Fatal(err)
	}
	if m.SmellCount != 3 || m.Score != 97 || m.Rating != "B" || m.GateStatus != "failed" {
		t.Fatalf("got %+v", m)
	}
}
