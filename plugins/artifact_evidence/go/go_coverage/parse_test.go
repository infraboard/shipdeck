package main

import (
	"strings"
	"testing"
)

func TestParseCoverProfile(t *testing.T) {
	in := `mode: set
foo/a.go:1.1,2.2 2 1
foo/b.go:3.1,4.2 3 0
`
	m, err := parseCoverProfile(strings.NewReader(in))
	if err != nil {
		t.Fatal(err)
	}
	// covered 2 / 5 = 0.4
	if m.LineRate < 0.39 || m.LineRate > 0.41 {
		t.Fatalf("line_rate=%v", m.LineRate)
	}
}

func TestParseCoverFunc(t *testing.T) {
	in := `
foo/a.go:		FuncA		80.0%
total:		(statements)		45.2%
`
	m, err := parseCoverFunc(strings.NewReader(in))
	if err != nil {
		t.Fatal(err)
	}
	if m.LineRate < 0.451 || m.LineRate > 0.453 {
		t.Fatalf("line_rate=%v", m.LineRate)
	}
}
