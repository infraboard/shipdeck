package gateway

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestResolveHealthcheckURL(t *testing.T) {
	cases := []struct {
		admin, health, want string
	}{
		{"http://apisix:9180", "http://apisix:9080/status", "http://apisix:9080/status"},
		{"http://apisix:9180", "/healthz", "http://apisix:9180/healthz"},
		{"http://apisix:9180/apisix/admin", "/apisix/admin/routes", "http://apisix:9180/apisix/admin/routes"},
		{"apisix:9180", "status", "http://apisix:9180/status"},
		{"", "http://x/y", "http://x/y"},
	}
	for _, c := range cases {
		got := ResolveHealthcheckURL(c.admin, c.health)
		if got != c.want {
			t.Fatalf("admin=%q health=%q got=%q want=%q", c.admin, c.health, got, c.want)
		}
	}
}

func TestHTTPHealthcheck(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-API-KEY") != "k" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	}))
	t.Cleanup(srv.Close)

	if err := HTTPHealthcheck(t.Context(), srv.URL+"/h", "k"); err != nil {
		t.Fatal(err)
	}
	if err := HTTPHealthcheck(t.Context(), srv.URL+"/h", "bad"); err == nil {
		t.Fatal("expected unauthorized")
	}
}

func TestApplyProbeLabels(t *testing.T) {
	at := time.Date(2026, 9, 4, 12, 0, 0, 0, time.UTC)
	out := ApplyProbeLabels(map[string]string{"a": "1"}, true, at)
	if out["a"] != "1" || out[LabelLastProbeOK] != "true" || out[LabelLastProbeAt] != "2026-09-04T12:00:00Z" {
		t.Fatalf("%v", out)
	}
	out2 := ApplyProbeLabels(nil, false, at)
	if out2[LabelLastProbeOK] != "false" {
		t.Fatalf("%v", out2)
	}
}

func TestDeleteBlockMessage(t *testing.T) {
	if DeleteBlockMessage(0, 0) != "" {
		t.Fatal("empty")
	}
	if msg := DeleteBlockMessage(2, 5); msg != "仍有 2 个部署单元显式引用该网关，请先解绑或改为停用" {
		t.Fatalf("%q", msg)
	}
	if msg := DeleteBlockMessage(0, 3); !strings.Contains(msg, "隐式依赖") {
		t.Fatalf("%q", msg)
	}
}
