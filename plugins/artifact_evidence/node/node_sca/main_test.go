package main
import ("strings"; "testing")
func TestParseNpmAudit(t *testing.T) {
	raw := `{"metadata":{"vulnerabilities":{"info":0,"low":1,"moderate":2,"high":3,"critical":1},"dependencies":42}}`
	m, err := parseNpmAuditJSON(strings.NewReader(raw))
	if err != nil { t.Fatal(err) }
	if m.Critical != 1 || m.High != 3 || m.Medium != 2 || m.Low != 1 || m.ComponentCount != 42 {
		t.Fatalf("%+v", m)
	}
}
