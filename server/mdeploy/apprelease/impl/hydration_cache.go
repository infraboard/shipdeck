package impl

import (
	"context"
	"strings"

	"github.com/infraboard/shipdeck/server/flow/artifact"
	deployunit "github.com/infraboard/shipdeck/server/mdeploy/deploy_unit"
	releasesession "github.com/infraboard/shipdeck/server/mdeploy/release_session"
	servicedeploy "github.com/infraboard/shipdeck/server/mdeploy/service_deploy"
)

// appreleaseReadCache 是「一次读请求」的请求级缓存。
//
// 为什么需要：发版单详情会把同一事实反复查一遍 ✗ ——
// 同一 (服务,环境) 的部署单元被 annotatePhaseUnits / 验证结算 / 成员行水合各查一次；
// 同一部署单元的线上部署被查 8 次；同一环境的活跃会话被每个阶段各查一次；
// 同一制品被 fillBindingGit 与 fillBindingLineage 各查一次。
// 实测一次详情 2.3k 条 SQL，其中 service_deploys 就有 423 条 ✗，全在重复问同一件事。
//
// 做法：**只在读请求（DescribeApplicationRelease）里打开** ✓，把这些「读同一个键」的查询
// 收敛成一次 ✓。写路径（部署 / 回滚 / 校验）不打开缓存，语义完全不变 ✓。
type appreleaseReadCache struct {
	unitsByCell   map[string][]*deployunit.DeployUnit
	liveByUnit    map[string]string
	sessionsByEnv map[string][]*releasesession.ReleaseSession
	artByID       map[string]*artifact.AppArtifact
}

type appreleaseReadCacheKey struct{}

func newAppreleaseReadCache() *appreleaseReadCache {
	return &appreleaseReadCache{
		unitsByCell:   map[string][]*deployunit.DeployUnit{},
		liveByUnit:    map[string]string{},
		sessionsByEnv: map[string][]*releasesession.ReleaseSession{},
		artByID:       map[string]*artifact.AppArtifact{},
	}
}

// withAppreleaseReadCache 为读请求打开请求级缓存（嵌套调用不会重复开）。
func withAppreleaseReadCache(ctx context.Context) context.Context {
	if readCacheFromCtx(ctx) != nil {
		return ctx
	}
	return context.WithValue(ctx, appreleaseReadCacheKey{}, newAppreleaseReadCache())
}

func readCacheFromCtx(ctx context.Context) *appreleaseReadCache {
	if ctx == nil {
		return nil
	}
	c, _ := ctx.Value(appreleaseReadCacheKey{}).(*appreleaseReadCache)
	return c
}

func cacheCellKey(namespace, serviceID, environmentID string) string {
	return strings.TrimSpace(namespace) + "\n" + strings.TrimSpace(serviceID) + "\n" + strings.TrimSpace(environmentID)
}

// listUnitsForMemberCached：某服务在某环境下的全部部署单元（读请求内每个 key 只查一次）。
func listUnitsForMemberCached(ctx context.Context, duSvc deployunit.Service, namespace, serviceID, environmentID string) ([]*deployunit.DeployUnit, error) {
	namespace = strings.TrimSpace(namespace)
	serviceID = strings.TrimSpace(serviceID)
	environmentID = strings.TrimSpace(environmentID)

	query := func() ([]*deployunit.DeployUnit, error) {
		q := deployunit.NewQueryDeployUnitRequest()
		q.Namespace = namespace
		q.ServiceId = serviceID
		q.EnvironmentId = environmentID
		q.PageSize = 50
		set, err := duSvc.QueryDeployUnit(ctx, q)
		if err != nil {
			return nil, err
		}
		if set == nil {
			return nil, nil
		}
		return set.Items, nil
	}

	c := readCacheFromCtx(ctx)
	if c == nil || serviceID == "" || environmentID == "" {
		return query()
	}
	key := cacheCellKey(namespace, serviceID, environmentID)
	if items, ok := c.unitsByCell[key]; ok {
		return items, nil
	}
	items, err := query()
	if err != nil {
		return nil, err
	}
	c.unitsByCell[key] = items
	return items, nil
}

// liveArtifactOfUnitCached：部署单元上的线上制品（读请求内每个单元只查一次）。
func liveArtifactOfUnitCached(ctx context.Context, namespace string, unit *deployunit.DeployUnit, sdSvc servicedeploy.Service) string {
	if unit == nil || strings.TrimSpace(unit.Id) == "" {
		return ""
	}
	query := func() string { return liveArtifactOfUnit(ctx, namespace, unit, sdSvc) }

	c := readCacheFromCtx(ctx)
	if c == nil {
		return query()
	}
	if v, ok := c.liveByUnit[unit.Id]; ok {
		return v
	}
	v := query()
	c.liveByUnit[unit.Id] = v
	return v
}

// listActiveSessionsForEnvCached：某环境进行中会话（读请求内每个环境只查一次）。
func listActiveSessionsForEnvCached(ctx context.Context, namespace, environmentID string) ([]*releasesession.ReleaseSession, error) {
	environmentID = strings.TrimSpace(environmentID)
	query := func() ([]*releasesession.ReleaseSession, error) {
		return listActiveSessionsForEnv(ctx, namespace, environmentID)
	}
	c := readCacheFromCtx(ctx)
	if c == nil || environmentID == "" {
		return query()
	}
	if items, ok := c.sessionsByEnv[environmentID]; ok {
		return items, nil
	}
	items, err := query()
	if err != nil {
		return nil, err
	}
	c.sessionsByEnv[environmentID] = items
	return items, nil
}

// describeArtifactCached：制品描述（读请求内每个 id 只查一次，失败也缓存，避免失败路径反复重试）。
func describeArtifactCached(ctx context.Context, namespace, artifactID string) (*artifact.AppArtifact, error) {
	artifactID = strings.TrimSpace(artifactID)
	artSvc := artifact.GetService()
	query := func() (*artifact.AppArtifact, error) {
		if artSvc == nil {
			return nil, nil
		}
		return artSvc.DescribeArtifact(ctx, &artifact.DescribeArtifactRequest{
			ArtifactId: artifactID,
			Namespace:  namespace,
		})
	}
	c := readCacheFromCtx(ctx)
	if c == nil || artifactID == "" {
		return query()
	}
	if art, ok := c.artByID[artifactID]; ok {
		return art, nil
	}
	art, err := query()
	if err != nil || art == nil {
		// 记成 nil 也视为"查过了"，避免同一个坏 id 反复重试。
		c.artByID[artifactID] = nil
		return nil, err
	}
	c.artByID[artifactID] = art
	return art, nil
}
