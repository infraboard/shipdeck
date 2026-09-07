package main

import ("strings"; "testing")

func TestParseJestJSON(t *testing.T) {
	raw := `{"numTotalTests":5,"numPassedTests":3,"numFailedTests":1,"numPendingTests":1,"testResults":[{"startTime":0,"endTime":1500}]}`
	m, err := parseUnitReport(strings.NewReader(raw))
	if err != nil { t.Fatal(err) }
	if m.Total != 5 || m.Passed != 3 || m.Failed != 1 || m.Skipped != 1 || m.DurationMs != 1500 {
		t.Fatalf("%+v", m)
	}
}
