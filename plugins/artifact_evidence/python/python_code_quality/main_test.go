package main
import ("strings"; "testing")
func TestParseRuff(t *testing.T) {
	raw := `[{"code":"E501","message":"line too long","filename":"a.py"},{"code":"F401","message":"unused","filename":"b.py"}]`
	m, err := parseRuffJSON(strings.NewReader(raw))
	if err != nil { t.Fatal(err) }
	if m.SmellCount != 2 || m.Rating != "B" { t.Fatalf("%+v", m) }
}
