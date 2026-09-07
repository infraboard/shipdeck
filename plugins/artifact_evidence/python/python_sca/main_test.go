package main
import ("strings"; "testing")
func TestParsePipAuditObj(t *testing.T) {
	raw := `{"dependencies":[{"name":"requests","vulns":[{"id":"GHSA-1"},{"id":"GHSA-2"}]},{"name":"urllib3","vulns":[]}]}`
	m, err := parsePipAuditJSON(strings.NewReader(raw))
	if err != nil { t.Fatal(err) }
	if m.Medium != 2 || m.ComponentCount != 2 { t.Fatalf("%+v", m) }
}
