package assistant_test

import (
	"context"
	"testing"

	"github.com/infraboard/shipdeck/server/ai/assistant"
	"github.com/infraboard/shipdeck/server/mcenter/token"
)

func apiKeyCtx(ns string) context.Context {
	tk := &token.Token{
		NamespaceName: ns,
		Source:        token.SOURCE_API,
		Extras: map[string]string{
			token.EXTRA_CREDENTIAL_KIND: token.CREDENTIAL_KIND_API_TOKEN,
		},
	}
	return context.WithValue(context.Background(), token.CTX_TOKEN_KEY, tk)
}

func TestEnforceAPIKeyNamespace_Mismatch(t *testing.T) {
	ns := "ns-b"
	err := assistant.EnforceAPIKeyNamespace(apiKeyCtx("ns-a"), &ns)
	if err == nil {
		t.Fatal("expected mismatch error")
	}
}

func TestEnforceAPIKeyNamespace_FillEmpty(t *testing.T) {
	ns := ""
	if err := assistant.EnforceAPIKeyNamespace(apiKeyCtx("ns-a"), &ns); err != nil {
		t.Fatal(err)
	}
	if ns != "ns-a" {
		t.Fatalf("got %q", ns)
	}
}

func TestEnforceAPIKeyNamespace_UserSessionSkipped(t *testing.T) {
	tk := &token.Token{NamespaceName: "ns-a"}
	ctx := context.WithValue(context.Background(), token.CTX_TOKEN_KEY, tk)
	ns := "ns-b"
	if err := assistant.EnforceAPIKeyNamespace(ctx, &ns); err != nil {
		t.Fatal(err)
	}
	if ns != "ns-b" {
		t.Fatalf("user session should keep requested ns, got %q", ns)
	}
}
