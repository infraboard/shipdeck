//go:build live

package apisix

import (
	"testing"
)

func TestLiveListRoutesUpstreams(t *testing.T) {
	cli, err := New(Config{BaseURL: "http://127.0.0.1:9180", APIKey: "edd1c9f034335f136f87ad84b625c8f1"})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cli.Close() })
	rs, err := cli.ListRoutes(t.Context())
	if err != nil {
		t.Fatalf("routes: %v", err)
	}
	t.Logf("routes=%d", len(rs))
	us, err := cli.ListUpstreams(t.Context())
	if err != nil {
		t.Fatalf("upstreams: %v", err)
	}
	t.Logf("upstreams=%d", len(us))
}
