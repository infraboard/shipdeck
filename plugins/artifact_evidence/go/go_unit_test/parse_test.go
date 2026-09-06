package main

import (
	"strings"
	"testing"
)

func TestParseGoTestJSON(t *testing.T) {
	in := `
{"Action":"run","Package":"example.com/x","Test":"TestA"}
{"Action":"pass","Package":"example.com/x","Test":"TestA","Elapsed":0.01}
{"Action":"run","Package":"example.com/x","Test":"TestB"}
{"Action":"fail","Package":"example.com/x","Test":"TestB","Elapsed":0.02}
{"Action":"run","Package":"example.com/x","Test":"TestC"}
{"Action":"skip","Package":"example.com/x","Test":"TestC","Elapsed":0}
{"Action":"fail","Package":"example.com/x","Elapsed":0.05}
`
	m, err := parseGoTestJSON(strings.NewReader(in))
	if err != nil {
		t.Fatal(err)
	}
	if m.Total != 3 || m.Passed != 1 || m.Failed != 1 || m.Skipped != 1 {
		t.Fatalf("got %+v", m)
	}
	if m.PassRate < 0.33 || m.PassRate > 0.34 {
		t.Fatalf("pass_rate=%v", m.PassRate)
	}
	if m.status() != "failed" {
		t.Fatalf("status=%s", m.status())
	}
}
