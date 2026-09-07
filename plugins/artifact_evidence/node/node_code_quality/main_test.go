package main
import ("strings"; "testing")
func TestParseESLintJSON(t *testing.T) {
	raw := `[{"filePath":"a.js","messages":[{"ruleId":"semi","severity":2},{"ruleId":"no-unused","severity":1}]}]`
	m, err := parseESLintJSON(strings.NewReader(raw))
	if err != nil { t.Fatal(err) }
	if m.SmellCount != 2 || m.GateStatus != "failed" { t.Fatalf("%+v", m) }
}
