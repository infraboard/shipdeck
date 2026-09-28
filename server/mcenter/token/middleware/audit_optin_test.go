package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/emicklei/go-restful/v3"
	"github.com/infraboard/shipdeck/server/mcenter/endpoint"
	"github.com/infraboard/shipdeck/server/mcenter/token"
)

func TestShouldOptInReadAudit(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	r := restful.NewRequest(req)

	route := &endpoint.RouteEntry{OpenToAPIKey: true}
	if shouldOptInReadAudit(r, route) {
		t.Fatal("expected false without token")
	}

	tk := token.NewToken()
	tk.Source = token.SOURCE_API
	tk.Extras = map[string]string{
		token.EXTRA_CREDENTIAL_KIND: token.CREDENTIAL_KIND_API_TOKEN,
		token.EXTRA_AUDIT_READS:     "true",
	}
	req = req.WithContext(context.WithValue(req.Context(), token.CTX_TOKEN_KEY, tk))
	r = restful.NewRequest(req)

	if !shouldOptInReadAudit(r, route) {
		t.Fatal("expected true with audit_reads key")
	}
	route.OpenToAPIKey = false
	if shouldOptInReadAudit(r, route) {
		t.Fatal("expected false when not open to api key")
	}
}
