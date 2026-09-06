package apprelease_test

import (
	"testing"

	"github.com/infraboard/shipdeck/server/mdeploy/apprelease"
)

func TestNormalizeApprovalProvider(t *testing.T) {
	t.Parallel()
	if apprelease.NormalizeApprovalProvider("") != apprelease.APPROVAL_PROVIDER_BUILTIN {
		t.Fatal("empty")
	}
	if apprelease.NormalizeApprovalProvider("WEBHOOK") != apprelease.APPROVAL_PROVIDER_WEBHOOK {
		t.Fatal("webhook")
	}
	if apprelease.NormalizeApprovalProvider("feishu") != apprelease.APPROVAL_PROVIDER_BUILTIN {
		t.Fatal("unknown falls back builtin")
	}
}

func TestAssertWebhookProviderReady(t *testing.T) {
	t.Parallel()
	if err := apprelease.AssertWebhookProviderReady(apprelease.APPROVAL_PROVIDER_BUILTIN, ""); err != nil {
		t.Fatal(err)
	}
	if err := apprelease.AssertWebhookProviderReady(apprelease.APPROVAL_PROVIDER_WEBHOOK, ""); err == nil {
		t.Fatal("want secret required")
	}
	if err := apprelease.AssertWebhookProviderReady(apprelease.APPROVAL_PROVIDER_WEBHOOK, "s3cret"); err != nil {
		t.Fatal(err)
	}
}

func TestMatchWebhookSecret(t *testing.T) {
	t.Parallel()
	if !apprelease.MatchWebhookSecret("abc", "abc") {
		t.Fatal("match")
	}
	if apprelease.MatchWebhookSecret("abc", "abd") {
		t.Fatal("mismatch")
	}
	if apprelease.MatchWebhookSecret("", "abc") {
		t.Fatal("empty")
	}
}
