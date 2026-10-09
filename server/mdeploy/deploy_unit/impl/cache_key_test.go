package impl

import (
	"testing"

	deployunit "github.com/infraboard/shipdeck/server/mdeploy/deploy_unit"
)

// 缓存键必须覆盖全部过滤条件：不同输入的键必须不同，同输入的键必须相同 ✓。
func TestQueryDeployUnitCacheKeyCoversEveryFilter(t *testing.T) {
	base := func() *deployunit.QueryDeployUnitRequest {
		q := deployunit.NewQueryDeployUnitRequest()
		q.Namespace = "default"
		q.ServiceId = "svc-1"
		q.EnvironmentId = "env-1"
		q.LaneId = "lane-a"
		q.SlotRole = deployunit.SLOT_ROLE("pre_release")
		q.PageSize = 50
		return q
	}
	k0 := queryDeployUnitCacheKey(base())
	if k0 == "" {
		t.Fatal("key must not be empty")
	}
	if k := queryDeployUnitCacheKey(base()); k != k0 {
		t.Fatalf("same request must map to the same key: %q vs %q", k, k0)
	}

	mutations := map[string]func(*deployunit.QueryDeployUnitRequest){
		"namespace":      func(q *deployunit.QueryDeployUnitRequest) { q.Namespace = "other" },
		"keywords":       func(q *deployunit.QueryDeployUnitRequest) { q.Keywords = "kw" },
		"app_id":         func(q *deployunit.QueryDeployUnitRequest) { q.AppId = "app-2" },
		"service_id":     func(q *deployunit.QueryDeployUnitRequest) { q.ServiceId = "svc-2" },
		"gateway_ref":    func(q *deployunit.QueryDeployUnitRequest) { q.GatewayRef = "gw-1" },
		"environment_id": func(q *deployunit.QueryDeployUnitRequest) { q.EnvironmentId = "env-2" },
		"platform":       func(q *deployunit.QueryDeployUnitRequest) { q.Platform = deployunit.PLATFORM("vm") },
		"kind":           func(q *deployunit.QueryDeployUnitRequest) { q.Kind = deployunit.KIND_OPAQUE },
		"status":         func(q *deployunit.QueryDeployUnitRequest) { q.Status = deployunit.UNIT_STATUS("disabled") },
		"phase":          func(q *deployunit.QueryDeployUnitRequest) { q.Phase = deployunit.PHASE_RUNNING },
		"lane_id":        func(q *deployunit.QueryDeployUnitRequest) { q.LaneId = "lane-b" },
		"capacity_class": func(q *deployunit.QueryDeployUnitRequest) { q.CapacityClass = deployunit.CAPACITY_CLASS("validation") },
		"release_shape":  func(q *deployunit.QueryDeployUnitRequest) { q.ReleaseShape = deployunit.SHAPE_MULTI_SLOT },
		"slot_role":      func(q *deployunit.QueryDeployUnitRequest) { q.SlotRole = deployunit.SLOT_ROLE("gray") },
		"unhealthy":      func(q *deployunit.QueryDeployUnitRequest) { q.Unhealthy = true },
		"pagesize":       func(q *deployunit.QueryDeployUnitRequest) { q.PageSize = 8 },
	}
	for name, mutate := range mutations {
		q := base()
		mutate(q)
		if k := queryDeployUnitCacheKey(q); k == k0 {
			t.Errorf("changing %s must change the cache key", name)
		}
	}
}

func TestDescribeDeployUnitCacheKeyScopedByNamespace(t *testing.T) {
	a := &deployunit.DescribeDeployUnitRequest{DeployUnitId: "u1", Namespace: "default"}
	b := &deployunit.DescribeDeployUnitRequest{DeployUnitId: "u1", Namespace: "other"}
	c := &deployunit.DescribeDeployUnitRequest{DeployUnitId: "u2", Namespace: "default"}
	if describeDeployUnitCacheKey(a) == describeDeployUnitCacheKey(b) {
		t.Fatal("namespace must be part of the key")
	}
	if describeDeployUnitCacheKey(a) == describeDeployUnitCacheKey(c) {
		t.Fatal("unit id must be part of the key")
	}
	if describeDeployUnitCacheKey(nil) != "" {
		t.Fatal("nil request must yield an empty key")
	}
}

func TestLaneUnitsCacheKeyScopedByLane(t *testing.T) {
	spec := func() *deployunit.CreateDeployUnitSpec {
		return &deployunit.CreateDeployUnitSpec{
			Namespace:     "default",
			ServiceId:     "svc-1",
			EnvironmentId: "env-1",
			LaneId:        "lane-a",
		}
	}
	k0 := laneUnitsCacheKey(spec())
	if k0 == "" {
		t.Fatal("key must not be empty")
	}
	for name, mutate := range map[string]func(*deployunit.CreateDeployUnitSpec){
		"namespace":   func(s *deployunit.CreateDeployUnitSpec) { s.Namespace = "x" },
		"service":     func(s *deployunit.CreateDeployUnitSpec) { s.ServiceId = "x" },
		"environment": func(s *deployunit.CreateDeployUnitSpec) { s.EnvironmentId = "x" },
		"lane":        func(s *deployunit.CreateDeployUnitSpec) { s.LaneId = "x" },
	} {
		s := spec()
		mutate(s)
		if k := laneUnitsCacheKey(s); k == k0 {
			t.Errorf("changing %s must change the cache key", name)
		}
	}
}
