package main
import ("strings"; "testing")
func TestParseCoverageXML(t *testing.T) {
	raw := `<?xml version="1.0"?><coverage line-rate="0.82" branch-rate="0.71"></coverage>`
	m, err := parseCoverageXML(strings.NewReader(raw))
	if err != nil { t.Fatal(err) }
	if m.LineRate != 0.82 || m.BranchRate != 0.71 { t.Fatalf("%+v", m) }
}
