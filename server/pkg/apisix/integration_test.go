//go:build integration

package apisix

import (
	"os"
	"testing"
	"time"
)

func liveConfig(t *testing.T) Config {
	t.Helper()
	base := stringsOr(os.Getenv("APISIX_ADMIN_URL"), "http://127.0.0.1:9180")
	key := stringsOr(os.Getenv("APISIX_ADMIN_KEY"), "edd1c9f034335f136f87ad84b625c8f1")
	return Config{BaseURL: base, APIKey: key, Timeout: 5 * time.Second}
}

func stringsOr(v, fallback string) string {
	if v == "" {
		return fallback
	}
	return v
}

func TestIntegration_UpstreamAndRoute(t *testing.T) {
	cli, err := New(liveConfig(t))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cli.Close() })
	ctx := t.Context()

	if err := cli.Ping(ctx); err != nil {
		t.Skipf("APISIX Admin API not reachable (docker compose up testdata first): %v", err)
	}

	const id = "mdeploy-apisix-it"
	t.Cleanup(func() {
		_ = cli.DeleteRoute(ctx, id)
		_ = cli.DeleteUpstream(ctx, id)
	})

	up, err := cli.PutUpstream(ctx, id, &Upstream{
		Name:  "mdeploy-apisix-it",
		Nodes: Nodes{"httpbin.org:80": 1},
		Labels: map[string]string{
			"managed-by": "mdeploy-apisix-it",
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(up.Nodes) == 0 {
		t.Fatalf("empty nodes after put: %+v", up)
	}

	rt, err := cli.PutRoute(ctx, id, &Route{
		URI:        "/mdeploy-apisix-it",
		UpstreamID: id,
		Labels:     map[string]string{"managed-by": "mdeploy-apisix-it"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if rt.UpstreamID != id {
		t.Fatalf("route: %+v", rt)
	}

	up, err = cli.SetUpstreamNodes(ctx, id, Nodes{"httpbin.org:80": 1, "www.httpbin.org:80": 0})
	if err != nil {
		t.Fatal(err)
	}
	if up.Nodes["httpbin.org:80"] != 1 {
		t.Fatalf("nodes after patch: %v", up.Nodes)
	}
}
