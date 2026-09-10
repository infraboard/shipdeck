package mcpclient

import (
	"testing"
)

func TestCallOpenAPIRejectsChatAndSecret(t *testing.T) {
	c := &Client{cfg: Config{Namespace: "ns"}, base: "http://example/api/devops-server/v1"}
	if _, _, err := c.CallOpenAPI(t.Context(), "POST", "/assistant/chat", nil, map[string]any{}); err == nil {
		t.Fatal("expected chat block")
	}
	if _, _, err := c.CallOpenAPI(t.Context(), "GET", "/secret/foo", nil, nil); err == nil {
		t.Fatal("expected secret block")
	}
	if _, _, err := c.CallOpenAPI(t.Context(), "GET", "../etc/passwd", nil, nil); err == nil {
		t.Fatal("expected path traversal block")
	}
	if _, _, err := c.CallOpenAPI(t.Context(), "GET", "knowledge", nil, nil); err == nil {
		t.Fatal("expected leading slash required")
	}
}
