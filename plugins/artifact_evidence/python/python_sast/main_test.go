package main
import ("strings"; "testing")
func TestParseBandit(t *testing.T) {
	raw := `{"results":[{"issue_severity":"HIGH"},{"issue_severity":"LOW"},{"issue_severity":"MEDIUM"}]}`
	m, err := parseBanditJSON(strings.NewReader(raw))
	if err != nil { t.Fatal(err) }
	if m.FindingsCount != 3 || m.High != 1 || m.Medium != 1 || m.Low != 1 { t.Fatalf("%+v", m) }
}
