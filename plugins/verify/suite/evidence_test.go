package main

import (
	"strings"
	"testing"
)

func TestEvidenceOmitsSecretsAndMapsSecurity(t *testing.T) {
	t.Parallel()
	body := buildEvidence(runParams{
		Kind:          "security",
		Digest:        "sha256:abc",
		ArtifactID:    "art-1",
		EnvironmentID: "env-1",
		Phase:         "stage",
		TargetURL:     "https://shop.example",
		TargetMode:    "public",
	}, 0, "ok", "abc123")
	if body.MiscKind != "dast" || body.Status != "succeeded" || body.Payload["phase"] != "formal" {
		t.Fatalf("%#v", body)
	}
	gray := buildEvidence(runParams{Kind: "e2e", Phase: "formal", TargetMode: "candidate", EnvironmentType: "prod"}, 0, "ok", "abc")
	if gray.Payload["phase"] != "gray" {
		t.Fatalf("candidate door stored as %v", gray.Payload["phase"])
	}
	raw := body.Summary + body.Digest
	if strings.Contains(raw, "password") {
		t.Fatal(raw)
	}
	missing := missingSecrets([]string{"regression_user"}, map[string]string{"other": "x"})
	if len(missing) != 1 || missing[0] != "regression_user" {
		t.Fatalf("%v", missing)
	}
}

func TestRunCommandExitCode(t *testing.T) {
	dir := t.TempDir()
	code, _, err := runCommand(t.Context(), dir, "exit 3", nil)
	if err != nil || code != 3 {
		t.Fatalf("code=%d err=%v", code, err)
	}
}
