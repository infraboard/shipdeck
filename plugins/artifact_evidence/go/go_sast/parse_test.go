package main

import (
	"strings"
	"testing"
)

func TestParseGosecJSON(t *testing.T) {
	in := `{
  "Issues": [
    {"severity": "HIGH"},
    {"severity": "MEDIUM"},
    {"severity": "LOW"},
    {"severity": "HIGH"}
  ],
  "Stats": {"found": 4}
}`
	m, err := parseGosecJSON(strings.NewReader(in))
	if err != nil {
		t.Fatal(err)
	}
	if m.FindingsCount != 4 || m.High != 2 || m.Medium != 1 || m.Low != 1 {
		t.Fatalf("got %+v", m)
	}
}
