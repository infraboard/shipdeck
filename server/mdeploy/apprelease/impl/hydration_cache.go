package impl

import (
	"context"
	"sort"
	"strings"

	"github.com/infraboard/shipdeck/server/artifact/artifact"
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
	unitsByCell map[string][]*deployunit.DeployUnit
	// unitsByEnv / unitsByEnvLoaded：大单（成员数≥阈值）一次取回整个环境的部署单元，
	// 后续 listUnitsForMemberCached 按 service_id 内存筛选，替代 服务×环境 次重复 Query。
	unitsByEnv       map[string][]*deployunit.DeployUnit
	unitsByEnvLoaded map[string]bool
	liveByUnit       map[string]string
	sessionsByEnv    map[string][]*releasesession.ReleaseSession
	artByID          map[string]*artifact.AppArtifact
}

type appreleaseReadCacheKey struct{}

func newAppreleaseReadCache() *appreleaseReadCache {
	return &appreleaseReadCache{
		unitsByCell:      map[string][]*deployunit.DeployUnit{},
		unitsByEnv:       map[string][]*deployunit.DeployUnit{},
		unitsByEnvLoaded: map[string]bool{},
		liveByUnit:       map[string]string{},
		sessionsByEnv:    map[string][]*releasesession.ReleaseSession{},
		artByID:          map[string]*artifact.AppArtifact{},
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
	if c.unitsByEnvLoaded[environmentUnitsKey(namespace, environmentID)] {
		items := filterUnitsForMember(c.unitsByEnv[environmentUnitsKey(namespace, environmentID)], serviceID)
		c.unitsByCell[key] = items
		return items, nil
	}
	items, err := query()
	if err != nil {
		return nil, err
	}
	c.unitsByCell[key] = items
	return items, nil
}

func environmentUnitsKey(namespace, environmentID string) string {
	return strings.TrimSpace(namespace) + "\n" + strings.TrimSpace(environmentID)
}

// filterUnitsForMember 保持 QueryDeployUnit 的 create_at desc 顺序，并沿用单格查询的 PageSize=50 上限。
func filterUnitsForMember(units []*deployunit.DeployUnit, serviceID string) []*deployunit.DeployUnit {
	out := make([]*deployunit.DeployUnit, 0)
	for _, unit := range units {
		if unit == nil || strings.TrimSpace(unit.ServiceId) != serviceID {
			continue
		}
		out = append(out, unit)
		if len(out) >= 50 {
			break
		}
	}
	return out
}

// prefetchUnitsForEnvironmentCached 大单详情预热：一个环境一次 QueryDeployUnit 取全量，
// 之后各服务从内存筛选；查询失败不标 loaded，调用方仍走单格查询，语义不退。
func prefetchUnitsForEnvironmentCached(ctx context.Context, duSvc deployunit.Service, namespace, environmentID string) error {
	namespace = strings.TrimSpace(namespace)
	environmentID = strings.TrimSpace(environmentID)
	if duSvc == nil || namespace == "" || environmentID == "" {
		return nil
	}
	c := readCacheFromCtx(ctx)
	if c == nil {
		return nil
	}
	key := environmentUnitsKey(namespace, environmentID)
	if c.unitsByEnvLoaded[key] {
		return nil
	}
	q := deployunit.NewQueryDeployUnitRequest()
	q.Namespace = namespace
	q.EnvironmentId = environmentID
	q.PageSize = 500
	all := make([]*deployunit.DeployUnit, 0)
	for page := uint64(1); page <= 100; page++ {
		q.PageNumber = page
		set, err := duSvc.QueryDeployUnit(ctx, q)
		if err != nil {
			return err
		}
		if set == nil {
			break
		}
		all = append(all, set.Items...)
		if len(set.Items) == 0 || len(set.Items) < int(q.PageSize) || len(all) >= int(set.Total) {
			break
		}
	}
	c.unitsByEnv[key] = all
	c.unitsByEnvLoaded[key] = true
	return nil
}

// queryUnitsFromEnvPrefetch 从已预热的整个环境单元里做等价过滤（只支持发版详情用到的
// service/environment/lane/slot 四个条件 + PageSize 上限），命中失败则让调用方回退原查询。
func queryUnitsFromEnvPrefetch(ctx context.Context, q *deployunit.QueryDeployUnitRequest) ([]*deployunit.DeployUnit, bool) {
	if q == nil {
		return nil, false
	}
	c := readCacheFromCtx(ctx)
	if c == nil {
		return nil, false
	}
	key := environmentUnitsKey(q.Namespace, q.EnvironmentId)
	if q.EnvironmentId == "" || !c.unitsByEnvLoaded[key] {
		return nil, false
	}
	out := make([]*deployunit.DeployUnit, 0)
	for _, unit := range c.unitsByEnv[key] {
		if unit == nil {
			continue
		}
		if q.ServiceId != "" && strings.TrimSpace(unit.ServiceId) != strings.TrimSpace(q.ServiceId) {
			continue
		}
		if q.LaneId != "" && strings.TrimSpace(unit.LaneId) != strings.TrimSpace(q.LaneId) {
			continue
		}
		if q.SlotRole != "" && unit.SlotRole != q.SlotRole {
			continue
		}
		out = append(out, unit)
		if q.PageSize > 0 && len(out) >= int(q.PageSize) {
			break
		}
	}
	return out, true
}

// prefetchLiveArtifactsForUnitsCached 用一次 QueryServiceDeploy(deploy_unit_ids IN ...) 预热线上制品。
// 按页扫描直到每个单元找到首个「可选目标且非仅扩缩容」部署；与 liveArtifactOfUnit 的语义一致。
func prefetchLiveArtifactsForUnitsCached(ctx context.Context, namespace string, units []*deployunit.DeployUnit, sdSvc servicedeploy.Service) {
	if sdSvc == nil || len(units) == 0 {
		return
	}
	c := readCacheFromCtx(ctx)
	if c == nil {
		return
	}
	pending := make(map[string]*deployunit.DeployUnit, len(units))
	for _, unit := range units {
		if unit == nil || strings.TrimSpace(unit.Id) == "" {
			continue
		}
		if _, ok := c.liveByUnit[unit.Id]; ok {
			continue
		}
		pending[unit.Id] = unit
	}
	if len(pending) == 0 {
		return
	}
	ids := make([]string, 0, len(pending))
	for id := range pending {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	const chunkSize = 200
	for start := 0; start < len(ids); start += chunkSize {
		end := start + chunkSize
		if end > len(ids) {
			end = len(ids)
		}
		chunk := ids[start:end]
		unresolved := make(map[string]*deployunit.DeployUnit, len(chunk))
		for _, id := range chunk {
			unresolved[id] = pending[id]
		}
		q := servicedeploy.NewQueryServiceDeployRequest()
		q.Namespace = namespace
		q.DeployUnitIds = chunk
		q.PageSize = 500
		failed := false
		for page := uint64(1); len(unresolved) > 0 && page <= 100; page++ {
			q.PageNumber = page
			set, err := sdSvc.QueryServiceDeploy(ctx, q)
			if err != nil || set == nil {
				failed = true
				break
			}
			for _, item := range set.Items {
				if item == nil {
					continue
				}
				if _, want := unresolved[item.DeployUnitId]; !want {
					continue
				}
				if !item.Status.IsSelectableTarget() || item.IsScaleOnlyDeploy() {
					continue
				}
				if id := strings.TrimSpace(item.ArtifactId); id != "" {
					c.liveByUnit[item.DeployUnitId] = id
					delete(unresolved, item.DeployUnitId)
				}
			}
			if len(set.Items) == 0 || len(set.Items) < int(q.PageSize) || page >= uint64((set.Total+int64(q.PageSize)-1)/int64(q.PageSize)) {
				break
			}
		}
		_ = failed // 失败或分页耗尽时，下面的兜底值与 liveArtifactOfUnit 的兜底一致。
		for id, unit := range unresolved {
			c.liveByUnit[id] = strings.TrimSpace(unit.WorkloadSpec.ArtifactId)
		}
	}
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
