package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestParseTrivyConfigCounts(t *testing.T) {
	raw := []byte(`{"Results":[{"Target":"main.tf","Misconfigurations":[{"Severity":"HIGH"},{"Severity":"HIGH"},{"Severity":"LOW"}]},{"Target":"iam.tf","Misconfigurations":[{"Severity":"CRITICAL"}]}]}`)
	got, target, err := parseTrivyConfig(raw)
	if err != nil || got["HIGH"] != 2 || got["LOW"] != 1 || got["CRITICAL"] != 1 || target != "main.tf,iam.tf" {
		t.Fatalf("unexpected counts: %+v target=%q err=%v", got, target, err)
	}
	if _, _, err := parseTrivyConfig([]byte(`{"Results":[]}`)); err == nil {
		t.Fatal("empty scan must not silently emit zero findings")
	}
}

func TestPlanDigestAndChanges(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "plan.json")
	if err := os.WriteFile(p, []byte(`{"resource_changes":[{},{}]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	digest, n, err := planDigestAndChanges(p)
	if err != nil || n != 2 || len(digest) != len("sha256:")+64 {
		t.Fatalf("unexpected plan result: digest=%q n=%d err=%v", digest, n, err)
	}
}
