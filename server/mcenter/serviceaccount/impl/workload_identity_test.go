package impl

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestLookupWorkloadBinding(t *testing.T) {
	t.Setenv("SHIPDECK_OIDC_WORKLOAD_BINDINGS", `{"system:serviceaccount:shipdeck-system:shipdeck-agent":{"namespace":"default","service_account_id":9}}`)
	ns, id := lookupWorkloadBinding("system:serviceaccount:shipdeck-system:shipdeck-agent")
	if ns != "default" || id != 9 {
		t.Fatalf("binding mismatch: %q %d", ns, id)
	}
	if ns, id := lookupWorkloadBinding("other"); ns != "" || id != 0 {
		t.Fatal("unknown subject must not bind")
	}
}

func TestVerifyWorkloadOIDCUsesVaultAndExtractsSubject(t *testing.T) {
	payload, _ := json.Marshal(map[string]any{"sub": "system:serviceaccount:shipdeck-system:shipdeck-agent"})
	jwt := "e30." + base64.RawURLEncoding.EncodeToString(payload) + ".sig"
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v1/auth/jwt/login":
			_, _ = w.Write([]byte(`{"auth":{"client_token":"vault-temp"}}`))
		case "/v1/auth/token/revoke-self":
			if r.Header.Get("X-Vault-Token") != "vault-temp" {
				t.Fatal("revoke used wrong token")
			}
			w.WriteHeader(204)
		default:
			t.Fatalf("unexpected Vault path %s", r.URL.Path)
		}
	}))
	defer ts.Close()
	t.Setenv("SHIPDECK_OIDC_VAULT_ADDR", ts.URL)
	t.Setenv("SHIPDECK_OIDC_VAULT_ROLE", "shipdeck-agent")
	sub, err := verifyWorkloadOIDC(context.Background(), jwt)
	if err != nil || sub != "system:serviceaccount:shipdeck-system:shipdeck-agent" {
		t.Fatalf("unexpected subject=%q err=%v", sub, err)
	}
}
