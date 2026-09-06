package impl

import (
	"context"
	"strings"

	"github.com/infraboard/shipdeck/server/cmdb/environment"
	"github.com/infraboard/shipdeck/server/flow/application"
	"github.com/infraboard/shipdeck/server/mdeploy/apprelease"

	"github.com/infraboard/mcube/v2/ioc/config/datasource"
)

func releaseHasCriticalMember(ctx context.Context, namespace string, members []apprelease.ReleaseMember) (bool, error) {
	if len(members) == 0 {
		return false, nil
	}
	ids := make([]string, 0, len(members))
	seen := map[string]struct{}{}
	for _, m := range members {
		sid := strings.TrimSpace(m.ServiceId)
		if sid == "" {
			continue
		}
		if _, ok := seen[sid]; ok {
			continue
		}
		seen[sid] = struct{}{}
		ids = append(ids, sid)
	}
	if len(ids) == 0 {
		return false, nil
	}
	q := datasource.DBFromCtx(ctx).Model(&application.AppService{}).
		Select("id", "criticality").
		Where("id IN ?", ids)
	if ns := strings.TrimSpace(namespace); ns != "" {
		q = q.Where("namespace = ?", ns)
	}
	var rows []application.AppService
	if err := q.Find(&rows).Error; err != nil {
		return false, err
	}
	for _, row := range rows {
		if row.Criticality == application.CRITICALITY_CRITICAL {
			return true, nil
		}
	}
	return false, nil
}

func (i *ApplicationReleaseServiceImpl) assertCriticalSodForStage(
	ctx context.Context,
	rel *apprelease.ApplicationRelease,
	stage *apprelease.ReleaseStage,
) error {
	if rel == nil || stage == nil {
		return nil
	}
	enabled, err := apprelease.ResolveRequireCriticalSodDisjoint(ctx, rel.Namespace)
	if err != nil {
		return err
	}
	if !enabled {
		return nil
	}
	hasCritical, err := releaseHasCriticalMember(ctx, rel.Namespace, rel.Members)
	if err != nil {
		return err
	}
	if !hasCritical {
		return nil
	}
	envID := strings.TrimSpace(stage.EnvironmentId)
	if envID == "" {
		return nil
	}
	env, err := environment.GetService().DescribeEnvironment(ctx, environment.NewDescribeEnvironmentRequest(envID))
	if err != nil {
		return err
	}
	return apprelease.AssertCriticalSodDisjointIfRequired(true, true, env, true)
}

func (i *ApplicationReleaseServiceImpl) assertCriticalSodForReleasePath(
	ctx context.Context,
	rel *apprelease.ApplicationRelease,
) error {
	if rel == nil {
		return nil
	}
	enabled, err := apprelease.ResolveRequireCriticalSodDisjoint(ctx, rel.Namespace)
	if err != nil {
		return err
	}
	if !enabled {
		return nil
	}
	hasCritical, err := releaseHasCriticalMember(ctx, rel.Namespace, rel.Members)
	if err != nil {
		return err
	}
	if !hasCritical {
		return nil
	}
	seen := map[string]struct{}{}
	for idx := range rel.Stages {
		envID := strings.TrimSpace(rel.Stages[idx].EnvironmentId)
		if envID == "" {
			continue
		}
		if _, ok := seen[envID]; ok {
			continue
		}
		seen[envID] = struct{}{}
		env, err := environment.GetService().DescribeEnvironment(ctx, environment.NewDescribeEnvironmentRequest(envID))
		if err != nil {
			return err
		}
		if err := apprelease.AssertCriticalSodDisjointIfRequired(true, true, env, true); err != nil {
			return err
		}
	}
	return nil
}
