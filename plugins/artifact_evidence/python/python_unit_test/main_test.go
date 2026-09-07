package main
import ("strings"; "testing")
func TestParseJUnit(t *testing.T) {
	raw := `<?xml version="1.0"?><testsuite tests="4" failures="1" errors="0" skipped="1" time="0.5"></testsuite>`
	m, err := parseJUnitXML(strings.NewReader(raw))
	if err != nil { t.Fatal(err) }
	if m.Total != 4 || m.Failed != 1 || m.Skipped != 1 || m.Passed != 2 { t.Fatalf("%+v", m) }
}
