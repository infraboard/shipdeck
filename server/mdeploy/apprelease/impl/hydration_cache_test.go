package impl

import (
	"context"
	"testing"

	deployunit "github.com/infraboard/shipdeck/server/mdeploy/deploy_unit"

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
