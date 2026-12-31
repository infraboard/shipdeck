package impl

import (
	"context"
	"testing"

	deployunit "github.com/infraboard/shipdeck/server/mdeploy/deploy_unit"
	servicedeploy "github.com/infraboard/shipdeck/server/mdeploy/service_deploy"

	"github.com/infraboard/mcube/v2/types"
)

// countingUnits 只实现 QueryDeployUnit（其余方法走内嵌接口，测试里不会调到）。
type countingUnits struct {
	deployunit.Service
	calls int
}

func (s *countingUnits) QueryDeployUnit(_ context.Context, _ *deployunit.QueryDeployUnitRequest) (*types.Set[*deployunit.DeployUnit], error) {
	s.calls++
	set := types.New[*deployunit.DeployUnit]()
	set.Items = []*deployunit.DeployUnit{{}}
	return set, nil
}

// 读请求内同一「服务 × 环境」的部署单元只查一次；没开缓存则每次照查（写路径语义不变）。
func TestFindDeployUnitsForMemberCachedPerCell(t *testing.T) {
	t.Parallel()

	svc := &countingUnits{}
	ctx := withAppreleaseReadCache(context.Background())

	for i := 0; i < 3; i++ {
		if _, _, err := findDeployUnitsForMember(ctx, svc, "ns", "svc-a", "env-1"); err != nil {
			t.Fatalf("call %d: %v", i, err)
		}
	}
	if svc.calls != 1 {
		t.Fatalf("same cell with read cache must query once, got %d", svc.calls)
	}

	// 不同环境是不同事实，必须各查一次。
	if _, _, err := findDeployUnitsForMember(ctx, svc, "ns", "svc-a", "env-2"); err != nil {
		t.Fatal(err)
	}
	if svc.calls != 2 {
		t.Fatalf("different cell must query separately, got %d", svc.calls)
	}
}

func TestFindDeployUnitsForMemberWithoutCacheKeepsQuerying(t *testing.T) {
	t.Parallel()

	svc := &countingUnits{}
	ctx := context.Background()

	for i := 0; i < 3; i++ {
		if _, _, err := findDeployUnitsForMember(ctx, svc, "ns", "svc-a", "env-1"); err != nil {
			t.Fatalf("call %d: %v", i, err)
		}
	}
	if svc.calls != 3 {
		t.Fatalf("without read cache every call must query, got %d", svc.calls)
	}
}

// 空的部署单元结果也要缓存住：否则「没有单元」的服务会被反复重查（详情页最贵的一类空档）。
func TestReadCacheRemembersEmptyUnits(t *testing.T) {
	t.Parallel()

	svc := &emptyUnits{}
	ctx := withAppreleaseReadCache(context.Background())

	for i := 0; i < 3; i++ {
		if _, _, err := findDeployUnitsForMember(ctx, svc, "ns", "svc-x", "env-1"); err != nil {
			t.Fatal(err)
		}
	}
	if svc.calls != 1 {
		t.Fatalf("empty result must still be cached, got %d queries", svc.calls)
	}
}

type emptyUnits struct {
	deployunit.Service
	calls int
}

func (s *emptyUnits) QueryDeployUnit(_ context.Context, _ *deployunit.QueryDeployUnitRequest) (*types.Set[*deployunit.DeployUnit], error) {
	s.calls++
	return types.New[*deployunit.DeployUnit](), nil
}

// envPrefetchUnits 模拟 QueryDeployUnit：批量（不带 service 过滤）与单格查询都能返回。
type envPrefetchUnits struct {
	deployunit.Service
	calls int
	units []*deployunit.DeployUnit
}

func (s *envPrefetchUnits) QueryDeployUnit(_ context.Context, q *deployunit.QueryDeployUnitRequest) (*types.Set[*deployunit.DeployUnit], error) {
	s.calls++
	set := types.New[*deployunit.DeployUnit]()
	for _, u := range s.units {
		if q.ServiceId != "" && u.ServiceId != q.ServiceId {
			continue
		}
		if q.EnvironmentId != "" && u.EnvironmentId != q.EnvironmentId {
			continue
		}
		set.Items = append(set.Items, u)
	}
	set.Total = int64(len(set.Items))
	return set, nil
}

// prefetchUnitsForEnvironmentCached 应把多个服务的单元查询合并成环境级 1 次，且结果按服务保留。
func TestPrefetchUnitsForEnvironmentBatchesMemberCells(t *testing.T) {
	t.Parallel()
	svc := &envPrefetchUnits{units: []*deployunit.DeployUnit{
		{Id: "a1", CreateDeployUnitSpec: deployunit.CreateDeployUnitSpec{ServiceId: "svc-a", EnvironmentId: "env-1"}},
		{Id: "b1", CreateDeployUnitSpec: deployunit.CreateDeployUnitSpec{ServiceId: "svc-b", EnvironmentId: "env-1"}},
		{Id: "a2", CreateDeployUnitSpec: deployunit.CreateDeployUnitSpec{ServiceId: "svc-a", EnvironmentId: "env-1"}},
	}}
	ctx := withAppreleaseReadCache(context.Background())
	if err := prefetchUnitsForEnvironmentCached(ctx, svc, "ns", "env-1"); err != nil {
		t.Fatal(err)
	}
	if svc.calls != 1 {
		t.Fatalf("prefetch should query environment once, got %d", svc.calls)
	}
	for _, id := range []string{"svc-a", "svc-b", "svc-a"} {
		_, units, err := findDeployUnitsForMember(ctx, svc, "ns", id, "env-1")
		if err != nil {
			t.Fatal(err)
		}
		if len(units) == 0 {
			t.Fatalf("service %s should get env-prefetched units", id)
		}
	}
	if svc.calls != 1 {
		t.Fatalf("member reads after prefetch must not query again, got %d calls", svc.calls)
	}
}

type batchLiveDeploys struct {
	servicedeploy.Service
	calls int
}

func (s *batchLiveDeploys) QueryServiceDeploy(_ context.Context, q *servicedeploy.QueryServiceDeployRequest) (*types.Set[*servicedeploy.ServiceDeploy], error) {
	s.calls++
	set := types.New[*servicedeploy.ServiceDeploy]()
	for _, id := range q.DeployUnitIds {
		if id == "u1" {
			set.Items = append(set.Items, &servicedeploy.ServiceDeploy{
				CreateServiceDeploySpec: servicedeploy.CreateServiceDeploySpec{DeployUnitId: "u1", ArtifactId: "art-live"},
				ServiceDeployStatus:     servicedeploy.ServiceDeployStatus{Status: servicedeploy.DEPLOY_STATUS_SUCCESS},
			})
		}
	}
	set.Total = int64(len(set.Items))
	return set, nil
}

// 大单 live 制品应走一次 DeployUnitIds 批量查询；无 successful 的单元回落到 workload 制品。
func TestPrefetchLiveArtifactsBatchAndFallback(t *testing.T) {
	t.Parallel()
	svc := &batchLiveDeploys{}
	ctx := withAppreleaseReadCache(context.Background())
	units := []*deployunit.DeployUnit{
		{Id: "u1"},
		{Id: "u2", CreateDeployUnitSpec: deployunit.CreateDeployUnitSpec{WorkloadSpec: deployunit.WorkloadSpec{ArtifactId: "art-fallback"}}},
	}
	prefetchLiveArtifactsForUnitsCached(ctx, "ns", units, svc)
	if svc.calls != 1 {
		t.Fatalf("batch live query should run once, got %d", svc.calls)
	}
	c := readCacheFromCtx(ctx)
	if got := c.liveByUnit["u1"]; got != "art-live" {
		t.Fatalf("u1 live = %q, want art-live", got)
	}
	if got := c.liveByUnit["u2"]; got != "art-fallback" {
		t.Fatalf("u2 fallback = %q, want art-fallback", got)
	}
	if got := liveArtifactOfUnitCached(ctx, "ns", units[0], svc); got != "art-live" {
		t.Fatalf("cached live read = %q, want art-live", got)
	}
	if svc.calls != 1 {
		t.Fatalf("live read after prefetch must not query again, got %d", svc.calls)
	}
}

// remediationTrafficAligned 的 lane/slot 窄查询也应命中环境预热结果，不能再逐服务回源。
func TestQueryUnitsFromEnvPrefetchFiltersLaneAndSlot(t *testing.T) {
	t.Parallel()
	svc := &envPrefetchUnits{units: []*deployunit.DeployUnit{
		{Id: "hit", CreateDeployUnitSpec: deployunit.CreateDeployUnitSpec{ServiceId: "svc-a", EnvironmentId: "env-1", LaneId: "lane-a", SlotRole: deployunit.SLOT_STABLE}},
		{Id: "other-lane", CreateDeployUnitSpec: deployunit.CreateDeployUnitSpec{ServiceId: "svc-a", EnvironmentId: "env-1", LaneId: "lane-b", SlotRole: deployunit.SLOT_STABLE}},
		{Id: "other-slot", CreateDeployUnitSpec: deployunit.CreateDeployUnitSpec{ServiceId: "svc-a", EnvironmentId: "env-1", LaneId: "lane-a", SlotRole: deployunit.SLOT_GRAY}},
	}}
	ctx := withAppreleaseReadCache(context.Background())
	if err := prefetchUnitsForEnvironmentCached(ctx, svc, "ns", "env-1"); err != nil {
		t.Fatal(err)
	}
	q := deployunit.NewQueryDeployUnitRequest()
	q.Namespace = "ns"
	q.ServiceId = "svc-a"
	q.EnvironmentId = "env-1"
	q.LaneId = "lane-a"
	q.SlotRole = deployunit.SLOT_STABLE
	q.PageSize = 8
	items, ok := queryUnitsFromEnvPrefetch(ctx, q)
	if !ok {
		t.Fatal("lane/slot query should hit prefetched env units")
	}
	if len(items) != 1 || items[0].Id != "hit" {
		t.Fatalf("prefetch filter got %+v, want only hit", items)
	}
	if svc.calls != 1 {
		t.Fatalf("prefetch filter must not query again, got %d", svc.calls)
	}
}
