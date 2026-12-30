package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/infraboard/shipdeck/plugins/artifact_evidence/common"
)

func TestVerifyVault(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/transit/verify/shipdeck-provenance" || r.Header.Get("X-Vault-Token") != "vault-tok" {
			t.Fatalf("unexpected Vault request")
		}
		var body map[string]string
		_ = json.NewDecoder(r.Body).Decode(&body)
		if body["signature"] != "vault:v1:sig" {
			t.Fatalf("unexpected signature: %q", body["signature"])
		}
		_, _ = w.Write([]byte(`{"data":{"valid":true}}`))
	}))
	defer srv.Close()
	t.Setenv("VAULT_ADDR", srv.URL)
	t.Setenv("VAULT_TOKEN", "vault-tok")
	ok, err := verifyVault("vault:v1:sig", []byte(`{"_type":"x"}`))
	if err != nil || !ok {
		t.Fatalf("verify returned %v err=%v", ok, err)
	}
}

func TestRunDryRunWritesVerifiedEvidence(t *testing.T) {
	dir := t.TempDir()
	att := filepath.Join(dir, "provenance.json")
	_ = os.WriteFile(att, []byte(`{"_type":"https://in-toto.io/Statement/v1","predicateType":"https://slsa.dev/provenance/v1","subject":[{"name":"x","digest":{"sha256":"abc"}}],"predicate":{"buildDefinition":{"buildType":"local"},"runDetails":{"builder":{"id":"b"}}}}`), 0o600)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"data":{"valid":true}}`))
	}))
	defer srv.Close()
	t.Setenv("VAULT_ADDR", srv.URL)
	t.Setenv("VAULT_TOKEN", "vault-tok")
	t.Setenv("attestation_path", att)
	t.Setenv("signature", "vault:v1:sig")
	cfg := common.ReportConfig{ServerURL: "http://127.0.0.1:1", APIToken: "t", ArtifactID: "a1", Digest: "sha256:abc", DryRun: true}
	if err := run(cfg); err != nil {
		t.Fatalf("dry run should succeed: %v", err)
	}
}
