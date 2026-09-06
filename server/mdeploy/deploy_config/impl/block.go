package impl

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/infraboard/shipdeck/server/flow/event"
	deployconfig "github.com/infraboard/shipdeck/server/mdeploy/deploy_config"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"github.com/infraboard/mcube/v2/types"
	"gorm.io/gorm"
)

func (i *DeployConfigServiceImpl) CreateConfigBlock(ctx context.Context, in *deployconfig.CreateConfigBlockRequest) (*deployconfig.ConfigBlock, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	in.Normalize()

	policy, err := i.resolveEffectivePolicy(ctx, in.EnvironmentId, in.Namespace)
	if err != nil {
		return nil, err
	}
	if in.Visibility == deployconfig.VISIBILITY_PUBLIC {
		if in.WriteMode == "" {
			in.WriteMode = policy.PublicWriteModeDefault
		}
		if policy.RequireServiceScopeOnCreate && in.ShareScope != deployconfig.SHARE_SCOPE_SERVICES {
			return nil, exception.NewBadRequest("本环境要求公共块 share_scope=services")
		}
	}

	if in.Visibility == deployconfig.VISIBILITY_PRIVATE {
		unit, err := i.getUnit(ctx, in.OwnerDeployUnitId, in.Namespace)
		if err != nil {
			return nil, err
		}
		if unit.EnvironmentId != in.EnvironmentId {
			return nil, exception.NewBadRequest("owner 部署单元环境与配置块 environment_id 不一致")
		}
		if strings.TrimSpace(in.Name) == "" {
			in.Name = deployconfig.AutoPrivateBlockName(unit.Name, string(in.Kind))
		}
	}

	if err := in.Validate(); err != nil {
		return nil, exception.NewBadRequest("%s", err)
	}

	db := datasource.DBFromCtx(ctx)
	var count int64
	if err := db.Model(&deployconfig.ConfigBlock{}).
		Where("namespace = ? AND environment_id = ? AND name = ?", in.Namespace, in.EnvironmentId, in.Name).
		Count(&count).Error; err != nil {
		return nil, err
	}
	if count > 0 {
		return nil, exception.NewConflict("config block %s already exists in environment", in.Name)
	}

	ins := deployconfig.NewConfigBlock(in.CreateConfigBlockSpec)
	content := ins.ContentSnapshot()
	rev := deployconfig.NewConfigBlockRevision(ins.Id, 1, content, "initial", in.CreateBy)

	err = db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(ins).Error; err != nil {
			return err
		}
		return tx.Create(rev).Error
	})
	if err != nil {
		return nil, err
	}

	if in.Visibility == deployconfig.VISIBILITY_PRIVATE {
		if _, err := i.ensureDeployConfigInternalByID(ctx, in.OwnerDeployUnitId, in.Namespace, in.CreateBy); err != nil {
			i.log.Warn().Msgf("ensure deploy config: %s", err)
		}
	}

	recordBlockEvent(ctx, ins, event.TypeConfigBlockCreated, "创建配置块", in.CreateBy)
	return desensitizeBlock(ins), nil
}

func (i *DeployConfigServiceImpl) ensureDeployConfigInternalByID(ctx context.Context, unitID, ns, createBy string) (*deployconfig.DeployConfig, error) {
	unit, err := i.getUnit(ctx, unitID, ns)
	if err != nil {
		return nil, err
	}
	return i.ensureDeployConfigInternal(ctx, unit, createBy)
}

func (i *DeployConfigServiceImpl) UpdateConfigBlock(ctx context.Context, in *deployconfig.UpdateConfigBlockRequest) (*deployconfig.ConfigBlock, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	in.Normalize()
	if err := in.Validate(); err != nil {
		return nil, err
	}
	ins, err := i.getBlock(ctx, in.ConfigBlockId, in.Namespace)
	if err != nil {
		return nil, err
	}
	if in.BaseRevision != nil && *in.BaseRevision != ins.Revision {
		return nil, exception.NewConflict("base_revision mismatch: current=%d base=%d", ins.Revision, *in.BaseRevision)
	}
	if err := i.assertBlockWritable(ctx, ins, in.UpdateBy); err != nil {
		return nil, err
	}

	switch ins.Kind {
	case deployconfig.BLOCK_KIND_ENV:
		if err := validateEnvEntriesLocal(in.EnvEntries); err != nil {
			return nil, err
		}
		ins.EnvEntries = in.EnvEntries
		ins.FileFormat = ""
		ins.FileContent = ""
	case deployconfig.BLOCK_KIND_FILE:
		if in.FileFormat != "" {
			ins.FileFormat = in.FileFormat
		}
		if in.FileEntries != nil {
			ins.FileEntries = in.FileEntries
		}
		if in.FileContent != "" {
			ins.FileContent = in.FileContent
		}
		deployconfig.NormalizeFileBlockFields(&ins.CreateConfigBlockSpec)
		if len(ins.FileEntries) == 0 {
			return nil, exception.NewBadRequest("file block requires at least one file entry")
		}
		if err := deployconfig.ValidateFileBlockEntries(ins.FileFormat, ins.FileEntries); err != nil {
			return nil, err
		}
		ins.EnvEntries = nil
	}

	now := time.Now()
	ins.Revision++
	ins.UpdateAt = &now
	ins.UpdateBy = in.UpdateBy
	content := ins.ContentSnapshot()
	summary := in.ChangeSummary
	if summary == "" {
		summary = fmt.Sprintf("update to revision %d", ins.Revision)
	}
	rev := deployconfig.NewConfigBlockRevision(ins.Id, ins.Revision, content, summary, in.UpdateBy)

	err = datasource.DBFromCtx(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("id = ?", ins.Id).Save(ins).Error; err != nil {
			return err
		}
		return tx.Create(rev).Error
	})
	if err != nil {
		return nil, err
	}
	_ = i.markFollowersDraft(ctx, ins.Id, ins.Namespace)
	recordBlockEvent(ctx, ins, event.TypeConfigBlockUpdated, "更新配置块内容", in.UpdateBy)
	return desensitizeBlock(ins), nil
}

func validateEnvEntriesLocal(entries []deployconfig.EnvEntry) error {
	// reuse model validation via temporary spec
	spec := deployconfig.CreateConfigBlockSpec{
		Namespace: "x", EnvironmentId: "x", Name: "x",
		Kind: deployconfig.BLOCK_KIND_ENV, Visibility: deployconfig.VISIBILITY_PRIVATE,
		OwnerDeployUnitId: "x", EnvEntries: entries,
	}
	spec.Normalize()
	return spec.Validate()
}

func (i *DeployConfigServiceImpl) assertBlockWritable(ctx context.Context, b *deployconfig.ConfigBlock, operator string) error {
	if b.Visibility == deployconfig.VISIBILITY_PRIVATE {
		return nil
	}
	if b.WriteMode == deployconfig.WRITE_MODE_OPEN || b.WriteMode == "" {
		return nil
	}
	if containsString(b.Maintainers, operator) {
		return nil
	}
	return exception.NewPermissionDeny("仅维护人可修改该公共配置块")
}

func (i *DeployConfigServiceImpl) UpdateConfigBlockMeta(ctx context.Context, in *deployconfig.UpdateConfigBlockMetaRequest) (*deployconfig.ConfigBlock, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	if err := in.Validate(); err != nil {
		return nil, err
	}
	ins, err := i.getBlock(ctx, in.ConfigBlockId, in.Namespace)
	if err != nil {
		return nil, err
	}
	if err := i.assertBlockWritable(ctx, ins, in.UpdateBy); err != nil {
		return nil, err
	}
	if in.DisplayName != "" {
		ins.DisplayName = strings.TrimSpace(in.DisplayName)
	}
	ins.Description = in.Description
	if ins.Visibility == deployconfig.VISIBILITY_PUBLIC {
		if in.ShareScope != "" {
			ins.ShareScope = in.ShareScope
		}
		if in.ServiceIds != nil {
			ins.ServiceIds = in.ServiceIds
		}
		if in.WriteMode != "" {
			ins.WriteMode = in.WriteMode
		}
		if in.Maintainers != nil {
			ins.Maintainers = in.Maintainers
		}
	}
	if ins.Kind == deployconfig.BLOCK_KIND_FILE {
		oldDefaultMount := ins.DefaultMountPath
		if in.DefaultMountPath != nil {
			mp := strings.TrimSpace(*in.DefaultMountPath)
			if mp == "" || !strings.HasPrefix(mp, "/") {
				return nil, exception.NewBadRequest("default_mount_path must be non-empty absolute path")
			}
			ins.DefaultMountPath = mp
		}
		if in.FileMode != nil {
			if err := deployconfig.ValidateFileMode(*in.FileMode); err != nil {
				return nil, err
			}
			ins.FileMode = deployconfig.NormalizeFileMode(*in.FileMode)
		}
		if len(ins.FileEntries) > 0 {
			if in.DefaultMountPath != nil {
				ins.FileEntries[0].MountPath = ins.DefaultMountPath
			}
			if in.FileMode != nil {
				ins.FileEntries[0].FileMode = ins.FileMode
			}
			deployconfig.NormalizeFileBlockFields(&ins.CreateConfigBlockSpec)
		}
		now := time.Now()
		ins.UpdateAt = &now
		ins.UpdateBy = in.UpdateBy
		if err := datasource.DBFromCtx(ctx).Where("id = ?", ins.Id).Save(ins).Error; err != nil {
			return nil, err
		}
		if in.DefaultMountPath != nil {
			if err := i.syncAttachmentMountPathsFromDefault(ctx, ins.Id, ins.Namespace, oldDefaultMount, ins.DefaultMountPath); err != nil {
				return nil, err
			}
		}
		recordBlockEvent(ctx, ins, event.TypeConfigBlockUpdated, "更新配置块元数据", in.UpdateBy)
		return desensitizeBlock(ins), nil
	}
	if in.Status == deployconfig.BLOCK_STATUS_ACTIVE || in.Status == deployconfig.BLOCK_STATUS_DISABLED {
		ins.Status = in.Status
	}
	now := time.Now()
	ins.UpdateAt = &now
	ins.UpdateBy = in.UpdateBy
	if err := datasource.DBFromCtx(ctx).Where("id = ?", ins.Id).Save(ins).Error; err != nil {
		return nil, err
	}
	recordBlockEvent(ctx, ins, event.TypeConfigBlockUpdated, "更新配置块元数据", in.UpdateBy)
	return desensitizeBlock(ins), nil
}

func (i *DeployConfigServiceImpl) QueryConfigBlock(ctx context.Context, in *deployconfig.QueryConfigBlockRequest) (*types.Set[*deployconfig.ConfigBlock], error) {
	if in == nil {
		in = deployconfig.NewQueryConfigBlockRequest()
	}
	if in.PageRequest == nil {
		in.PageRequest = deployconfig.NewQueryConfigBlockRequest().PageRequest
	}
	set := types.New[*deployconfig.ConfigBlock]()
	query := datasource.DBFromCtx(ctx).Model(&deployconfig.ConfigBlock{})
	if ns := strings.TrimSpace(in.Namespace); ns != "" {
		query = query.Where("namespace = ?", ns)
	}
	if env := strings.TrimSpace(in.EnvironmentId); env != "" {
		query = query.Where("environment_id = ?", env)
	}
	if in.Visibility != "" {
		query = query.Where("visibility = ?", in.Visibility)
	}
	if in.Kind != "" {
		query = query.Where("kind = ?", in.Kind)
	}
	if in.Status != "" {
		query = query.Where("status = ?", in.Status)
	}
	if v := strings.TrimSpace(in.OwnerDeployUnitId); v != "" {
		query = query.Where("owner_deploy_unit_id = ?", v)
	}
	if kw := strings.TrimSpace(in.Keywords); kw != "" {
		like := "%" + kw + "%"
		query = query.Where("name LIKE ? OR display_name LIKE ? OR description LIKE ?", like, like, like)
	}
	if svc := strings.TrimSpace(in.ServiceId); svc != "" {
		// JSON contains — best-effort LIKE for MySQL/SQLite compatibility
		query = query.Where("visibility = ? AND (share_scope = ? OR service_ids LIKE ?)",
			deployconfig.VISIBILITY_PUBLIC, deployconfig.SHARE_SCOPE_NAMESPACE, "%"+svc+"%")
	}
	if err := query.Count(&set.Total).Error; err != nil {
		return nil, err
	}
	if err := query.Order("update_at desc, create_at desc").
		Offset(int(in.ComputeOffset())).Limit(int(in.PageSize)).
		Find(&set.Items).Error; err != nil {
		return nil, err
	}
	for idx := range set.Items {
		set.Items[idx] = desensitizeBlock(set.Items[idx])
	}
	return set, nil
}

func (i *DeployConfigServiceImpl) DescribeConfigBlock(ctx context.Context, in *deployconfig.DescribeConfigBlockRequest) (*deployconfig.ConfigBlock, error) {
	if err := in.Validate(); err != nil {
		return nil, err
	}
	ins, err := i.getBlock(ctx, in.ConfigBlockId, in.Namespace)
	if err != nil {
		return nil, err
	}
	return desensitizeBlock(ins), nil
}

func (i *DeployConfigServiceImpl) DisableConfigBlock(ctx context.Context, in *deployconfig.DisableConfigBlockRequest) (*deployconfig.ConfigBlock, error) {
	if err := in.Validate(); err != nil {
		return nil, err
	}
	ins, err := i.getBlock(ctx, in.ConfigBlockId, in.Namespace)
	if err != nil {
		return nil, err
	}
	now := time.Now()
	ins.Status = deployconfig.BLOCK_STATUS_DISABLED
	ins.UpdateAt = &now
	ins.UpdateBy = in.UpdateBy
	if err := datasource.DBFromCtx(ctx).Where("id = ?", ins.Id).Save(ins).Error; err != nil {
		return nil, err
	}
	_ = i.markFollowersDraft(ctx, ins.Id, ins.Namespace)
	recordBlockEvent(ctx, ins, event.TypeConfigBlockUpdated, "停用配置块", in.UpdateBy)
	return desensitizeBlock(ins), nil
}

func (i *DeployConfigServiceImpl) DeleteConfigBlock(ctx context.Context, in *deployconfig.DeleteConfigBlockRequest) (*deployconfig.ConfigBlock, error) {
	if err := in.Validate(); err != nil {
		return nil, err
	}
	ins, err := i.getBlock(ctx, in.ConfigBlockId, in.Namespace)
	if err != nil {
		return nil, err
	}
	var enabledCount int64
	if err := datasource.DBFromCtx(ctx).Model(&deployconfig.ConfigAttachment{}).
		Where("config_block_id = ? AND enabled = ?", ins.Id, true).
		Count(&enabledCount).Error; err != nil {
		return nil, err
	}
	if enabledCount > 0 {
		return nil, exception.NewBadRequest("存在启用中的关联，无法删除配置块")
	}
	if err := datasource.DBFromCtx(ctx).Where("id = ?", ins.Id).Delete(&deployconfig.ConfigBlock{}).Error; err != nil {
		return nil, err
	}
	recordBlockEvent(ctx, ins, event.TypeConfigBlockDeleted, "删除配置块", in.Operator)
	return desensitizeBlock(ins), nil
}

func (i *DeployConfigServiceImpl) QueryAvailableBlocks(ctx context.Context, in *deployconfig.QueryAvailableBlocksRequest) (*types.Set[*deployconfig.ConfigBlock], error) {
	if in == nil {
		in = deployconfig.NewQueryAvailableBlocksRequest()
	}
	if err := in.Validate(); err != nil {
		return nil, err
	}
	unit, err := i.getUnit(ctx, in.DeployUnitId, in.Namespace)
	if err != nil {
		return nil, err
	}
	policy, err := i.resolveEffectivePolicy(ctx, unit.EnvironmentId, unit.Namespace)
	if err != nil {
		return nil, err
	}

	set := types.New[*deployconfig.ConfigBlock]()
	query := datasource.DBFromCtx(ctx).Model(&deployconfig.ConfigBlock{}).
		Where("namespace = ? AND environment_id = ? AND status = ?", unit.Namespace, unit.EnvironmentId, deployconfig.BLOCK_STATUS_ACTIVE)
	if in.Kind != "" {
		query = query.Where("kind = ?", in.Kind)
	}

	// private for this unit OR public visible
	conds := []string{"(visibility = ? AND owner_deploy_unit_id = ?)"}
	args := []any{deployconfig.VISIBILITY_PRIVATE, unit.Id}
	if policy.AllowNamespaceShare {
		conds = append(conds, "(visibility = ? AND share_scope = ?)")
		args = append(args, deployconfig.VISIBILITY_PUBLIC, deployconfig.SHARE_SCOPE_NAMESPACE)
	}
	conds = append(conds, "(visibility = ? AND share_scope = ? AND service_ids LIKE ?)")
	args = append(args, deployconfig.VISIBILITY_PUBLIC, deployconfig.SHARE_SCOPE_SERVICES, "%"+unit.ServiceId+"%")
	query = query.Where(strings.Join(conds, " OR "), args...)

	if err := query.Count(&set.Total).Error; err != nil {
		return nil, err
	}
	if in.PageRequest == nil {
		in.PageRequest = deployconfig.NewQueryAvailableBlocksRequest().PageRequest
	}
	if err := query.Order("name asc").
		Offset(int(in.ComputeOffset())).Limit(int(in.PageSize)).
		Find(&set.Items).Error; err != nil {
		return nil, err
	}
	for idx := range set.Items {
		set.Items[idx] = desensitizeBlock(set.Items[idx])
	}
	return set, nil
}

func (i *DeployConfigServiceImpl) QueryBlockRevisions(ctx context.Context, in *deployconfig.QueryBlockRevisionsRequest) (*types.Set[*deployconfig.ConfigBlockRevision], error) {
	if err := in.Validate(); err != nil {
		return nil, err
	}
	if _, err := i.getBlock(ctx, in.ConfigBlockId, in.Namespace); err != nil {
		return nil, err
	}
	if in.PageRequest == nil {
		in.PageRequest = deployconfig.NewQueryBlockRevisionsRequest().PageRequest
	}
	set := types.New[*deployconfig.ConfigBlockRevision]()
	query := datasource.DBFromCtx(ctx).Model(&deployconfig.ConfigBlockRevision{}).
		Where("config_block_id = ?", in.ConfigBlockId)
	if err := query.Count(&set.Total).Error; err != nil {
		return nil, err
	}
	if err := query.Order("revision desc").
		Offset(int(in.ComputeOffset())).Limit(int(in.PageSize)).
		Find(&set.Items).Error; err != nil {
		return nil, err
	}
	return set, nil
}

func (i *DeployConfigServiceImpl) DescribeBlockRevision(ctx context.Context, in *deployconfig.DescribeBlockRevisionRequest) (*deployconfig.ConfigBlockRevision, error) {
	if err := in.Validate(); err != nil {
		return nil, err
	}
	if _, err := i.getBlock(ctx, in.ConfigBlockId, in.Namespace); err != nil {
		return nil, err
	}
	return i.loadBlockRevision(ctx, in.ConfigBlockId, in.Revision)
}

func (i *DeployConfigServiceImpl) DiffBlockRevisions(ctx context.Context, in *deployconfig.DiffBlockRevisionsRequest) (*deployconfig.BlockRevisionDiff, error) {
	if err := in.Validate(); err != nil {
		return nil, err
	}
	from, err := i.loadBlockRevision(ctx, in.ConfigBlockId, in.From)
	if err != nil {
		return nil, err
	}
	to, err := i.loadBlockRevision(ctx, in.ConfigBlockId, in.To)
	if err != nil {
		return nil, err
	}
	diff := &deployconfig.BlockRevisionDiff{From: in.From, To: in.To}
	fromMap := map[string]deployconfig.EnvEntry{}
	for _, e := range from.EnvEntries {
		fromMap[e.Key] = e
	}
	toMap := map[string]deployconfig.EnvEntry{}
	for _, e := range to.EnvEntries {
		toMap[e.Key] = e
	}
	for k, e := range toMap {
		if old, ok := fromMap[k]; !ok {
			diff.EnvAdded = append(diff.EnvAdded, e)
		} else if old.ValueMode != e.ValueMode || old.Value != e.Value || old.SecretName != e.SecretName || old.Enabled != e.Enabled {
			diff.EnvChanged = append(diff.EnvChanged, deployconfig.EnvEntryDiff{Key: k, From: old, To: e})
		}
	}
	for k, e := range fromMap {
		if _, ok := toMap[k]; !ok {
			diff.EnvRemoved = append(diff.EnvRemoved, e)
		}
	}
	if from.FileFormat != to.FileFormat {
		diff.FileChanged = true
	}
	fileDiff, filesChanged := deployconfig.DiffFileEntrySnapshots(from.BlockContentSnapshot, to.BlockContentSnapshot)
	if filesChanged {
		diff.FileChanged = true
		diff.FilesAdded = fileDiff.Added
		diff.FilesRemoved = fileDiff.Removed
		diff.FilesModified = fileDiff.Modified
	}
	if diff.FileChanged {
		diff.FromFile = from.FileContent
		diff.ToFile = to.FileContent
	}
	return diff, nil
}

func (i *DeployConfigServiceImpl) RollbackConfigBlock(ctx context.Context, in *deployconfig.RollbackConfigBlockRequest) (*deployconfig.ConfigBlock, error) {
	if err := in.Validate(); err != nil {
		return nil, err
	}
	ins, err := i.getBlock(ctx, in.ConfigBlockId, in.Namespace)
	if err != nil {
		return nil, err
	}
	hist, err := i.loadBlockRevision(ctx, ins.Id, in.ToRevision)
	if err != nil {
		return nil, err
	}
	now := time.Now()
	ins.FileFormat = hist.FileFormat
	ins.FileContent = hist.FileContent
	ins.FileEntries = hist.FileEntries
	ins.EnvEntries = hist.EnvEntries
	ins.Revision++
	ins.UpdateAt = &now
	ins.UpdateBy = in.UpdateBy
	summary := in.ChangeSummary
	if summary == "" {
		summary = fmt.Sprintf("rollback from revision %d", in.ToRevision)
	}
	rev := deployconfig.NewConfigBlockRevision(ins.Id, ins.Revision, ins.ContentSnapshot(), summary, in.UpdateBy)
	err = datasource.DBFromCtx(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("id = ?", ins.Id).Save(ins).Error; err != nil {
			return err
		}
		return tx.Create(rev).Error
	})
	if err != nil {
		return nil, err
	}
	_ = i.markFollowersDraft(ctx, ins.Id, ins.Namespace)
	recordBlockEvent(ctx, ins, event.TypeConfigBlockRollback, summary, in.UpdateBy)
	return desensitizeBlock(ins), nil
}

func (i *DeployConfigServiceImpl) DescribeBlockRevisionRefs(ctx context.Context, in *deployconfig.DescribeBlockRevisionRefsRequest) (*deployconfig.BlockRevisionRefs, error) {
	if err := in.Validate(); err != nil {
		return nil, err
	}
	block, err := i.getBlock(ctx, in.ConfigBlockId, in.Namespace)
	if err != nil {
		return nil, err
	}
	out := &deployconfig.BlockRevisionRefs{
		PinnedAttachments: []deployconfig.RevisionRefAttachment{},
		InReleases:        []deployconfig.RevisionRefRelease{},
		LiveOn:            []deployconfig.RevisionRefLive{},
	}

	var atts []*deployconfig.ConfigAttachment
	_ = datasource.DBFromCtx(ctx).
		Where("config_block_id = ? AND enabled = ?", block.Id, true).
		Find(&atts).Error
	for _, a := range atts {
		unit, _ := i.getUnit(ctx, a.DeployUnitId, a.Namespace)
		unitName, envName := "", ""
		if unit != nil {
			if unit.EnvironmentId != block.EnvironmentId {
				continue
			}
			unitName, envName = unit.Name, unit.EnvName
		}
		follow := a.PinRevision == nil
		if a.PinRevision != nil && *a.PinRevision != in.Revision && !follow {
			continue
		}
		if follow {
			// follow latest: referenced if head == rev
			if block.Revision != in.Revision {
				continue
			}
		}
		out.PinnedAttachments = append(out.PinnedAttachments, deployconfig.RevisionRefAttachment{
			UnitId: a.DeployUnitId, UnitName: unitName, EnvName: envName,
			PinRevision: a.PinRevision, FollowLatest: follow,
		})
	}

	var releases []*deployconfig.ConfigRelease
	_ = datasource.DBFromCtx(ctx).Where("namespace = ?", block.Namespace).Find(&releases).Error
	for _, rel := range releases {
		unit, _ := i.getUnit(ctx, rel.DeployUnitId, rel.Namespace)
		if unit == nil || unit.EnvironmentId != block.EnvironmentId {
			continue
		}
		hit := false
		for _, item := range rel.AttachmentsSnapshot {
			if item.BlockId == block.Id && item.BlockRevision == in.Revision {
				hit = true
				break
			}
		}
		if !hit {
			continue
		}
		out.InReleases = append(out.InReleases, deployconfig.RevisionRefRelease{
			UnitId: rel.DeployUnitId, EnvName: unit.EnvName,
			ReleaseNo: rel.ReleaseNo, Source: rel.Source,
			CreateAt: rel.CreateAt.Format(time.RFC3339),
		})
		cfg, _ := i.findDeployConfig(ctx, rel.DeployUnitId, rel.Namespace)
		if cfg != nil && cfg.LiveReleaseNo != nil && *cfg.LiveReleaseNo == rel.ReleaseNo {
			liveAt := ""
			if cfg.LiveAt != nil {
				liveAt = cfg.LiveAt.Format(time.RFC3339)
			}
			out.LiveOn = append(out.LiveOn, deployconfig.RevisionRefLive{
				UnitId: rel.DeployUnitId, EnvName: unit.EnvName,
				LiveReleaseNo: rel.ReleaseNo, LiveAt: liveAt,
				ServiceDeployId: cfg.LiveServiceDeployId,
			})
		}
	}
	out.Summary = deployconfig.RevisionRefSummary{
		AttachmentCount: len(out.PinnedAttachments),
		ReleaseCount:    len(out.InReleases),
		LiveUnitCount:   len(out.LiveOn),
	}
	return out, nil
}
