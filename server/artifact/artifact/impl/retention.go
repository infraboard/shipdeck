package impl

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/infraboard/shipdeck/server/artifact/artifact"
	"github.com/infraboard/shipdeck/server/cmdb/environment"
	"github.com/infraboard/shipdeck/server/flow/event"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"gorm.io/gorm"
)

// GetRetentionPolicy 读取环境制品保留策略。
func (i *ArtifactServiceImpl) GetRetentionPolicy(ctx context.Context, in *artifact.GetRetentionPolicyRequest) (*artifact.ArtifactRetentionPolicy, error) {
	if err := in.Validate(); err != nil {
		return nil, exception.NewBadRequest("%s", err)
	}
	env, err := environment.GetService().DescribeEnvironment(ctx, environment.NewDescribeEnvironmentRequest(in.EnvironmentId))
	if err != nil {
		return nil, err
	}

	pol := &artifact.ArtifactRetentionPolicy{}
	err = datasource.DBFromCtx(ctx).Where("environment_id = ?", env.Id).First(pol).Error
	if err == gorm.ErrRecordNotFound {
		def := artifact.DefaultRetentionPolicy(env.Id)
		def.Namespace = env.Namespace
		return def, nil
	}
	if err != nil {
		return nil, err
	}
	pol.Normalize()
	return pol, nil
}

// UpdateRetentionPolicy 更新环境制品保留策略。
func (i *ArtifactServiceImpl) UpdateRetentionPolicy(ctx context.Context, in *artifact.UpdateRetentionPolicyRequest) (*artifact.ArtifactRetentionPolicy, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	in.Normalize()
	if err := in.Validate(); err != nil {
		return nil, exception.NewBadRequest("%s", err)
	}
	env, err := environment.GetService().DescribeEnvironment(ctx, environment.NewDescribeEnvironmentRequest(in.EnvironmentId))
	if err != nil {
		return nil, err
	}

	pol, err := i.GetRetentionPolicy(ctx, &artifact.GetRetentionPolicyRequest{EnvironmentId: env.Id})
	if err != nil {
		return nil, err
	}
	isNew := pol.CreateAt.IsZero() || pol.Id == ""
	existing := &artifact.ArtifactRetentionPolicy{}
	dbErr := datasource.DBFromCtx(ctx).Where("environment_id = ?", env.Id).First(existing).Error
	if dbErr == nil {
		pol = existing
		isNew = false
	} else if dbErr != gorm.ErrRecordNotFound {
		return nil, dbErr
	} else {
		pol = artifact.DefaultRetentionPolicy(env.Id)
		pol.Namespace = env.Namespace
		isNew = true
	}

	if in.Enabled != nil {
		pol.Enabled = *in.Enabled
	}
	if in.KeepLast != nil {
		pol.KeepLast = *in.KeepLast
	}
	if in.PendingTTLDays != nil {
		pol.PendingTTLDays = *in.PendingTTLDays
	}
	if in.DeprecatedTTLDays != nil {
		pol.DeprecatedTTLDays = *in.DeprecatedTTLDays
	}
	if in.YankedTTLDays != nil {
		pol.YankedTTLDays = *in.YankedTTLDays
	}
	if in.ProtectRecentDeploys != nil {
		pol.ProtectRecentDeploys = *in.ProtectRecentDeploys
	}
	if in.VariantOverrides != nil {
		pol.VariantOverrides = in.VariantOverrides
	}
	pol.Namespace = env.Namespace
	pol.UpdateBy = in.UpdateBy
	now := time.Now()
	pol.UpdateAt = &now
	pol.Normalize()
	if err := pol.Validate(); err != nil {
		return nil, err
	}

	if isNew {
		if err := datasource.DBFromCtx(ctx).Create(pol).Error; err != nil {
			return nil, err
		}
	} else {
		if err := datasource.DBFromCtx(ctx).Where("id = ?", pol.Id).Save(pol).Error; err != nil {
			return nil, err
		}
	}

	msg := fmt.Sprintf("更新制品清理策略：keep_last=%d, pending_ttl=%dd, deprecated_ttl=%dd, enabled=%v",
		pol.KeepLast, pol.PendingTTLDays, pol.DeprecatedTTLDays, pol.Enabled)
	i.recordEnvEvent(ctx, env, event.TypeEnvironmentArtifactRetentionUpdated, msg, in.UpdateBy)
	return pol, nil
}

// RunGC 执行环境制品清理。
func (i *ArtifactServiceImpl) RunGC(ctx context.Context, in *artifact.RunGCRequest) (*artifact.RunGCResult, error) {
	if err := in.Validate(); err != nil {
		return nil, exception.NewBadRequest("%s", err)
	}
	env, err := environment.GetService().DescribeEnvironment(ctx, environment.NewDescribeEnvironmentRequest(in.EnvironmentId))
	if err != nil {
		return nil, err
	}
	pol, err := i.GetRetentionPolicy(ctx, &artifact.GetRetentionPolicyRequest{EnvironmentId: env.Id})
	if err != nil {
		return nil, err
	}

	result := &artifact.RunGCResult{
		EnvironmentId: env.Id,
		DryRun:        in.DryRun,
		DeletedIds:    []string{},
	}

	// 1) TTL 清理
	ttlDep, ttlDel, ttlIds, err := i.purgeByTTL(ctx, env.Id, pol, in.DryRun)
	if err != nil {
		return nil, err
	}
	result.DeprecatedCount += ttlDep
	result.DeletedCount += ttlDel
	result.DeletedIds = append(result.DeletedIds, ttlIds...)

	// 2) 按矩阵格 keep_last
	type cell struct {
		// ServiceId：服务 Id。
		ServiceId string
		// Type：类型。
		Type artifact.ARTIFACT_TYPE
		// Slot：制品槽位。
		Slot string
		// Variant：制品变体。
		Variant string
		// Platform：平台架构。
		Platform string
	}
	var cells []cell
	rows, err := datasource.DBFromCtx(ctx).Raw(`
		SELECT DISTINCT service_id, type, slot, variant, platform
		FROM mflow_app_artifacts WHERE environment_id = ?`, env.Id).Rows()
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var c cell
		if err := rows.Scan(&c.ServiceId, &c.Type, &c.Slot, &c.Variant, &c.Platform); err != nil {
			return nil, err
		}
		cells = append(cells, c)
	}

	for _, c := range cells {
		dep, del, ids, err := i.trimKeepLast(ctx, env.Id, env.Namespace, c.ServiceId, c.Type, c.Slot, c.Variant, c.Platform, in.DryRun, true)
		if err != nil {
			return nil, err
		}
		result.DeprecatedCount += dep
		result.DeletedCount += del
		result.DeletedIds = append(result.DeletedIds, ids...)
	}

	// 3) 孤儿证据扫尾（跨环境：digest / artifact_id 已无制品引用）
	evN, err := i.gcOrphanEvidence(ctx, in.DryRun)
	if err != nil {
		return nil, err
	}
	result.EvidenceDeletedCount = evN

	if in.DryRun {
		result.Message = fmt.Sprintf("预览清理：将弃用 %d、删除 %d 条本环境制品；另将清理 %d 条全局孤儿证据（无任何制品引用的 digest/artifact_id）",
			result.DeprecatedCount, result.DeletedCount, result.EvidenceDeletedCount)
	} else {
		result.Message = fmt.Sprintf("清理完成：弃用 %d、删除 %d 条本环境制品；已清理 %d 条全局孤儿证据（无任何制品引用的 digest/artifact_id）",
			result.DeprecatedCount, result.DeletedCount, result.EvidenceDeletedCount)
		i.recordEnvEvent(ctx, env, event.TypeEnvironmentArtifactGC, result.Message, in.Operator)
	}
	return result, nil
}

func (i *ArtifactServiceImpl) purgeByTTL(ctx context.Context, envId string, pol *artifact.ArtifactRetentionPolicy, dryRun bool) (deprecated, deleted int, ids []string, err error) {
	now := time.Now()
	db := datasource.DBFromCtx(ctx)

	// pending
	if pol.PendingTTLDays > 0 {
		cutoff := now.AddDate(0, 0, -pol.PendingTTLDays)
		var list []*artifact.AppArtifact
		if err = db.Where("environment_id = ? AND status = ? AND create_at < ? AND pinned = ?",
			envId, artifact.STATUS_PENDING, cutoff, false).Find(&list).Error; err != nil {
			return
		}
		for _, a := range list {
			if a.StoragePriority == artifact.PRIORITY_PERMANENT {
				continue
			}
			ids = append(ids, a.Id)
			deleted++
			if !dryRun {
				i.hardDeleteArtifactRow(ctx, a)
			}
		}
	}

	// yanked
	if pol.YankedTTLDays > 0 {
		cutoff := now.AddDate(0, 0, -pol.YankedTTLDays)
		var list []*artifact.AppArtifact
		if err = db.Where("environment_id = ? AND status = ? AND create_at < ? AND pinned = ?",
			envId, artifact.STATUS_YANKED, cutoff, false).Find(&list).Error; err != nil {
			return
		}
		for _, a := range list {
			if a.StoragePriority == artifact.PRIORITY_PERMANENT {
				continue
			}
			ids = append(ids, a.Id)
			deleted++
			if !dryRun {
				i.hardDeleteArtifactRow(ctx, a)
			}
		}
	}

	// deprecated → delete
	if pol.DeprecatedTTLDays > 0 {
		cutoff := now.AddDate(0, 0, -pol.DeprecatedTTLDays)
		var list []*artifact.AppArtifact
		if err = db.Where("environment_id = ? AND status = ? AND create_at < ? AND pinned = ?",
			envId, artifact.STATUS_DEPRECATED, cutoff, false).Find(&list).Error; err != nil {
			return
		}
		protected := i.protectedArtifactIDs(ctx, envId, pol)
		for _, a := range list {
			if a.StoragePriority == artifact.PRIORITY_PERMANENT {
				continue
			}
			if protected[a.Id] || (a.Digest != "" && protected["digest:"+a.Digest]) {
				continue
			}
			ids = append(ids, a.Id)
			deleted++
			if !dryRun {
				i.hardDeleteArtifactRow(ctx, a)
			}
		}
	}
	return
}

func (i *ArtifactServiceImpl) trimKeepLast(
	ctx context.Context,
	envId, ns, serviceId string,
	typ artifact.ARTIFACT_TYPE,
	slot, variant, platform string,
	dryRun bool,
	force bool,
) (deprecated, deleted int, ids []string, err error) {
	pol, err := i.GetRetentionPolicy(ctx, &artifact.GetRetentionPolicyRequest{EnvironmentId: envId, Namespace: ns})
	if err != nil {
		return
	}
	if !force && !pol.Enabled {
		return
	}
	keep := pol.KeepLastForVariant(variant)
	if keep <= 0 {
		keep = 30
	}

	var list []*artifact.AppArtifact
	q := datasource.DBFromCtx(ctx).
		Where("environment_id = ? AND service_id = ? AND type = ? AND slot = ? AND variant = ? AND platform = ?",
			envId, serviceId, typ, slot, variant, platform).
		Where("status IN ?", []artifact.ARTIFACT_STATUS{artifact.STATUS_AVAILABLE, artifact.STATUS_DEPRECATED}).
		Order("create_at DESC")
	if err = q.Find(&list).Error; err != nil {
		return
	}
	if len(list) <= keep {
		return
	}

	protected := i.protectedArtifactIDs(ctx, envId, pol)
	overflow := list[keep:]
	now := time.Now()
	for _, a := range overflow {
		if a.Pinned || a.StoragePriority == artifact.PRIORITY_PERMANENT {
			continue
		}
		if protected[a.Id] || (a.Digest != "" && protected["digest:"+a.Digest]) {
			continue
		}
		ids = append(ids, a.Id)
		if a.Status == artifact.STATUS_AVAILABLE {
			deprecated++
			if !dryRun {
				a.Status = artifact.STATUS_DEPRECATED
				a.UpdateAt = &now
				_ = datasource.DBFromCtx(ctx).Where("id = ?", a.Id).Save(a).Error
			}
		} else {
			deleted++
			if !dryRun {
				i.hardDeleteArtifactRow(ctx, a)
			}
		}
	}
	return
}

func (i *ArtifactServiceImpl) protectedArtifactIDs(ctx context.Context, envId string, pol *artifact.ArtifactRetentionPolicy) map[string]bool {
	out := map[string]bool{}
	_ = pol
	type row struct {
		// WorkloadSpec：工作负载规格。
		WorkloadSpec json.RawMessage `gorm:"column:workload_spec"`
	}
	var rows []row
	if err := datasource.DBFromCtx(ctx).Table("mdeploy_deploy_units").
		Select("workload_spec").
		Where("environment_id = ?", envId).
		Find(&rows).Error; err != nil {
		return out
	}

	type refKey struct {
		// Ref 是制品引用（仓库或 URI）。
		Ref string
		// Tag 是镜像 tag 或版本标签。
		Tag string
	}
	refTags := map[refKey]struct{}{}

	for _, r := range rows {
		if len(r.WorkloadSpec) == 0 {
			continue
		}
		var ws struct {
			// ArtifactId：制品 Id。
			ArtifactId string `json:"artifact_id" description:"制品 Id"`
			// ArtifactRef：制品引用。
			ArtifactRef string `json:"artifact_ref" description:"制品引用"`
			// ArtifactTag：制品 Tag。
			ArtifactTag string `json:"artifact_tag" description:"制品 Tag"`
		}
		if json.Unmarshal(r.WorkloadSpec, &ws) != nil {
			continue
		}
		if id := strings.TrimSpace(ws.ArtifactId); id != "" {
			out[id] = true
		}
		ref := strings.TrimSpace(ws.ArtifactRef)
		tag := strings.TrimSpace(ws.ArtifactTag)
		if ref != "" && tag != "" {
			refTags[refKey{Ref: ref, Tag: tag}] = struct{}{}
		}
	}

	if len(refTags) == 0 {
		return out
	}
	// 将 Unit 上的 ref+tag 解析为制品 Id / digest，供 trim/TTL 命中
	var arts []*artifact.AppArtifact
	if err := datasource.DBFromCtx(ctx).
		Where("environment_id = ? AND status IN ?", envId,
			[]artifact.ARTIFACT_STATUS{artifact.STATUS_AVAILABLE, artifact.STATUS_DEPRECATED}).
		Find(&arts).Error; err != nil {
		return out
	}
	for _, a := range arts {
		if a == nil {
			continue
		}
		key := refKey{Ref: strings.TrimSpace(a.Repository), Tag: strings.TrimSpace(a.Tag)}
		if _, ok := refTags[key]; !ok {
			// 兼容 URI 作 ref
			key2 := refKey{Ref: strings.TrimSpace(a.URI), Tag: strings.TrimSpace(a.Tag)}
			if _, ok2 := refTags[key2]; !ok2 {
				continue
			}
		}
		out[a.Id] = true
		if dig := strings.TrimSpace(a.Digest); dig != "" {
			out["digest:"+dig] = true
		}
	}
	return out
}
