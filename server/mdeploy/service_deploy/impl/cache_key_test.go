package impl

import (
	"testing"

	servicedeploy "github.com/infraboard/shipdeck/server/mdeploy/service_deploy"
)

// 缓存键必须覆盖全部过滤条件：不同输入的键必须不同，同输入的键必须相同 ✓。
func TestQueryServiceDeployCacheKeyCoversEveryFilter(t *testing.T) {
	base := func() *servicedeploy.QueryServiceDeployRequest {
		q := servicedeploy.NewQueryServiceDeployRequest()
		q.Namespace = "default"
		q.DeployUnitId = "u1"
		q.PageSize = 200
		return q
	}
	k0 := queryServiceDeployCacheKey(base())
	if k0 == "" {
		t.Fatal("key must not be empty")
	}
	if k := queryServiceDeployCacheKey(base()); k != k0 {
		t.Fatalf("same request must map to the same key: %q vs %q", k, k0)
	}

	mutations := map[string]func(*servicedeploy.QueryServiceDeployRequest){
		"namespace":          func(q *servicedeploy.QueryServiceDeployRequest) { q.Namespace = "other" },
		"deploy_unit_id":     func(q *servicedeploy.QueryServiceDeployRequest) { q.DeployUnitId = "u2" },
		"deploy_unit_ids":    func(q *servicedeploy.QueryServiceDeployRequest) { q.DeployUnitIds = []string{"u2"} },
		"release_session_id": func(q *servicedeploy.QueryServiceDeployRequest) { q.ReleaseSessionId = "s1" },
		"status":             func(q *servicedeploy.QueryServiceDeployRequest) { q.Status = servicedeploy.DEPLOY_STATUS("success") },
		"strategy": func(q *servicedeploy.QueryServiceDeployRequest) {
			q.Strategy = servicedeploy.DEPLOY_STRATEGY("rolling")
		},
		"create_by": func(q *servicedeploy.QueryServiceDeployRequest) { q.CreateBy = "admin" },
		"keywords":  func(q *servicedeploy.QueryServiceDeployRequest) { q.Keywords = "kw" },
		"pagesize":  func(q *servicedeploy.QueryServiceDeployRequest) { q.PageSize = 8 },
	}
	for name, mutate := range mutations {
		q := base()
		mutate(q)
		if k := queryServiceDeployCacheKey(q); k == k0 {
			t.Errorf("changing %s must change the cache key", name)
		}
	}
}

// SyncPipeline 会带入流水线最新状态（并有写副作用）⇒ 必须进键。
func TestDescribeServiceDeployCacheKeyScopedBySyncPipeline(t *testing.T) {
	a := &servicedeploy.DescribeServiceDeployRequest{ServiceDeployId: "d1", Namespace: "default"}
	b := &servicedeploy.DescribeServiceDeployRequest{ServiceDeployId: "d1", Namespace: "default", SyncPipeline: true}
	if describeServiceDeployCacheKey(a) == describeServiceDeployCacheKey(b) {
		t.Fatal("SyncPipeline must be part of the key")
	}
	if describeServiceDeployCacheKey(nil) != "" {
		t.Fatal("nil request must yield an empty key")
	}
}
