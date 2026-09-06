package api

import (
	"net/http"
	"testing"
)

func TestCheckOriginAllowsNoOrigin(t *testing.T) {
	req, err := http.NewRequest(http.MethodGet, "http://127.0.0.1/agent/registry", nil)
	if err != nil {
		t.Fatal(err)
	}
	if !upgrader.CheckOrigin(req) {
		t.Fatal("Agent 握手无 Origin 必须放行")
	}
}

func TestCheckOriginRejectsBrowser(t *testing.T) {
	req, err := http.NewRequest(http.MethodGet, "http://127.0.0.1/agent/registry", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Origin", "https://evil.example")
	if upgrader.CheckOrigin(req) {
		t.Fatal("带 Origin 的请求一律拒绝")
	}
}
