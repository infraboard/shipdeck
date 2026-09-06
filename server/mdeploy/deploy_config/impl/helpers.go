package impl

import (
	"context"
	"strings"
	"time"

	"github.com/infraboard/shipdeck/server/cmdb/environment"
	"github.com/infraboard/shipdeck/server/flow/event"
	"github.com/infraboard/shipdeck/server/flow/secret"
	deployconfig "github.com/infraboard/shipdeck/server/mdeploy/deploy_config"
	deployunit "github.com/infraboard/shipdeck/server/mdeploy/deploy_unit"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"gorm.io/gorm"
)

func (i *DeployConfigServiceImpl) getUnit(ctx context.Context, id, ns string) (*deployunit.DeployUnit, error) {
	req := deployunit.NewDescribeDeployUnitRequest(id)
	req.Namespace = ns
	return deployunit.GetService().DescribeDeployUnit(ctx, req)
}

func (i *DeployConfigServiceImpl) getBlock(ctx context.Context, id, ns string) (*deployconfig.ConfigBlock, error) {
	ins := &deployconfig.ConfigBlock{}
	q := datasource.DBFromCtx(ctx).Where("id = ?", id)
	if ns = strings.TrimSpace(ns); ns != "" {
		q = q.Where("namespace = ?", ns)
	}
	if err := q.First(ins).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, exception.NewNotFound("config block %s not found", id)
		}
		return nil, err
	}
	return ins, nil
}

func (i *DeployConfigServiceImpl) getAttachment(ctx context.Context, id, ns string) (*deployconfig.ConfigAttachment, error) {
	ins := &deployconfig.ConfigAttachment{}
	q := datasource.DBFromCtx(ctx).Where("id = ?", id)
	if ns = strings.TrimSpace(ns); ns != "" {
		q = q.Where("namespace = ?", ns)
	}
	if err := q.First(ins).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, exception.NewNotFound("config attachment %s not found", id)
		}
		return nil, err
	}
	return ins, nil
}

func (i *DeployConfigServiceImpl) findDeployConfig(ctx context.Context, deployUnitID, ns string) (*deployconfig.DeployConfig, error) {
	ins := &deployconfig.DeployConfig{}
	q := datasource.DBFromCtx(ctx).Where("deploy_unit_id = ?", deployUnitID)
	if ns = strings.TrimSpace(ns); ns != "" {
		q = q.Where("namespace = ?", ns)
	}
	err := q.First(ins).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return ins, nil
}

func (i *DeployConfigServiceImpl) getDeployConfigOrErr(ctx context.Context, deployUnitID, ns string) (*deployconfig.DeployConfig, error) {
	ins, err := i.findDeployConfig(ctx, deployUnitID, ns)
	if err != nil {
		return nil, err
	}
	if ins == nil {
		return nil, exception.NewNotFound("deploy config for unit %s not found", deployUnitID)
	}
	return ins, nil
}

func (i *DeployConfigServiceImpl) ensureDeployConfigInternal(ctx context.Context, unit *deployunit.DeployUnit, createBy string) (*deployconfig.DeployConfig, error) {
	existing, err := i.findDeployConfig(ctx, unit.Id, unit.Namespace)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return existing, nil
	}
	spec := deployconfig.CreateDeployConfigSpec{
		Namespace:    unit.Namespace,
		DeployUnitId: unit.Id,
		CreateBy:     createBy,
	}
	spec.Normalize()
	ins := deployconfig.NewDeployConfig(spec)
	if err := datasource.DBFromCtx(ctx).Create(ins).Error; err != nil {
		return nil, err
	}
	return ins, nil
}

// syncAttachmentMountPathsFromDefault 将仍使用旧默认路径的关联同步到新 default_mount_path。
func (i *DeployConfigServiceImpl) syncAttachmentMountPathsFromDefault(ctx context.Context, blockID, ns, oldDefault, newDefault string) error {
	oldDefault = strings.TrimSpace(oldDefault)
	newDefault = strings.TrimSpace(newDefault)
	if newDefault == "" || oldDefault == newDefault {
		return nil
	}
	var atts []*deployconfig.ConfigAttachment
	q := datasource.DBFromCtx(ctx).Where("config_block_id = ?", blockID)
	if ns = strings.TrimSpace(ns); ns != "" {
		q = q.Where("namespace = ?", ns)
	}
	if err := q.Find(&atts).Error; err != nil {
		return err
	}
	now := time.Now()
	for _, a := range atts {
		if strings.TrimSpace(a.MountPath) != oldDefault {
			continue
		}
		a.MountPath = newDefault
		a.UpdateAt = &now
		if err := datasource.DBFromCtx(ctx).Where("id = ?", a.Id).Save(a).Error; err != nil {
			return err
		}
		_ = i.markUnitDraft(ctx, a.DeployUnitId, a.Namespace)
	}
	return nil
}

func (i *DeployConfigServiceImpl) markUnitDraft(ctx context.Context, deployUnitID, ns string) error {
	cfg, err := i.findDeployConfig(ctx, deployUnitID, ns)
	if err != nil || cfg == nil {
		return err
	}
	now := time.Now()
	cfg.ReleaseStatus = deployconfig.RELEASE_STATUS_DRAFT
	cfg.UpdateAt = &now
	return datasource.DBFromCtx(ctx).Where("id = ?", cfg.Id).Save(cfg).Error
}

func (i *DeployConfigServiceImpl) markFollowersDraft(ctx context.Context, blockID, ns string) error {
	var atts []*deployconfig.ConfigAttachment
	q := datasource.DBFromCtx(ctx).Where("config_block_id = ? AND enabled = ?", blockID, true)
	if ns = strings.TrimSpace(ns); ns != "" {
		q = q.Where("namespace = ?", ns)
	}
	if err := q.Find(&atts).Error; err != nil {
		return err
	}
	for _, a := range atts {
		if a.PinRevision != nil {
			continue // pinned 不受块升版影响
		}
		_ = i.markUnitDraft(ctx, a.DeployUnitId, a.Namespace)
	}
	return nil
}

func (i *DeployConfigServiceImpl) loadBlockRevision(ctx context.Context, blockID string, rev uint64) (*deployconfig.ConfigBlockRevision, error) {
	ins := &deployconfig.ConfigBlockRevision{}
	err := datasource.DBFromCtx(ctx).
		Where("config_block_id = ? AND revision = ?", blockID, rev).
		First(ins).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, exception.NewNotFound("block %s revision %d not found", blockID, rev)
		}
		return nil, err
	}
	return ins, nil
}

func extractSecretNamesFromContent(content string) []string {
	return secret.ExtractSecretNames(content)
}

func collectSecretNamesFromBlock(kind deployconfig.BLOCK_KIND, entries []deployconfig.EnvEntry, fileContent string, fileEntries []deployconfig.FileEntry) []string {
	seen := map[string]struct{}{}
	out := make([]string, 0)
	add := func(n string) {
		n = strings.TrimSpace(n)
		if n == "" {
			return
		}
		if _, ok := seen[n]; ok {
			return
		}
		seen[n] = struct{}{}
		out = append(out, n)
	}
	if kind == deployconfig.BLOCK_KIND_ENV {
		for _, e := range entries {
			if e.ValueMode == deployconfig.VALUE_MODE_SECRET {
				add(e.SecretName)
			}
		}
	}
	if kind == deployconfig.BLOCK_KIND_FILE {
		if len(fileEntries) > 0 {
			for _, e := range fileEntries {
				for _, n := range extractSecretNamesFromContent(e.Content) {
					add(n)
				}
			}
		} else {
			for _, n := range extractSecretNamesFromContent(fileContent) {
				add(n)
			}
		}
	}
	return out
}

func containsString(list []string, v string) bool {
	for _, s := range list {
		if s == v {
			return true
		}
	}
	return false
}

func (i *DeployConfigServiceImpl) resolveEffectivePolicy(ctx context.Context, environmentId, ns string) (*deployconfig.ConfigPolicy, error) {
	env, err := environment.GetService().DescribeEnvironment(ctx, environment.NewDescribeEnvironmentRequest(environmentId))
	if err != nil {
		return nil, exception.NewBadRequest("environment: %s", err)
	}
	candidates := []struct {
		scope deployconfig.POLICY_SCOPE
		ref   string
	}{
		{deployconfig.POLICY_SCOPE_ENVIRONMENT, env.Id},
		{deployconfig.POLICY_SCOPE_ENV_TYPE, string(env.Type)},
	}
	for _, c := range candidates {
		var p deployconfig.ConfigPolicy
		err := datasource.DBFromCtx(ctx).
			Where("enabled = ? AND scope = ? AND scope_ref = ?", true, c.scope, c.ref).
			First(&p).Error
		if err == nil {
			return &p, nil
		}
		if err != gorm.ErrRecordNotFound {
			return nil, err
		}
	}
	return deployconfig.DefaultConfigPolicyFromProduction(env.IsProduction, env.Id), nil
}

func desensitizeBlock(b *deployconfig.ConfigBlock) *deployconfig.ConfigBlock {
	if b == nil {
		return nil
	}
	out := *b
	entries := make([]deployconfig.EnvEntry, len(b.EnvEntries))
	copy(entries, b.EnvEntries)
	for i := range entries {
		if entries[i].ValueMode == deployconfig.VALUE_MODE_SECRET {
			entries[i].Value = ""
		}
	}
	out.EnvEntries = entries
	return &out
}

func recordBlockEvent(ctx context.Context, b *deployconfig.ConfigBlock, typ, msg, operator string) {
	if b == nil {
		return
	}
	event.Record(ctx, event.NewEventSpec().
		SetNamespace(b.Namespace).
		SetType(typ).
		SetResourceKind(event.ResourceKindConfigBlock).
		SetResourceName(b.Name).
		SetMessage(msg).
		SetOperator(operator).
		SetLabel(event.LabelConfigBlockID, b.Id).
		SetLabel(event.LabelEnvironmentID, b.EnvironmentId))
}

func recordAttachmentEvent(ctx context.Context, a *deployconfig.ConfigAttachment, typ, msg, operator string) {
	if a == nil {
		return
	}
	event.Record(ctx, event.NewEventSpec().
		SetNamespace(a.Namespace).
		SetType(typ).
		SetResourceKind(event.ResourceKindDeployUnit).
		SetResourceName(a.DeployUnitId).
		SetMessage(msg).
		SetOperator(operator).
		SetLabel(event.LabelDeployUnitID, a.DeployUnitId).
		SetLabel(event.LabelConfigBlockID, a.ConfigBlockId))
}

func recordReleaseEvent(ctx context.Context, ns, unitID, typ, msg, operator string) {
	event.Record(ctx, event.NewEventSpec().
		SetNamespace(ns).
		SetType(typ).
		SetResourceKind(event.ResourceKindDeployUnit).
		SetResourceName(unitID).
		SetMessage(msg).
		SetOperator(operator).
		SetLabel(event.LabelDeployUnitID, unitID))
}
