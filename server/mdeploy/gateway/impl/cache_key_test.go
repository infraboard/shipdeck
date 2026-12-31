package impl

import (
	"testing"

	"github.com/infraboard/shipdeck/server/mdeploy/gateway"
)

// 缓存键必须覆盖全部过滤条件：不同输入的键必须不同，同输入的键必须相同 ✓。
func TestQueryGatewayCacheKeyCoversEveryFilter(t *testing.T) {
	tru := true
	base := func() *gateway.QueryGatewayRequest {
		q := gateway.NewQueryGatewayRequest()
		q.Namespace = "default"
		q.EnvironmentId = "env-1"
		q.PageSize = 5
		return q
	}
	k0 := queryGatewayCacheKey(base())
	if k0 == "" {
		t.Fatal("key must not be empty")
	}
	if k := queryGatewayCacheKey(base()); k != k0 {
		t.Fatalf("same request must map to the same key: %q vs %q", k, k0)
	}

	mutations := map[string]func(*gateway.QueryGatewayRequest){
		"namespace":      func(q *gateway.QueryGatewayRequest) { q.Namespace = "other" },
		"environment_id": func(q *gateway.QueryGatewayRequest) { q.EnvironmentId = "env-2" },
		"keywords":       func(q *gateway.QueryGatewayRequest) { q.Keywords = "kw" },
		"share_mode":     func(q *gateway.QueryGatewayRequest) { q.ShareMode = "shared" },
		"status":         func(q *gateway.QueryGatewayRequest) { q.Status = "ready" },
		"enabled":        func(q *gateway.QueryGatewayRequest) { q.Enabled = &tru },
		"pagesize":       func(q *gateway.QueryGatewayRequest) { q.PageSize = 50 },
	}
	for name, mutate := range mutations {
		q := base()
		mutate(q)
		if k := queryGatewayCacheKey(q); k == k0 {
			t.Errorf("changing %s must change the cache key", name)
		}
	}
}

func TestDescribeAdmitCacheKeyScopedByGatewayAndNamespace(t *testing.T) {
	if describeAdmitCacheKey("gw1", "default") == describeAdmitCacheKey("gw2", "default") {
		t.Fatal("gateway id must be part of the key")
	}
	if describeAdmitCacheKey("gw1", "default") == describeAdmitCacheKey("gw1", "other") {
		t.Fatal("namespace must be part of the key")
	}
	if describeAdmitCacheKey(" gw1 ", " default ") != describeAdmitCacheKey("gw1", "default") {
		t.Fatal("key must trim the same input ids as the query")
	}
}
