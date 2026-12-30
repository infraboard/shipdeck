package main

import "testing"

func TestExtractFindingsFromSASTAnchor(t *testing.T) {
	text := `<script id="sast-findings-data">{"tool":"gosec","findings":[{"severity":"HIGH","rule_id":"r1","file":"a.go","line":3,"code":"x"}]}</script>`
	got, tool, ok := extractFindings("sast", "sast-findings-data", text)
	if !ok || len(got) != 1 || tool != "gosec" {
		t.Fatalf("unexpected: ok=%v tool=%q got=%+v", ok, tool, got)
	}
	if _, _, ok := extractFindings("sast", "sast-findings-data", `<html>no data</html>`); ok {
		t.Fatal("missing anchor must fail")
	}
}
