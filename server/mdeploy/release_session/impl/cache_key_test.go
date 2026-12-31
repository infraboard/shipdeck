package impl

import (
	"testing"

	releasesession "github.com/infraboard/shipdeck/server/mdeploy/release_session"
)

// 缓存键必须覆盖全部过滤条件：不同输入的键必须不同，同输入的键必须相同 ✓。
func TestQueryReleaseSessionCacheKeyCoversEveryFilter(t *testing.T) {
	base := func() *releasesession.QueryReleaseSessionRequest {
		q := releasesession.NewQueryReleaseSessionRequest()
		q.Namespace = "default"
		q.ServiceId = "svc-1"
		q.EnvironmentId = "env-1"
		q.PageSize = 20
		return q
	}
	k0 := queryReleaseSessionCacheKey(base())
	if k0 == "" {
		t.Fatal("key must not be empty")
	}
	if k := queryReleaseSessionCacheKey(base()); k != k0 {
		t.Fatalf("same request must map to the same key: %q vs %q", k, k0)
	}

	mutations := map[string]func(*releasesession.QueryReleaseSessionRequest){
		"namespace":        func(q *releasesession.QueryReleaseSessionRequest) { q.Namespace = "other" },
		"service_id":       func(q *releasesession.QueryReleaseSessionRequest) { q.ServiceId = "svc-2" },
		"environment_id":   func(q *releasesession.QueryReleaseSessionRequest) { q.EnvironmentId = "env-2" },
		"lane_id":          func(q *releasesession.QueryReleaseSessionRequest) { q.LaneId = "lane-a" },
		"deploy_unit_id":   func(q *releasesession.QueryReleaseSessionRequest) { q.DeployUnitId = "u1" },
		"pipeline_task_id": func(q *releasesession.QueryReleaseSessionRequest) { q.PipelineTaskId = "p1" },
		"session_type": func(q *releasesession.QueryReleaseSessionRequest) {
			q.SessionType = releasesession.SESSION_TYPE("formal")
		},
		"status": func(q *releasesession.QueryReleaseSessionRequest) {
			q.Status = releasesession.SESSION_STATUS("running")
		},
		"active_only": func(q *releasesession.QueryReleaseSessionRequest) { q.ActiveOnly = true },
		"keywords":    func(q *releasesession.QueryReleaseSessionRequest) { q.Keywords = "kw" },
		"pagesize":    func(q *releasesession.QueryReleaseSessionRequest) { q.PageSize = 8 },
	}
	for name, mutate := range mutations {
		q := base()
		mutate(q)
		if k := queryReleaseSessionCacheKey(q); k == k0 {
			t.Errorf("changing %s must change the cache key", name)
		}
	}
}

func TestDescribeReleaseSessionCacheKeyScopedByNamespace(t *testing.T) {
	a := &releasesession.DescribeReleaseSessionRequest{ReleaseSessionId: "s1", Namespace: "default"}
	b := &releasesession.DescribeReleaseSessionRequest{ReleaseSessionId: "s1", Namespace: "other"}
	c := &releasesession.DescribeReleaseSessionRequest{ReleaseSessionId: "s2", Namespace: "default"}
	if describeReleaseSessionCacheKey(a) == describeReleaseSessionCacheKey(b) {
		t.Fatal("namespace must be part of the key")
	}
	if describeReleaseSessionCacheKey(a) == describeReleaseSessionCacheKey(c) {
		t.Fatal("session id must be part of the key")
	}
	if describeReleaseSessionCacheKey(nil) != "" {
		t.Fatal("nil request must yield an empty key")
	}
}

func TestSessionReleaseForBaselineCacheKeyScopedByIDAndNamespace(t *testing.T) {
	if sessionReleaseForBaselineCacheKey("r1", "default") == sessionReleaseForBaselineCacheKey("r2", "default") {
		t.Fatal("release id must be part of the key")
	}
	if sessionReleaseForBaselineCacheKey("r1", "default") == sessionReleaseForBaselineCacheKey("r1", "other") {
		t.Fatal("namespace must be part of the key")
	}
	if sessionReleaseForBaselineCacheKey(" r1 ", " default ") != sessionReleaseForBaselineCacheKey("r1", "default") {
		t.Fatal("key must trim the same input ids as the query")
	}
}
