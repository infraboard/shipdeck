package impl

import (
	"testing"

	"github.com/infraboard/shipdeck/server/flow/secret"
	"github.com/infraboard/shipdeck/server/mcenter/user"
)

func TestSanitizeSecretNamePart(t *testing.T) {
	cases := map[string]string{
		"GitHub-Actions": "github_actions",
		"sa.demo.ci":     "sa_demo_ci",
		"@@@":            "x",
		"A B":            "a_b",
	}
	for in, want := range cases {
		if got := sanitizeSecretNamePart(in); got != want {
			t.Fatalf("sanitize(%q)=%q want %q", in, got, want)
		}
	}
}

func TestBuildLinkedSecretName(t *testing.T) {
	u := &user.User{}
	u.NickName = "CI Bot"
	u.UserName = "sa.demo.ci"
	got := buildLinkedSecretName(u, "github-actions", secret.DOMAIN_DELIVERY)
	want := "sa_ci_bot_key_github_actions"
	if got != want {
		t.Fatalf("delivery got %q want %q", got, want)
	}
	gotOps := buildLinkedSecretName(u, "github-actions", secret.DOMAIN_OPS)
	wantOps := "sa_ci_bot_key_github_actions_ops"
	if gotOps != wantOps {
		t.Fatalf("ops got %q want %q", gotOps, wantOps)
	}
}
