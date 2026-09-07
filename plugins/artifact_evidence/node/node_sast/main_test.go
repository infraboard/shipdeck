package main
import ("strings"; "testing")
func TestParseSemgrep(t *testing.T) {
	raw := `{"results":[{"extra":{"severity":"ERROR"}},{"extra":{"severity":"WARNING"}}]}`
	m, err := parseSastReport(strings.NewReader(raw))
	if err != nil { t.Fatal(err) }
	if m.FindingsCount != 2 || m.High != 1 || m.Medium != 1 { t.Fatalf("%+v", m) }
}
