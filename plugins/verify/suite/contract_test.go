package main

import "testing"

func TestParseContractRejectsNestedServicesAndSecretValues(t *testing.T) {
	t.Parallel()
	doc, err := ParseContract([]byte(`
version: 1
tracks:
  e2e:
    command: npm run test:e2e
    needs_url: true
    secrets:
      - regression_user
`))
	if err != nil {
		t.Fatal(err)
	}
	item, ok := LookupTrack(doc, "E2E")
	if !ok || item.Command != "npm run test:e2e" || !item.NeedsURL || item.Secrets[0] != "regression_user" {
		t.Fatalf("%#v %v", item, ok)
	}
	if item.Report != "" {
		t.Fatal("report is optional")
	}
	if _, ok := LookupTrack(doc, "api"); ok {
		t.Fatal("missing kind must not run")
	}
	named, err := ParseContract([]byte("tracks:\n  e2e:\n    command: npm test\n    report: out/playwright.html\n"))
	if err != nil {
		t.Fatal(err)
	}
	if named["e2e"].Report != "out/playwright.html" {
		t.Fatalf("%#v", named["e2e"])
	}
	if _, err := ParseContract([]byte("tracks:\n  e2e:\n    command: npm test\n    report: ../secret.html\n")); err == nil {
		t.Fatal("escaped report path")
	}
	if _, err := ParseContract([]byte("services:\n  pay:\n    tracks: {}\n")); err == nil {
		t.Fatal("nested services")
	}
	if _, err := ParseContract([]byte("tracks:\n  e2e:\n    command: npm test\n    secrets: [\"secret://db\"]\n")); err == nil {
		t.Fatal("secret value")
	}
}

func TestRejectCallerCommand(t *testing.T) {
	t.Parallel()
	if err := rejectCallerCommand("npm test"); err == nil {
		t.Fatal("caller command")
	}
	if err := rejectCallerCommand("  "); err != nil {
		t.Fatal(err)
	}
}
