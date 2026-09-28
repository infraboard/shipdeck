package impl

import (
	"context"
	"sort"
	"strings"
	"time"

	deploystats "github.com/infraboard/shipdeck/server/mdeploy/deploy_stats"
	deployunit "github.com/infraboard/shipdeck/server/mdeploy/deploy_unit"
	servicedeploy "github.com/infraboard/shipdeck/server/mdeploy/service_deploy"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
)

type grainRow struct {
	StatDate             string
	Namespace            string
	AppId                string
	ServiceId            string
	deploystats.Counters `gorm:"embedded"`
}

type occRow struct {
	Namespace      string
	UnitCount      int64
	ServiceCount   int64
	AppCount       int64
	UnhealthyCount int64
	IdleCount      int64
	LastDeployAt   *time.Time
}

type appOccRow struct {
	Namespace    string
	AppId        string
	UnitCount    int64
	ServiceCount int64
	LastDeployAt *time.Time
}

type svcOccRow struct {
	Namespace    string
	AppId        string
	ServiceId    string
	UnitCount    int64
	LastDeployAt *time.Time
}

func (i *ServiceImpl) EnvSummary(ctx context.Context, in *deploystats.EnvQuery) (*deploystats.EnvStats, error) {
	if in == nil || strings.TrimSpace(in.EnvironmentId) == "" {
		return nil, exception.NewBadRequest("environment_id is required")
	}
	in.Normalize()
	r := deploystats.WindowRange(i.loc(), time.Now(), in.Window)
	out := &deploystats.EnvStats{}
	key := cacheKey("env", in.EnvironmentId, string(in.Window), "sum", in.Namespace)
	if err := i.cachedJSON(ctx, key, i.cacheTTL(r), func() (any, error) {
		return i.loadEnvSummary(ctx, in, r)
	}, out); err != nil {
		return nil, err
	}
	return out, nil
}

func (i *ServiceImpl) EnvSpaces(ctx context.Context, in *deploystats.EnvQuery) (*deploystats.SpaceRanking, error) {
	if in == nil || strings.TrimSpace(in.EnvironmentId) == "" {
		return nil, exception.NewBadRequest("environment_id is required")
	}
	in.Normalize()
	r := deploystats.WindowRange(i.loc(), time.Now(), in.Window)
	out := &deploystats.SpaceRanking{}
	key := cacheKey("env", in.EnvironmentId, string(in.Window), "spaces", string(in.Sort))
	if err := i.cachedJSON(ctx, key, i.cacheTTL(r), func() (any, error) {
		return i.loadEnvSpaces(ctx, in, r)
	}, out); err != nil {
		return nil, err
	}
	return out, nil
}

func (i *ServiceImpl) SpaceSummary(ctx context.Context, in *deploystats.SpaceQuery) (*deploystats.SpaceStats, error) {
	if in == nil || strings.TrimSpace(in.Namespace) == "" {
		return nil, exception.NewBadRequest("namespace is required")
	}
	in.Normalize()
	r := deploystats.WindowRange(i.loc(), time.Now(), in.Window)
	out := &deploystats.SpaceStats{}
	key := cacheKey("ns", in.Namespace, in.EnvironmentId, string(in.Window))
	if err := i.cachedJSON(ctx, key, i.cacheTTL(r), func() (any, error) {
		return i.loadSpaceSummary(ctx, in, r)
	}, out); err != nil {
		return nil, err
	}
	return out, nil
}

func (i *ServiceImpl) loadEnvSummary(ctx context.Context, in *deploystats.EnvQuery, r deploystats.DayRange) (*deploystats.EnvStats, error) {
	rows, err := i.loadActivity(ctx, r, in.EnvironmentId, "")
	if err != nil {
		return nil, err
	}
	baseRows, err := i.loadBaseline(ctx, r, in.EnvironmentId, "")
	if err != nil {
		return nil, err
	}
	sum := sumRows(rows)
	inFlight, err := i.countInFlight(ctx, in.EnvironmentId, "")
	if err != nil {
		return nil, err
	}
	sum.InFlight = inFlight
	health, hint := deploystats.ClassifyHealth(sum, sumRows(baseRows))
	occ, occByNS, err := i.loadOccupancy(ctx, in.EnvironmentId)
	if err != nil {
		return nil, err
	}
	out := &deploystats.EnvStats{
		Window:     r.Window,
		Timezone:   r.Timezone,
		From:       r.FromDate,
		To:         r.ToDate,
		Health:     health,
		HealthHint: hint,
		Summary:    sum.Summary(),
		Occupancy:  occ,
		Trend:      deploystats.FillTrend(r.FromDate, r.ToDate, byDate(rows)),
	}
	if ns := strings.TrimSpace(in.Namespace); ns != "" {
		self := rollupBy(rows, func(g grainRow) string { return g.Namespace }, func(k string, c deploystats.Counters) *deploystats.NamedRow {
			if k != ns {
				return nil
			}
			row := &deploystats.NamedRow{Key: k, Namespace: k, Summary: c.Summary()}
			applySpaceOccupancy(row, occByNS[k])
			return row
		})
		if len(self) == 0 {
			if o := occByNS[ns]; o != nil {
				self = []*deploystats.NamedRow{occupancySpaceRow(ns, o)}
			}
		}
		if len(self) > 0 {
			i.hydrateNamespaces(ctx, self)
			out.SelfSpace = self[0]
		}
	}
	return out, nil
}

func (i *ServiceImpl) loadEnvSpaces(ctx context.Context, in *deploystats.EnvQuery, r deploystats.DayRange) (*deploystats.SpaceRanking, error) {
	rows, err := i.loadActivity(ctx, r, in.EnvironmentId, "")
	if err != nil {
		return nil, err
	}
	_, occByNS, err := i.loadOccupancy(ctx, in.EnvironmentId)
	if err != nil {
		return nil, err
	}
	spaces := rollupBy(rows, func(g grainRow) string { return g.Namespace }, func(k string, c deploystats.Counters) *deploystats.NamedRow {
		if k == "" {
			return nil
		}
		row := &deploystats.NamedRow{Key: k, Namespace: k, Summary: c.Summary()}
		applySpaceOccupancy(row, occByNS[k])
		return row
	})
	spaces = mergeOccupancySpaces(spaces, occByNS)
	apps := rollupBy(rows, func(g grainRow) string { return g.Namespace + "\x00" + g.AppId }, func(k string, c deploystats.Counters) *deploystats.NamedRow {
		ns, app, _ := strings.Cut(k, "\x00")
		if ns == "" || app == "" {
			return nil
		}
		return &deploystats.NamedRow{Key: app, Namespace: ns, AppId: app, Summary: c.Summary()}
	})
	appOcc, err := i.loadAppOccupancy(ctx, in.EnvironmentId, "")
	if err != nil {
		return nil, err
	}
	apps = mergeOccupancyApps(apps, appOcc)
	sort.Slice(apps, func(a, b int) bool { return apps[a].ForwardTerminal > apps[b].ForwardTerminal })
	attachApps(spaces, apps, i.AppsTopLimit)
	sortSpaces(spaces, in.Sort)
	if len(spaces) > i.RankingLimit {
		spaces = spaces[:i.RankingLimit]
	}
	i.hydrateNamespaces(ctx, spaces)
	flatApps := flattenApps(spaces)
	i.hydrateApps(ctx, flatApps)
	return &deploystats.SpaceRanking{Window: r.Window, Sort: in.Sort, Items: spaces}, nil
}

func (i *ServiceImpl) loadSpaceSummary(ctx context.Context, in *deploystats.SpaceQuery, r deploystats.DayRange) (*deploystats.SpaceStats, error) {
	rows, err := i.loadActivity(ctx, r, in.EnvironmentId, in.Namespace)
	if err != nil {
		return nil, err
	}
	baseRows, err := i.loadBaseline(ctx, r, in.EnvironmentId, in.Namespace)
	if err != nil {
		return nil, err
	}
	sum := sumRows(rows)
	inFlight, err := i.countInFlight(ctx, in.EnvironmentId, in.Namespace)
	if err != nil {
		return nil, err
	}
	sum.InFlight = inFlight
	health, hint := deploystats.ClassifyHealth(sum, sumRows(baseRows))
	apps := rollupBy(rows, func(g grainRow) string { return g.AppId }, func(k string, c deploystats.Counters) *deploystats.NamedRow {
		if k == "" {
			return nil
		}
		return &deploystats.NamedRow{Key: k, AppId: k, Namespace: in.Namespace, Summary: c.Summary()}
	})
	appOcc, err := i.loadAppOccupancy(ctx, in.EnvironmentId, in.Namespace)
	if err != nil {
		return nil, err
	}
	apps = mergeOccupancyApps(apps, appOcc)
	svcs := rollupBy(rows, func(g grainRow) string { return g.AppId + "\x00" + g.ServiceId }, func(k string, c deploystats.Counters) *deploystats.NamedRow {
		app, svc, _ := strings.Cut(k, "\x00")
		if app == "" || svc == "" {
			return nil
		}
		return &deploystats.NamedRow{Key: svc, AppId: app, ServiceId: svc, Namespace: in.Namespace, Summary: c.Summary()}
	})
	svcOcc, err := i.loadServiceOccupancy(ctx, in.EnvironmentId, in.Namespace)
	if err != nil {
		return nil, err
	}
	svcs = mergeOccupancyServices(svcs, svcOcc)
	sort.Slice(svcs, func(a, b int) bool { return svcs[a].ForwardTerminal > svcs[b].ForwardTerminal })
	attachServices(apps, svcs, i.AppsTopLimit)
	sort.Slice(apps, func(a, b int) bool { return apps[a].ForwardTerminal > apps[b].ForwardTerminal })
	if len(apps) > i.RankingLimit {
		apps = apps[:i.RankingLimit]
	}
	i.hydrateApps(ctx, apps)
	i.hydrateServices(ctx, flattenServices(apps))
	return &deploystats.SpaceStats{
		Window:     r.Window,
		Timezone:   r.Timezone,
		From:       r.FromDate,
		To:         r.ToDate,
		Health:     health,
		HealthHint: hint,
		Summary:    sum.Summary(),
		Trend:      deploystats.FillTrend(r.FromDate, r.ToDate, byDate(rows)),
		Apps:       apps,
	}, nil
}

func (i *ServiceImpl) EnvCompareTrend(ctx context.Context, in *deploystats.CompareQuery) (*deploystats.CompareTrend, error) {
	if in == nil || strings.TrimSpace(in.EnvironmentId) == "" {
		return nil, exception.NewBadRequest("environment_id is required")
	}
	in.Scope = deploystats.COMPARE_SPACES
	in.Normalize(i.CompareTrendLimit)
	if len(in.Keys) == 0 {
		return emptyCompare(in, i.CompareTrendLimit, i.loc()), nil
	}
	r := deploystats.WindowRange(i.loc(), time.Now(), in.Window)
	out := &deploystats.CompareTrend{}
	key := cacheKey("env", in.EnvironmentId, string(in.Window), "cmp", strings.Join(in.Keys, ","))
	if err := i.cachedJSON(ctx, key, i.cacheTTL(r), func() (any, error) {
		return i.loadEnvCompareTrend(ctx, in, r)
	}, out); err != nil {
		return nil, err
	}
	return out, nil
}

func (i *ServiceImpl) SpaceCompareTrend(ctx context.Context, in *deploystats.CompareQuery) (*deploystats.CompareTrend, error) {
	if in == nil || strings.TrimSpace(in.Namespace) == "" {
		return nil, exception.NewBadRequest("namespace is required")
	}
	in.Scope = deploystats.COMPARE_APPS
	in.Normalize(i.CompareTrendLimit)
	if len(in.Keys) == 0 {
		return emptyCompare(in, i.CompareTrendLimit, i.loc()), nil
	}
	r := deploystats.WindowRange(i.loc(), time.Now(), in.Window)
	out := &deploystats.CompareTrend{}
	key := cacheKey("ns", in.Namespace, in.EnvironmentId, string(in.Window), "cmp", strings.Join(in.Keys, ","))
	if err := i.cachedJSON(ctx, key, i.cacheTTL(r), func() (any, error) {
		return i.loadSpaceCompareTrend(ctx, in, r)
	}, out); err != nil {
		return nil, err
	}
	return out, nil
}

func emptyCompare(in *deploystats.CompareQuery, limit int, loc *time.Location) *deploystats.CompareTrend {
	r := deploystats.WindowRange(loc, time.Now(), in.Window)
	return &deploystats.CompareTrend{
		Window:   r.Window,
		Scope:    in.Scope,
		Metric:   "forward_terminal",
		Timezone: r.Timezone,
		From:     r.FromDate,
		To:       r.ToDate,
		Limit:    limit,
		Series:   []*deploystats.CompareSeries{},
	}
}

func (i *ServiceImpl) loadEnvCompareTrend(ctx context.Context, in *deploystats.CompareQuery, r deploystats.DayRange) (*deploystats.CompareTrend, error) {
	rows, err := i.loadActivity(ctx, r, in.EnvironmentId, "")
	if err != nil {
		return nil, err
	}
	want := map[string]struct{}{}
	for _, k := range in.Keys {
		want[k] = struct{}{}
	}
	byKeyDate := map[string]map[string]deploystats.Counters{}
	for _, g := range rows {
		ns := strings.TrimSpace(g.Namespace)
		if _, ok := want[ns]; !ok {
			continue
		}
		m := byKeyDate[ns]
		if m == nil {
			m = map[string]deploystats.Counters{}
			byKeyDate[ns] = m
		}
		m[g.StatDate] = m[g.StatDate].Add(g.Counters)
	}
	series := make([]*deploystats.CompareSeries, 0, len(in.Keys))
	for _, k := range in.Keys {
		series = append(series, &deploystats.CompareSeries{
			Key:       k,
			Namespace: k,
			Name:      k,
			Points:    deploystats.FillTrend(r.FromDate, r.ToDate, byKeyDate[k]),
		})
	}
	i.hydrateCompareSpaceNames(ctx, series)
	return &deploystats.CompareTrend{
		Window:   r.Window,
		Scope:    deploystats.COMPARE_SPACES,
		Metric:   "forward_terminal",
		Timezone: r.Timezone,
		From:     r.FromDate,
		To:       r.ToDate,
		Limit:    i.CompareTrendLimit,
		Series:   series,
	}, nil
}

func (i *ServiceImpl) loadSpaceCompareTrend(ctx context.Context, in *deploystats.CompareQuery, r deploystats.DayRange) (*deploystats.CompareTrend, error) {
	rows, err := i.loadActivity(ctx, r, in.EnvironmentId, in.Namespace)
	if err != nil {
		return nil, err
	}
	want := map[string]struct{}{}
	for _, k := range in.Keys {
		want[k] = struct{}{}
	}
	byKeyDate := map[string]map[string]deploystats.Counters{}
	for _, g := range rows {
		app := strings.TrimSpace(g.AppId)
		if _, ok := want[app]; !ok {
			continue
		}
		m := byKeyDate[app]
		if m == nil {
			m = map[string]deploystats.Counters{}
			byKeyDate[app] = m
		}
		m[g.StatDate] = m[g.StatDate].Add(g.Counters)
	}
	series := make([]*deploystats.CompareSeries, 0, len(in.Keys))
	for _, k := range in.Keys {
		series = append(series, &deploystats.CompareSeries{
			Key:       k,
			AppId:     k,
			Namespace: in.Namespace,
			Name:      k,
			Points:    deploystats.FillTrend(r.FromDate, r.ToDate, byKeyDate[k]),
		})
	}
	i.hydrateCompareAppNames(ctx, series)
	return &deploystats.CompareTrend{
		Window:   r.Window,
		Scope:    deploystats.COMPARE_APPS,
		Metric:   "forward_terminal",
		Timezone: r.Timezone,
		From:     r.FromDate,
		To:       r.ToDate,
		Limit:    i.CompareTrendLimit,
		Series:   series,
	}, nil
}

func (i *ServiceImpl) hydrateCompareSpaceNames(ctx context.Context, series []*deploystats.CompareSeries) {
	if len(series) == 0 {
		return
	}
	rows := make([]*deploystats.NamedRow, 0, len(series))
	for _, s := range series {
		if s == nil {
			continue
		}
		rows = append(rows, &deploystats.NamedRow{Key: s.Key, Namespace: s.Namespace})
	}
	i.hydrateNamespaces(ctx, rows)
	byKey := map[string]string{}
	for _, r := range rows {
		if r != nil && r.Name != "" {
			byKey[r.Key] = r.Name
		}
	}
	for _, s := range series {
		if s == nil {
			continue
		}
		if n := byKey[s.Key]; n != "" {
			s.Name = n
		}
	}
}

func (i *ServiceImpl) hydrateCompareAppNames(ctx context.Context, series []*deploystats.CompareSeries) {
	if len(series) == 0 {
		return
	}
	rows := make([]*deploystats.NamedRow, 0, len(series))
	for _, s := range series {
		if s == nil {
			continue
		}
		rows = append(rows, &deploystats.NamedRow{Key: s.Key, AppId: s.AppId, Namespace: s.Namespace})
	}
	i.hydrateApps(ctx, rows)
	byKey := map[string]string{}
	for _, r := range rows {
		if r != nil && r.Name != "" {
			byKey[r.Key] = r.Name
		}
	}
	for _, s := range series {
		if s == nil {
			continue
		}
		if n := byKey[s.Key]; n != "" {
			s.Name = n
		}
	}
}

func (i *ServiceImpl) loadActivity(ctx context.Context, r deploystats.DayRange, envId, ns string) ([]grainRow, error) {
	var out []grainRow
	if from, to, ok := deploystats.ClosedDays(r); ok {
		cold, err := i.queryDaily(ctx, from, to, envId, ns)
		if err != nil {
			return nil, err
		}
		out = append(out, cold...)
	}
	if r.ToDate >= r.Today {
		hot, err := i.queryHot(ctx, r.TodayStart, r.TodayStart.Add(24*time.Hour), envId, ns)
		if err != nil {
			return nil, err
		}
		for idx := range hot {
			hot[idx].StatDate = r.Today
		}
		out = append(out, hot...)
	}
	return out, nil
}

func (i *ServiceImpl) loadBaseline(ctx context.Context, r deploystats.DayRange, envId, ns string) ([]grainRow, error) {
	days := r.Window.Days()
	if days <= 1 {
		return nil, nil
	}
	fromT, err := time.ParseInLocation("2006-01-02", r.FromDate, i.loc())
	if err != nil {
		return nil, nil
	}
	baseFrom := fromT.AddDate(0, 0, -days).Format("2006-01-02")
	baseTo := fromT.AddDate(0, 0, -1).Format("2006-01-02")
	return i.queryDaily(ctx, baseFrom, baseTo, envId, ns)
}

func (i *ServiceImpl) queryDaily(ctx context.Context, from, to, envId, ns string) ([]grainRow, error) {
	q := datasource.DBFromCtx(ctx).Table((deploystats.DailyFact{}).TableName()).
		Select(`DATE_FORMAT(stat_date, '%Y-%m-%d') as stat_date,
			IFNULL(namespace,'') as namespace,
			IFNULL(app_id,'') as app_id,
			IFNULL(service_id,'') as service_id,
			SUM(forward_terminal) as forward_terminal,
			SUM(success) as success,
			SUM(failed) as failed,
			SUM(cancelled) as cancelled,
			SUM(rollback_terminal) as rollback_terminal,
			SUM(rollback_success) as rollback_success,
			SUM(rollback_failed) as rollback_failed,
			SUM(rollback_cancelled) as rollback_cancelled,
			SUM(change_fail) as change_fail`).
		Where("stat_date >= ? AND stat_date <= ?", from, to)
	if envId != "" {
		q = q.Where("environment_id = ?", envId)
	}
	if ns != "" {
		q = q.Where("namespace = ?", ns)
	}
	var rows []grainRow
	if err := q.Group("stat_date, namespace, app_id, service_id").Find(&rows).Error; err != nil {
		return nil, err
	}
	return rows, nil
}

func (i *ServiceImpl) queryHot(ctx context.Context, from, to time.Time, envId, ns string) ([]grainRow, error) {
	fwd := string(servicedeploy.DEPLOY_INTENT_FORWARD)
	rb := string(servicedeploy.DEPLOY_INTENT_ROLLBACK)
	success := string(servicedeploy.DEPLOY_STATUS_SUCCESS)
	failed := string(servicedeploy.DEPLOY_STATUS_FAILED)
	cancelled := string(servicedeploy.DEPLOY_STATUS_CANCELLED)
	rbSuccess := string(servicedeploy.DEPLOY_STATUS_ROLLBACK_SUCCESS)
	rbFailed := string(servicedeploy.DEPLOY_STATUS_ROLLBACK_FAILED)
	rbCancelled := string(servicedeploy.DEPLOY_STATUS_ROLLBACK_CANCELLED)
	q := datasource.DBFromCtx(ctx).Table("mdeploy_service_deploys AS d").
		Select(`
			IFNULL(d.namespace,'') as namespace,
			IFNULL(d.app_id,'') as app_id,
			IFNULL(d.service_id,'') as service_id,
			SUM(CASE WHEN d.deploy_intent = ? AND d.status IN (?, ?, ?) THEN 1 ELSE 0 END) as forward_terminal,
			SUM(CASE WHEN d.deploy_intent = ? AND d.status = ? THEN 1 ELSE 0 END) as success,
			SUM(CASE WHEN d.deploy_intent = ? AND d.status = ? THEN 1 ELSE 0 END) as failed,
			SUM(CASE WHEN d.deploy_intent = ? AND d.status = ? THEN 1 ELSE 0 END) as cancelled,
			SUM(CASE WHEN d.deploy_intent = ? AND d.status IN (?, ?, ?) THEN 1 ELSE 0 END) as rollback_terminal,
			SUM(CASE WHEN d.deploy_intent = ? AND d.status = ? THEN 1 ELSE 0 END) as rollback_success,
			SUM(CASE WHEN d.deploy_intent = ? AND d.status = ? THEN 1 ELSE 0 END) as rollback_failed,
			SUM(CASE WHEN d.deploy_intent = ? AND d.status = ? THEN 1 ELSE 0 END) as rollback_cancelled,
			SUM(CASE WHEN d.deploy_intent = ? AND d.status = ? AND r.id IS NOT NULL AND r.deploy_intent = ? AND r.status = ? THEN 1 ELSE 0 END) as change_fail
		`,
			fwd, success, failed, cancelled,
			fwd, success,
			fwd, failed,
			fwd, cancelled,
			rb, rbSuccess, rbFailed, rbCancelled,
			rb, rbSuccess,
			rb, rbFailed,
			rb, rbCancelled,
			rb, rbSuccess, fwd, success,
		).
		Joins("LEFT JOIN mdeploy_service_deploys r ON r.id = d.replaced_service_deploy_id").
		Where("d.finished_at >= ? AND d.finished_at < ?", from, to)
	if envId != "" {
		q = q.Where("d.environment_id = ?", envId)
	}
	if ns != "" {
		q = q.Where("d.namespace = ?", ns)
	}
	var rows []grainRow
	if err := q.Group("d.namespace, d.app_id, d.service_id").Find(&rows).Error; err != nil {
		return nil, err
	}
	return rows, nil
}

func (i *ServiceImpl) countInFlight(ctx context.Context, envId, ns string) (int64, error) {
	q := datasource.DBFromCtx(ctx).Table("mdeploy_service_deploys").
		Where("status IN ?", servicedeploy.InFlightStatuses())
	if envId != "" {
		q = q.Where("environment_id = ?", envId)
	}
	if ns != "" {
		q = q.Where("namespace = ?", ns)
	}
	var n int64
	if err := q.Count(&n).Error; err != nil {
		return 0, err
	}
	return n, nil
}

func (i *ServiceImpl) loadOccupancy(ctx context.Context, envId string) (deploystats.Occupancy, map[string]*occRow, error) {
	idleCutoff := time.Now().Add(-time.Duration(i.IdleAfterDays) * 24 * time.Hour)
	var rows []occRow
	err := datasource.DBFromCtx(ctx).Table((&deployunit.DeployUnit{}).TableName()).
		Select(`IFNULL(namespace,'') as namespace,
			COUNT(*) as unit_count,
			COUNT(DISTINCT service_id) as service_count,
			COUNT(DISTINCT app_id) as app_count,
			SUM(CASE
				WHEN phase IN ('degraded','failed','unknown') THEN 1
				WHEN phase = 'running' AND desired_replicas > 0 AND ready_replicas < desired_replicas THEN 1
				WHEN phase IS NULL OR phase = '' THEN 1
				ELSE 0 END) as unhealthy_count,
			SUM(CASE WHEN last_success_finished_at IS NULL OR last_success_finished_at < ? THEN 1 ELSE 0 END) as idle_count,
			MAX(last_deploy_finished_at) as last_deploy_at`, idleCutoff).
		Where("status = ? AND environment_id = ?", deployunit.UNIT_STATUS_ACTIVE, envId).
		Group("namespace").
		Find(&rows).Error
	if err != nil {
		return deploystats.Occupancy{}, nil, err
	}
	by := map[string]*occRow{}
	occ := deploystats.Occupancy{}
	for idx := range rows {
		row := rows[idx]
		by[row.Namespace] = &row
		occ.NamespaceCount++
		occ.UnitCount += row.UnitCount
		occ.ServiceCount += row.ServiceCount
		occ.AppCount += row.AppCount
		occ.UnhealthyCount += row.UnhealthyCount
		occ.IdleCount += row.IdleCount
	}
	return occ, by, nil
}

func (i *ServiceImpl) loadAppOccupancy(ctx context.Context, envId, ns string) ([]appOccRow, error) {
	q := datasource.DBFromCtx(ctx).Table((&deployunit.DeployUnit{}).TableName()).
		Select(`IFNULL(namespace,'') as namespace,
			IFNULL(app_id,'') as app_id,
			COUNT(*) as unit_count,
			COUNT(DISTINCT service_id) as service_count,
			MAX(last_deploy_finished_at) as last_deploy_at`).
		Where("status = ?", deployunit.UNIT_STATUS_ACTIVE)
	if envId != "" {
		q = q.Where("environment_id = ?", envId)
	}
	if ns != "" {
		q = q.Where("namespace = ?", ns)
	}
	var rows []appOccRow
	if err := q.Group("namespace, app_id").Find(&rows).Error; err != nil {
		return nil, err
	}
	return rows, nil
}

func (i *ServiceImpl) loadServiceOccupancy(ctx context.Context, envId, ns string) ([]svcOccRow, error) {
	q := datasource.DBFromCtx(ctx).Table((&deployunit.DeployUnit{}).TableName()).
		Select(`IFNULL(namespace,'') as namespace,
			IFNULL(app_id,'') as app_id,
			IFNULL(service_id,'') as service_id,
			COUNT(*) as unit_count,
			MAX(last_deploy_finished_at) as last_deploy_at`).
		Where("status = ?", deployunit.UNIT_STATUS_ACTIVE)
	if envId != "" {
		q = q.Where("environment_id = ?", envId)
	}
	if ns != "" {
		q = q.Where("namespace = ?", ns)
	}
	var rows []svcOccRow
	if err := q.Group("namespace, app_id, service_id").Find(&rows).Error; err != nil {
		return nil, err
	}
	return rows, nil
}

func occupancySpaceRow(ns string, o *occRow) *deploystats.NamedRow {
	row := &deploystats.NamedRow{Key: ns, Namespace: ns, Summary: deploystats.Counters{}.Summary()}
	applySpaceOccupancy(row, o)
	return row
}

func applySpaceOccupancy(row *deploystats.NamedRow, o *occRow) {
	if row == nil || o == nil {
		return
	}
	row.UnitCount = o.UnitCount
	row.ServiceCount = o.ServiceCount
	if row.LastDeployAt == nil {
		row.LastDeployAt = o.LastDeployAt
	}
}

func mergeOccupancySpaces(spaces []*deploystats.NamedRow, occ map[string]*occRow) []*deploystats.NamedRow {
	seen := map[string]struct{}{}
	for _, s := range spaces {
		if s == nil {
			continue
		}
		seen[s.Key] = struct{}{}
		applySpaceOccupancy(s, occ[s.Key])
	}
	for ns, o := range occ {
		if ns == "" || o == nil {
			continue
		}
		if _, ok := seen[ns]; ok {
			continue
		}
		spaces = append(spaces, occupancySpaceRow(ns, o))
	}
	return spaces
}

func mergeOccupancyApps(apps []*deploystats.NamedRow, occ []appOccRow) []*deploystats.NamedRow {
	index := map[string]*appOccRow{}
	for i := range occ {
		o := &occ[i]
		if o.AppId == "" {
			continue
		}
		index[o.Namespace+"\x00"+o.AppId] = o
	}
	seen := map[string]struct{}{}
	for _, a := range apps {
		if a == nil {
			continue
		}
		k := a.Namespace + "\x00" + a.AppId
		seen[k] = struct{}{}
		if o := index[k]; o != nil {
			a.UnitCount = o.UnitCount
			a.ServiceCount = o.ServiceCount
			if a.LastDeployAt == nil {
				a.LastDeployAt = o.LastDeployAt
			}
		}
	}
	for k, o := range index {
		if _, ok := seen[k]; ok {
			continue
		}
		apps = append(apps, &deploystats.NamedRow{
			Key:          o.AppId,
			Namespace:    o.Namespace,
			AppId:        o.AppId,
			UnitCount:    o.UnitCount,
			ServiceCount: o.ServiceCount,
			LastDeployAt: o.LastDeployAt,
			Summary:      deploystats.Counters{}.Summary(),
		})
	}
	return apps
}

func mergeOccupancyServices(svcs []*deploystats.NamedRow, occ []svcOccRow) []*deploystats.NamedRow {
	index := map[string]*svcOccRow{}
	for i := range occ {
		o := &occ[i]
		if o.ServiceId == "" {
			continue
		}
		index[o.AppId+"\x00"+o.ServiceId] = o
	}
	seen := map[string]struct{}{}
	for _, s := range svcs {
		if s == nil {
			continue
		}
		k := s.AppId + "\x00" + s.ServiceId
		seen[k] = struct{}{}
		if o := index[k]; o != nil {
			s.UnitCount = o.UnitCount
			if s.LastDeployAt == nil {
				s.LastDeployAt = o.LastDeployAt
			}
		}
	}
	for k, o := range index {
		if _, ok := seen[k]; ok {
			continue
		}
		svcs = append(svcs, &deploystats.NamedRow{
			Key:          o.ServiceId,
			Namespace:    o.Namespace,
			AppId:        o.AppId,
			ServiceId:    o.ServiceId,
			UnitCount:    o.UnitCount,
			LastDeployAt: o.LastDeployAt,
			Summary:      deploystats.Counters{}.Summary(),
		})
	}
	return svcs
}

func sumRows(rows []grainRow) deploystats.Counters {
	var c deploystats.Counters
	for _, r := range rows {
		c = c.Add(r.Counters)
	}
	return c
}

func byDate(rows []grainRow) map[string]deploystats.Counters {
	out := map[string]deploystats.Counters{}
	for _, r := range rows {
		if r.StatDate == "" {
			continue
		}
		out[r.StatDate] = out[r.StatDate].Add(r.Counters)
	}
	return out
}

func rollupBy(rows []grainRow, keyFn func(grainRow) string, build func(string, deploystats.Counters) *deploystats.NamedRow) []*deploystats.NamedRow {
	acc := map[string]deploystats.Counters{}
	order := make([]string, 0)
	for _, r := range rows {
		k := keyFn(r)
		if k == "" {
			continue
		}
		if _, ok := acc[k]; !ok {
			order = append(order, k)
		}
		acc[k] = acc[k].Add(r.Counters)
	}
	out := make([]*deploystats.NamedRow, 0, len(order))
	for _, k := range order {
		if row := build(k, acc[k]); row != nil {
			out = append(out, row)
		}
	}
	return out
}

func attachApps(spaces, apps []*deploystats.NamedRow, limit int) {
	if limit <= 0 {
		limit = 5
	}
	buckets := map[string][]*deploystats.NamedRow{}
	for _, a := range apps {
		if a == nil {
			continue
		}
		buckets[a.Namespace] = append(buckets[a.Namespace], a)
	}
	for _, s := range spaces {
		if s == nil {
			continue
		}
		items := buckets[s.Key]
		if len(items) > limit {
			items = items[:limit]
		}
		s.Apps = items
	}
}

func attachServices(apps, svcs []*deploystats.NamedRow, limit int) {
	if limit <= 0 {
		limit = 5
	}
	buckets := map[string][]*deploystats.NamedRow{}
	for _, s := range svcs {
		if s == nil {
			continue
		}
		buckets[s.AppId] = append(buckets[s.AppId], s)
	}
	for _, a := range apps {
		if a == nil {
			continue
		}
		items := buckets[a.Key]
		if len(items) > limit {
			items = items[:limit]
		}
		a.Services = items
		if a.ServiceCount == 0 {
			a.ServiceCount = int64(len(buckets[a.Key]))
		}
	}
}

func flattenApps(spaces []*deploystats.NamedRow) []*deploystats.NamedRow {
	var out []*deploystats.NamedRow
	for _, s := range spaces {
		if s == nil {
			continue
		}
		out = append(out, s.Apps...)
	}
	return out
}

func flattenServices(apps []*deploystats.NamedRow) []*deploystats.NamedRow {
	var out []*deploystats.NamedRow
	for _, a := range apps {
		if a == nil {
			continue
		}
		out = append(out, a.Services...)
	}
	return out
}

func sortSpaces(items []*deploystats.NamedRow, by deploystats.SORT) {
	sort.SliceStable(items, func(i, j int) bool {
		a, b := items[i], items[j]
		if a == nil {
			return false
		}
		if b == nil {
			return true
		}
		switch by {
		case deploystats.SORT_FAIL:
			return a.Failed > b.Failed
		case deploystats.SORT_ROLLBACK:
			ra, rb := a.RollbackRate, b.RollbackRate
			av, bv := 0.0, 0.0
			if ra != nil {
				av = *ra
			}
			if rb != nil {
				bv = *rb
			}
			if av == bv {
				return a.RollbackSuccess > b.RollbackSuccess
			}
			return av > bv
		case deploystats.SORT_UNITS:
			return a.UnitCount > b.UnitCount
		case deploystats.SORT_IDLE:
			if a.LastDeployAt == nil && b.LastDeployAt == nil {
				return a.Key < b.Key
			}
			if a.LastDeployAt == nil {
				return true
			}
			if b.LastDeployAt == nil {
				return false
			}
			return a.LastDeployAt.Before(*b.LastDeployAt)
		default:
			if a.ForwardTerminal == b.ForwardTerminal {
				return a.UnitCount > b.UnitCount
			}
			return a.ForwardTerminal > b.ForwardTerminal
		}
	})
}
