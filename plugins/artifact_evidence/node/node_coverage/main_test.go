package main

import ("strings"; "testing")

func TestParseCoverageSummary(t *testing.T) {
	raw := `{"total":{"lines":{"pct":85.5},"branches":{"pct":70}}}`
	m, err := parseCoverageSummary(strings.NewReader(raw))
	if err != nil { t.Fatal(err) }
	if m.LineRate < 0.85 || m.LineRate > 0.86 || m.BranchRate != 0.7 {
		t.Fatalf("%+v", m)
	}
}
