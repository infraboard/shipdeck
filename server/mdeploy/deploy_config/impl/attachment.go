package impl

import (
	"context"
	"strings"
	"time"

	"github.com/infraboard/shipdeck/server/flow/event"
	deployconfig "github.com/infraboard/shipdeck/server/mdeploy/deploy_config"
	deployunit "github.com/infraboard/shipdeck/server/mdeploy/deploy_unit"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"github.com/infraboard/mcube/v2/types"
)

func (i *DeployConfigServiceImpl) CreateAttachment(ctx context.Context, in *deployconfig.CreateAttachmentRequest) (*deployconfig.ConfigAttachment, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	in.Normalize()
	if err := in.Validate(); err != nil {
		return nil, err
	}
	unit, err := i.getUnit(ctx, in.DeployUnitId, in.Namespace)
	if err != nil {
		return nil, err
	}
	if in.Namespace == "" {
		in.Namespace = unit.Namespace
	}
	block, err := i.getBlock(ctx, in.ConfigBlockId, in.Namespace)
	if err != nil {
		return nil, err
	}
	if block.Status != deployconfig.BLOCK_STATUS_ACTIVE {
		return nil, exception.NewBadRequest("配置块未启用")
	}
	if block.EnvironmentId != unit.EnvironmentId {
		return nil, exception.NewBadRequest("禁止跨环境挂载配置块")
	}
	if err := i.assertAttachVisible(ctx, unit, block); err != nil {
		return nil, err
	}
	if block.Kind == deployconfig.BLOCK_KIND_FILE {
		snap := block.ContentSnapshot()
		if snap.IsMultiFileBlock() {
			if strings.TrimSpace(in.MountPath) == "" {
				in.MountPath = block.DefaultMountPath
			}
		} else {
			if strings.TrimSpace(in.MountPath) == "" {
				if mp := strings.TrimSpace(block.DefaultMountPath); mp != "" {
					in.MountPath = mp
				}
			}
			if strings.TrimSpace(in.MountPath) == "" {
				return nil, exception.NewBadRequest("file 块必须填写 mount_path")
			}
			if !strings.HasPrefix(in.MountPath, "/") {
				return nil, exception.NewBadRequest("mount_path 须为绝对路径")
			}
		}
	} else if in.MountPath != "" {
		return nil, exception.NewBadRequest("env 块禁止填写 mount_path")
	}

	db := datasource.DBFromCtx(ctx)
	var count int64
	if err := db.Model(&deployconfig.ConfigAttachment{}).
		Where("deploy_unit_id = ? AND config_block_id = ?", in.DeployUnitId, in.ConfigBlockId).
		Count(&count).Error; err != nil {
		return nil, err
	}
	if count > 0 {
		return nil, exception.NewConflict("该配置块已关联到此部署单元")
	}
	if block.Kind == deployconfig.BLOCK_KIND_FILE {
		snap := block.ContentSnapshot()
		pathsToCheck := []string{in.MountPath}
		if snap.IsMultiFileBlock() {
			pathsToCheck = make([]string, 0, len(snap.FileEntries))
			for _, e := range snap.FileEntries {
				pathsToCheck = append(pathsToCheck, e.MountPath)
			}
		}
		for _, checkPath := range pathsToCheck {
			checkPath = strings.TrimSpace(checkPath)
			if checkPath == "" {
				continue
			}
			var pathCount int64
			if err := db.Model(&deployconfig.ConfigAttachment{}).
				Where("deploy_unit_id = ? AND enabled = ? AND mount_path = ?", in.DeployUnitId, true, checkPath).
				Count(&pathCount).Error; err != nil {
				return nil, err
			}
			if pathCount > 0 {
				mode := deployconfig.NormalizeMountMergeMode(in.MountMergeMode)
				if mode == "" {
					mode = deployconfig.DefaultMountMergeMode(block.FileFormat)
					in.MountMergeMode = mode
				}
				if mode == deployconfig.MOUNT_MERGE_MODE_MERGE && !deployconfig.IsMergeableFileFormat(block.FileFormat) {
					return nil, exception.NewBadRequest(
						"挂载路径 %s 已被占用：格式 %s 不支持合并，请设置 mount_merge_mode=overwrite 并确认将覆盖已有内容",
						checkPath, block.FileFormat,
					)
				}
			} else if !snap.IsMultiFileBlock() {
				in.MountMergeMode = ""
			}
		}
		if snap.IsMultiFileBlock() {
			in.MountMergeMode = ""
		}
	}

	ins := deployconfig.NewConfigAttachment(in.CreateConfigAttachmentSpec)
	if err := db.Create(ins).Error; err != nil {
		return nil, err
	}
	if _, err := i.ensureDeployConfigInternal(ctx, unit, in.CreateBy); err != nil {
		i.log.Warn().Msgf("ensure deploy config: %s", err)
	}
	_ = i.markUnitDraft(ctx, unit.Id, unit.Namespace)
	recordAttachmentEvent(ctx, ins, event.TypeConfigAttached, "关联配置块", in.CreateBy)
	return ins, nil
}

func (i *DeployConfigServiceImpl) assertAttachVisible(ctx context.Context, unit *deployunit.DeployUnit, block *deployconfig.ConfigBlock) error {
	if block.Visibility == deployconfig.VISIBILITY_PRIVATE {
		if block.OwnerDeployUnitId != unit.Id {
			return exception.NewBadRequest("私有配置块仅归属单元可挂载")
		}
		return nil
	}
	policy, err := i.resolveEffectivePolicy(ctx, unit.EnvironmentId, unit.Namespace)
	if err != nil {
		return err
	}
	switch block.ShareScope {
	case deployconfig.SHARE_SCOPE_NAMESPACE:
		if !policy.AllowNamespaceShare {
			return exception.NewBadRequest("本环境不允许挂载 namespace 级公共配置块")
		}
		return nil
	case deployconfig.SHARE_SCOPE_SERVICES:
		if !containsString(block.ServiceIds, unit.ServiceId) {
			return exception.NewBadRequest("当前服务不在配置块共享服务列表中")
		}
		return nil
	default:
		return exception.NewBadRequest("无效的 share_scope")
	}
}

func (i *DeployConfigServiceImpl) UpdateAttachment(ctx context.Context, in *deployconfig.UpdateAttachmentRequest) (*deployconfig.ConfigAttachment, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	if err := in.Validate(); err != nil {
		return nil, err
	}
	ins, err := i.getAttachment(ctx, in.AttachmentId, in.Namespace)
	if err != nil {
		return nil, err
	}
	block, err := i.getBlock(ctx, ins.ConfigBlockId, ins.Namespace)
	if err != nil {
		return nil, err
	}
	if in.Enabled != nil {
		ins.Enabled = *in.Enabled
	}
	if in.SortOrder != nil {
		ins.SortOrder = *in.SortOrder
	}
	if in.MountPath != nil {
		if block.Kind != deployconfig.BLOCK_KIND_FILE {
			return nil, exception.NewBadRequest("env 块禁止填写 mount_path")
		}
		mp := strings.TrimSpace(*in.MountPath)
		if mp == "" || !strings.HasPrefix(mp, "/") {
			return nil, exception.NewBadRequest("mount_path 须为绝对路径")
		}
		ins.MountPath = mp
	}
	if in.MountMergeMode != nil {
		mode := deployconfig.NormalizeMountMergeMode(*in.MountMergeMode)
		if mode == deployconfig.MOUNT_MERGE_MODE_MERGE && block.Kind == deployconfig.BLOCK_KIND_FILE &&
			!deployconfig.IsMergeableFileFormat(block.FileFormat) {
			return nil, exception.NewBadRequest("格式 %s 不支持合并，请使用 overwrite", block.FileFormat)
		}
		ins.MountMergeMode = mode
	}
	if in.ClearPin {
		ins.PinRevision = nil
	} else if in.PinRevision != nil {
		if _, err := i.loadBlockRevision(ctx, block.Id, *in.PinRevision); err != nil {
			return nil, err
		}
		ins.PinRevision = in.PinRevision
	}
	if in.Remark != nil {
		ins.Remark = strings.TrimSpace(*in.Remark)
	}
	now := time.Now()
	ins.UpdateAt = &now
	ins.UpdateBy = in.UpdateBy
	if err := datasource.DBFromCtx(ctx).Where("id = ?", ins.Id).Save(ins).Error; err != nil {
		return nil, err
	}
	_ = i.markUnitDraft(ctx, ins.DeployUnitId, ins.Namespace)
	recordAttachmentEvent(ctx, ins, event.TypeConfigAttachmentUpdated, "更新配置关联", in.UpdateBy)
	return ins, nil
}

func (i *DeployConfigServiceImpl) DeleteAttachment(ctx context.Context, in *deployconfig.DeleteAttachmentRequest) (*deployconfig.ConfigAttachment, error) {
	if err := in.Validate(); err != nil {
		return nil, err
	}
	ins, err := i.getAttachment(ctx, in.AttachmentId, in.Namespace)
	if err != nil {
		return nil, err
	}
	if err := datasource.DBFromCtx(ctx).Where("id = ?", ins.Id).Delete(&deployconfig.ConfigAttachment{}).Error; err != nil {
		return nil, err
	}
	_ = i.markUnitDraft(ctx, ins.DeployUnitId, ins.Namespace)
	recordAttachmentEvent(ctx, ins, event.TypeConfigDetached, "解除配置关联", in.Operator)
	return ins, nil
}

func (i *DeployConfigServiceImpl) QueryAttachments(ctx context.Context, in *deployconfig.QueryAttachmentsRequest) (*types.Set[*deployconfig.ConfigAttachment], error) {
	if in == nil {
		in = deployconfig.NewQueryAttachmentsRequest()
	}
	if in.PageRequest == nil {
		in.PageRequest = deployconfig.NewQueryAttachmentsRequest().PageRequest
	}
	set := types.New[*deployconfig.ConfigAttachment]()
	query := datasource.DBFromCtx(ctx).Model(&deployconfig.ConfigAttachment{})
	if ns := strings.TrimSpace(in.Namespace); ns != "" {
		query = query.Where("namespace = ?", ns)
	}
	if v := strings.TrimSpace(in.DeployUnitId); v != "" {
		query = query.Where("deploy_unit_id = ?", v)
	}
	if v := strings.TrimSpace(in.ConfigBlockId); v != "" {
		query = query.Where("config_block_id = ?", v)
	}
	if in.Enabled != nil {
		query = query.Where("enabled = ?", *in.Enabled)
	}
	if err := query.Count(&set.Total).Error; err != nil {
		return nil, err
	}
	if err := query.Order("sort_order asc, create_at asc").
		Offset(int(in.ComputeOffset())).Limit(int(in.PageSize)).
		Find(&set.Items).Error; err != nil {
		return nil, err
	}
	return set, nil
}
