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

func (i *DeployConfigServiceImpl) PublishConfig(ctx context.Context, in *deployconfig.PublishConfigRequest) (*deployconfig.ConfigRelease, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	if err := in.Validate(); err != nil {
		return nil, err
	}
	unit, err := i.getUnit(ctx, in.DeployUnitId, in.Namespace)
	if err != nil {
		return nil, err
	}
	cfg, err := i.ensureDeployConfigInternal(ctx, unit, in.UpdateBy)
	if err != nil {
		return nil, err
	}

	// merge validate (resolve secrets)
	eff, err := i.mergeFromLiveAttachments(ctx, unit, true)
	if err != nil {
		return nil, err
	}

	var atts []*deployconfig.ConfigAttachment
	if err := datasource.DBFromCtx(ctx).
		Where("deploy_unit_id = ?", unit.Id).
		Order("sort_order asc, id asc").
		Find(&atts).Error; err != nil {
		return nil, err
	}

	snap := make([]deployconfig.AttachmentSnapshotItem, 0, len(atts))
	now := time.Now()
	err = datasource.DBFromCtx(ctx).Transaction(func(tx *gorm.DB) error {
		for _, a := range atts {
			block, err := i.getBlock(ctx, a.ConfigBlockId, a.Namespace)
			if err != nil {
				return err
			}
			rev := block.Revision
			if a.PinRevision != nil {
				rev = *a.PinRevision
			} else {
				// 固化 pin
				r := rev
				a.PinRevision = &r
				a.UpdateAt = &now
				a.UpdateBy = in.UpdateBy
				if err := tx.Where("id = ?", a.Id).Save(a).Error; err != nil {
					return err
				}
			}
			contentSnap := block.ContentSnapshot()
			if hist, err := i.loadBlockRevision(ctx, block.Id, rev); err == nil && hist != nil {
				contentSnap = hist.BlockContentSnapshot
			}
			fileEntryCount, fileEntryPaths := deployconfig.SnapshotFileEntryMeta(contentSnap)
			snap = append(snap, deployconfig.AttachmentSnapshotItem{
				BlockId: block.Id, BlockRevision: rev, Kind: block.Kind,
				MountPath: a.MountPath, MountMergeMode: a.MountMergeMode, FileMode: block.FileMode,
				FileEntryCount: fileEntryCount, FileEntryPaths: fileEntryPaths,
				SortOrder: a.SortOrder, Enabled: a.Enabled,
				BlockName: block.Name,
			})
		}

		var maxNo uint64
		_ = tx.Model(&deployconfig.ConfigRelease{}).
			Where("deploy_unit_id = ?", unit.Id).
			Select("COALESCE(MAX(release_no), 0)").Scan(&maxNo).Error
		releaseNo := maxNo + 1
		cfg.Revision = releaseNo
		cfg.CurrentReleaseNo = releaseNo
		cfg.ReleaseStatus = deployconfig.RELEASE_STATUS_PUBLISHED
		cfg.LastEffectiveDigest = eff.Digest()
		cfg.UpdateAt = &now
		cfg.UpdateBy = in.UpdateBy

		rel := deployconfig.NewConfigRelease(deployconfig.CreateConfigReleaseSpec{
			Namespace:             unit.Namespace,
			DeployUnitId:          unit.Id,
			ReleaseNo:             releaseNo,
			DeployConfigRevision:  cfg.Revision,
			AttachmentsSnapshot:   snap,
			EffectivePreview:      eff.ToPreview(),
			EffectiveDigest:       eff.Digest(),
			Source:                deployconfig.RELEASE_SOURCE_PUBLISH,
			Remark:                strings.TrimSpace(in.Remark),
			CreateBy:              in.UpdateBy,
		})
		if err := tx.Create(rel).Error; err != nil {
			return err
		}
		if err := tx.Where("id = ?", cfg.Id).Save(cfg).Error; err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	rel, err := i.getReleaseByNo(ctx, unit.Id, unit.Namespace, cfg.CurrentReleaseNo)
	if err != nil {
		return nil, err
	}
	i.applyRolloutStatus(rel, cfg)
	recordReleaseEvent(ctx, unit.Namespace, unit.Id, event.TypeConfigPublished, fmt.Sprintf("发布配置 release #%d", rel.ReleaseNo), in.UpdateBy)
	return rel, nil
}

func (i *DeployConfigServiceImpl) getReleaseByNo(ctx context.Context, unitID, ns string, no uint64) (*deployconfig.ConfigRelease, error) {
	ins := &deployconfig.ConfigRelease{}
	q := datasource.DBFromCtx(ctx).Where("deploy_unit_id = ? AND release_no = ?", unitID, no)
	if ns = strings.TrimSpace(ns); ns != "" {
		q = q.Where("namespace = ?", ns)
	}
	if err := q.First(ins).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, exception.NewNotFound("config release #%d not found", no)
		}
		return nil, err
	}
	return ins, nil
}

func (i *DeployConfigServiceImpl) applyRolloutStatus(rel *deployconfig.ConfigRelease, cfg *deployconfig.DeployConfig) {
	if rel == nil || cfg == nil {
		return
	}
	isCurrent := cfg.CurrentReleaseNo == rel.ReleaseNo
	isLive := cfg.LiveReleaseNo != nil && *cfg.LiveReleaseNo == rel.ReleaseNo
	switch {
	case isLive:
		rel.RolloutStatus = deployconfig.ROLLOUT_LIVE
	case isCurrent && !isLive:
		rel.RolloutStatus = deployconfig.ROLLOUT_CURRENT_NOT_LIVE
		if cfg.LiveReleaseNo == nil {
			rel.RolloutStatus = deployconfig.ROLLOUT_PENDING_DEPLOY
		}
	default:
		rel.RolloutStatus = deployconfig.ROLLOUT_SUPERSEDED
	}
}

func (i *DeployConfigServiceImpl) QueryConfigReleases(ctx context.Context, in *deployconfig.QueryConfigReleasesRequest) (*types.Set[*deployconfig.ConfigRelease], error) {
	if err := in.Validate(); err != nil {
		return nil, err
	}
	if in.PageRequest == nil {
		in.PageRequest = deployconfig.NewQueryConfigReleasesRequest().PageRequest
	}
	cfg, _ := i.findDeployConfig(ctx, in.DeployUnitId, in.Namespace)
	set := types.New[*deployconfig.ConfigRelease]()
	query := datasource.DBFromCtx(ctx).Model(&deployconfig.ConfigRelease{}).
		Where("deploy_unit_id = ?", in.DeployUnitId)
	if ns := strings.TrimSpace(in.Namespace); ns != "" {
		query = query.Where("namespace = ?", ns)
	}
	if err := query.Count(&set.Total).Error; err != nil {
		return nil, err
	}
	if err := query.Order("release_no desc").
		Offset(int(in.ComputeOffset())).Limit(int(in.PageSize)).
		Find(&set.Items).Error; err != nil {
		return nil, err
	}
	for _, item := range set.Items {
		if cfg != nil {
			i.applyRolloutStatus(item, cfg)
		}
	}
	return set, nil
}

func (i *DeployConfigServiceImpl) DescribeConfigRelease(ctx context.Context, in *deployconfig.DescribeConfigReleaseRequest) (*deployconfig.ConfigRelease, error) {
	if err := in.Validate(); err != nil {
		return nil, err
	}
	ins := &deployconfig.ConfigRelease{}
	q := datasource.DBFromCtx(ctx).Model(ins)
	if id := strings.TrimSpace(in.ReleaseId); id != "" {
		q = q.Where("id = ?", id)
	} else {
		q = q.Where("deploy_unit_id = ? AND release_no = ?", in.DeployUnitId, in.ReleaseNo)
	}
	if ns := strings.TrimSpace(in.Namespace); ns != "" {
		q = q.Where("namespace = ?", ns)
	}
	if err := q.First(ins).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, exception.NewNotFound("config release not found")
		}
		return nil, err
	}
	cfg, _ := i.findDeployConfig(ctx, ins.DeployUnitId, ins.Namespace)
	if cfg != nil {
		i.applyRolloutStatus(ins, cfg)
	}
	return ins, nil
}

func (i *DeployConfigServiceImpl) RollbackUnitConfig(ctx context.Context, in *deployconfig.RollbackUnitConfigRequest) (*deployconfig.ConfigRelease, error) {
	if err := in.Validate(); err != nil {
		return nil, err
	}
	unit, err := i.getUnit(ctx, in.DeployUnitId, in.Namespace)
	if err != nil {
		return nil, err
	}
	target, err := i.getReleaseByNo(ctx, unit.Id, unit.Namespace, in.ToReleaseNo)
	if err != nil {
		return nil, err
	}
	cfg, err := i.ensureDeployConfigInternal(ctx, unit, in.UpdateBy)
	if err != nil {
		return nil, err
	}

	// validate snapshot readable + merge
	eff, err := i.mergeFromSnapshot(ctx, unit, target.AttachmentsSnapshot, true)
	if err != nil {
		return nil, err
	}

	now := time.Now()
	err = datasource.DBFromCtx(ctx).Transaction(func(tx *gorm.DB) error {
		// rewrite attachments
		if err := tx.Where("deploy_unit_id = ?", unit.Id).Delete(&deployconfig.ConfigAttachment{}).Error; err != nil {
			return err
		}
		for _, s := range target.AttachmentsSnapshot {
			rev := s.BlockRevision
			att := deployconfig.NewConfigAttachment(deployconfig.CreateConfigAttachmentSpec{
				Namespace: unit.Namespace, DeployUnitId: unit.Id, ConfigBlockId: s.BlockId,
				Enabled: s.Enabled, SortOrder: s.SortOrder, MountPath: s.MountPath,
				MountMergeMode: s.MountMergeMode,
				PinRevision: &rev, CreateBy: in.UpdateBy, UpdateBy: in.UpdateBy,
			})
			if err := tx.Create(att).Error; err != nil {
				return err
			}
		}

		var maxNo uint64
		_ = tx.Model(&deployconfig.ConfigRelease{}).
			Where("deploy_unit_id = ?", unit.Id).
			Select("COALESCE(MAX(release_no), 0)").Scan(&maxNo).Error
		releaseNo := maxNo + 1
		from := in.ToReleaseNo
		rel := deployconfig.NewConfigRelease(deployconfig.CreateConfigReleaseSpec{
			Namespace:             unit.Namespace,
			DeployUnitId:          unit.Id,
			ReleaseNo:             releaseNo,
			DeployConfigRevision:  releaseNo,
			AttachmentsSnapshot:   target.AttachmentsSnapshot,
			EffectivePreview:      eff.ToPreview(),
			EffectiveDigest:       eff.Digest(),
			Source:                deployconfig.RELEASE_SOURCE_ROLLBACK,
			RollbackFromReleaseNo: &from,
			Remark:                strings.TrimSpace(in.Remark),
			CreateBy:              in.UpdateBy,
		})
		if err := tx.Create(rel).Error; err != nil {
			return err
		}
		cfg.Revision = releaseNo
		cfg.CurrentReleaseNo = releaseNo
		cfg.ReleaseStatus = deployconfig.RELEASE_STATUS_PUBLISHED
		cfg.LastEffectiveDigest = eff.Digest()
		cfg.UpdateAt = &now
		cfg.UpdateBy = in.UpdateBy
		return tx.Where("id = ?", cfg.Id).Save(cfg).Error
	})
	if err != nil {
		return nil, err
	}
	rel, err := i.getReleaseByNo(ctx, unit.Id, unit.Namespace, cfg.CurrentReleaseNo)
	if err != nil {
		return nil, err
	}
	i.applyRolloutStatus(rel, cfg)
	recordReleaseEvent(ctx, unit.Namespace, unit.Id, event.TypeConfigRolledBack, fmt.Sprintf("配置回滚到 release #%d", in.ToReleaseNo), in.UpdateBy)
	return rel, nil
}

func (i *DeployConfigServiceImpl) MarkLiveRelease(ctx context.Context, in *deployconfig.MarkLiveReleaseRequest) (*deployconfig.DeployConfig, error) {
	if err := in.Validate(); err != nil {
		return nil, err
	}
	cfg, err := i.findDeployConfig(ctx, in.DeployUnitId, in.Namespace)
	if err != nil {
		return nil, err
	}
	if cfg == nil {
		return nil, exception.NewNotFound("deploy config for unit %s not found", in.DeployUnitId)
	}
	if _, err := i.getReleaseByNo(ctx, in.DeployUnitId, in.Namespace, in.ConfigReleaseNo); err != nil {
		return nil, err
	}
	now := time.Now()
	n := in.ConfigReleaseNo
	cfg.LiveReleaseNo = &n
	cfg.LiveServiceDeployId = strings.TrimSpace(in.ServiceDeployId)
	cfg.LiveAt = &now
	cfg.UpdateAt = &now
	if err := datasource.DBFromCtx(ctx).Where("id = ?", cfg.Id).Save(cfg).Error; err != nil {
		return nil, err
	}
	return cfg, nil
}
