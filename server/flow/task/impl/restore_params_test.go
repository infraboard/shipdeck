package impl

import (
	"testing"

	"github.com/infraboard/shipdeck/server/flow/task"
)

func TestRestoreSecretInputParamsTemplate_KeepsResolvedNonSecrets(t *testing.T) {
	tk := task.NewTask(task.NewTaskSpec())
	tk.InputParamsTemplate = map[string]string{
		"image":     "${image}",
		"digest":    "${push.image_digest}",
		"dry_run":   "${dry_run}",
		"api_token": "${devops_api_token.value}",
	}
	tk.InputParams = map[string]string{
		"image":     "127.0.0.1:5001/demo:tag",
		"digest":    "sha256:abc",
		"dry_run":   "false",
		"api_token": "plaintext-secret",
	}

	restoreSecretInputParamsTemplate(tk)

	if got := tk.InputParams["image"]; got != "127.0.0.1:5001/demo:tag" {
		t.Fatalf("image should stay resolved, got %q", got)
	}
	if got := tk.InputParams["digest"]; got != "sha256:abc" {
		t.Fatalf("digest should stay resolved, got %q", got)
	}
	if got := tk.InputParams["dry_run"]; got != "false" {
		t.Fatalf("dry_run should stay resolved, got %q", got)
	}
	if got := tk.InputParams["api_token"]; got != "${devops_api_token.value}" {
		t.Fatalf("api_token should restore to template, got %q", got)
	}
}
