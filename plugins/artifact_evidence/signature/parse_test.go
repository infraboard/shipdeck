package main

import (
	"strings"
	"testing"
)

func TestParseSignatureJSON(t *testing.T) {
	in := `{"scheme":"cosign","identity":"ci@example","verified":true}`
	m, err := parseSignatureJSON(strings.NewReader(in))
	if err != nil {
		t.Fatal(err)
	}
	if !m.Verified || m.Identity != "ci@example" || m.Scheme != "cosign" {
		t.Fatalf("got %+v", m)
	}
}
