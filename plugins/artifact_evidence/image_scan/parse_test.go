package main

import (
	"strings"
	"testing"
)

func TestParseTrivyJSON(t *testing.T) {
	in := `{
  "Results": [
    {
      "Vulnerabilities": [
        {"Severity": "CRITICAL"},
        {"Severity": "HIGH"},
        {"Severity": "HIGH"},
        {"Severity": "LOW"}
      ]
    }
  ]
}`
	m, err := parseTrivyJSON(strings.NewReader(in))
	if err != nil {
		t.Fatal(err)
	}
	if m.Critical != 1 || m.High != 2 || m.Low != 1 {
		t.Fatalf("got %+v", m)
	}
}
