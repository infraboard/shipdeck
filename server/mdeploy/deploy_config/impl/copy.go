package impl

import (
	"context"
	"fmt"
	"strings"

	"github.com/infraboard/shipdeck/server/flow/event"
	"github.com/infraboard/shipdeck/server/flow/secret"
	deployconfig "github.com/infraboard/shipdeck/server/mdeploy/deploy_config"
	deployunit "github.com/infraboard/shipdeck/server/mdeploy/deploy_unit"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"gorm.io/gorm"
)

func (i *DeployConfigServiceImpl) CopyPreview(ctx context.Context, in *deployconfig.CopyPreviewRequest) (*deployconfig.CopyPreviewResult, error) {
	if err := in.Validate(); err != nil {
		return nil, err
	}
	src, dst, err := i.loadCopyUnits(ctx, in.SourceDeployUnitId, in.TargetDeployUnitId, in.Namespace)
	if err != nil {
		return nil, err
	}
	if err := i.assertCopyAllowed(ctx, src, dst); err != nil {
		return nil, err
	}

	atts, err := i.loadCopyAttachments(ctx, src.Id, in.AttachmentIds)
	if err != nil {
		return nil, err
	}

	out := &deployconfig.CopyPreviewResult{
		SourceEnvironmentId: src.EnvironmentId,
		TargetEnvironmentId: dst.EnvironmentId,
		Blocks:              []deployconfig.CopyPreviewBlock{},
		Secrets:             deployconfig.CopySecretPlan{},
		Warnings:            []string{},
	}
	secretNames := map[string]struct{}{}
	for _, a := range atts {
		block, err := i.getBlock(ctx, a.ConfigBlockId, a.Namespace)
		if err != nil {
			return nil, err
		}
		names := collectSecretNamesFromBlock(block.Kind, block.EnvEntries, block.FileContent, block.FileEntries)
		for _, n := range names {
			secretNames[n] = struct{}{}
		}
		contentSnap := block.ContentSnapshot()
		fileEntryCount, fileEntryPaths := deployconfig.SnapshotFileEntryMeta(contentSnap)
		out.Blocks = append(out.Blocks, deployconfig.CopyPreviewBlock{
			SourceBlockId: block.Id, SourceBlockName: block.Name,
			Kind: block.Kind, Visibility: block.Visibility,
			MountPath: a.MountPath, FileEntryCount: fileEntryCount, FileEntryPaths: fileEntryPaths,
			SortOrder: a.SortOrder, SecretNames: names,
		})
	}
	plan, warns, err := i.planSecrets(ctx, dst.Namespace, secretNames)
	if err != nil {
		return nil, err
	}
	out.Secrets = plan
	out.Warnings = warns
	return out, nil
}

func (i *DeployConfigServiceImpl) CopyApply(ctx context.Context, in *deployconfig.CopyApplyRequest) (*deployconfig.CopyApplyResult, error) {
	if err := in.Validate(); err != nil {
		return nil, err
	}
	src, dst, err := i.loadCopyUnits(ctx, in.SourceDeployUnitId, in.TargetDeployUnitId, in.Namespace)
	if err != nil {
		return nil, err
	}
	if err := i.assertCopyAllowed(ctx, src, dst); err != nil {
		return nil, err
	}
	ensurePending := true
	if in.EnsurePendingSecrets != nil {
		ensurePending = *in.EnsurePendingSecrets
	}
	targetVis := deployconfig.VISIBILITY_PRIVATE
	if in.TargetVisibility == deployconfig.VISIBILITY_PUBLIC {
		targetVis = deployconfig.VISIBILITY_PUBLIC
	}

	atts, err := i.loadCopyAttachments(ctx, src.Id, in.AttachmentIds)
	if err != nil {
		return nil, err
	}

	secretNames := map[string]struct{}{}
	type pair struct {
		att   *deployconfig.ConfigAttachment
		block *deployconfig.ConfigBlock
	}
	pairs := make([]pair, 0, len(atts))
	for _, a := range atts {
		block, err := i.getBlock(ctx, a.ConfigBlockId, a.Namespace)
		if err != nil {
			return nil, err
		}
		for _, n := range collectSecretNamesFromBlock(block.Kind, block.EnvEntries, block.FileContent, block.FileEntries) {
			secretNames[n] = struct{}{}
		}
		pairs = append(pairs, pair{att: a, block: block})
	}

	plan, _, err := i.planSecrets(ctx, dst.Namespace, secretNames)
	if err != nil {
		return nil, err
	}
	if ensurePending {
		for _, name := range plan.WillCreatePending {
			if err := i.createPendingSecret(ctx, dst.Namespace, name, in.CreateBy); err != nil {
				return nil, err
			}
		}
	}

	result := &deployconfig.CopyApplyResult{
		CreatedBlocks:          []*deployconfig.ConfigBlock{},
		CreatedAttachments:     []*deployconfig.ConfigAttachment{},
		PendingSecrets:         append(append([]string{}, plan.PendingExisting...), plan.WillCreatePending...),
		ReusedActiveSecrets:    plan.ReusedActive,
		BlockedInactiveSecrets: plan.BlockedInactive,
	}

	for _, p := range pairs {
		newBlock, err := i.copyBlockToEnv(ctx, p.block, dst, targetVis, in.CreateBy)
		if err != nil {
			return nil, err
		}
		result.CreatedBlocks = append(result.CreatedBlocks, desensitizeBlock(newBlock))

		attReq := &deployconfig.CreateAttachmentRequest{
			CreateConfigAttachmentSpec: deployconfig.CreateConfigAttachmentSpec{
				Namespace: dst.Namespace, DeployUnitId: dst.Id, ConfigBlockId: newBlock.Id,
				Enabled: true, SortOrder: p.att.SortOrder, MountPath: p.att.MountPath,
				MountMergeMode: p.att.MountMergeMode,
				CreateBy:       in.CreateBy,
			},
		}
		att, err := i.CreateAttachment(ctx, attReq)
		if err != nil {
			return nil, err
		}
		result.CreatedAttachments = append(result.CreatedAttachments, att)
	}

	event.Record(ctx, event.NewEventSpec().
		SetNamespace(dst.Namespace).
		SetType(event.TypeConfigCopied).
		SetResourceKind(event.ResourceKindDeployUnit).
		SetResourceName(dst.Name).
		SetMessage(fmt.Sprintf("从单元 %s 复制配置", src.Name)).
		SetOperator(in.CreateBy).
		SetLabel(event.LabelDeployUnitID, dst.Id).
		SetLabel(event.LabelEnvironmentID, dst.EnvironmentId))

	return result, nil
}

func (i *DeployConfigServiceImpl) loadCopyUnits(ctx context.Context, srcID, dstID, ns string) (*deployunit.DeployUnit, *deployunit.DeployUnit, error) {
	src, err := i.getUnit(ctx, srcID, ns)
	if err != nil {
		return nil, nil, err
	}
	dst, err := i.getUnit(ctx, dstID, ns)
	if err != nil {
		return nil, nil, err
	}
	if src.EnvironmentId == dst.EnvironmentId {
		return nil, nil, exception.NewBadRequest("跨环境复制要求源/目标环境不同")
	}
	return src, dst, nil
}

func (i *DeployConfigServiceImpl) assertCopyAllowed(ctx context.Context, src, dst *deployunit.DeployUnit) error {
	srcPolicy, err := i.resolveEffectivePolicy(ctx, src.EnvironmentId, src.Namespace)
	if err != nil {
		return err
	}
	if !srcPolicy.AllowCrossEnvCopyOut {
		return exception.NewBadRequest("源环境不允许作为跨环境复制来源")
	}
	dstPolicy, err := i.resolveEffectivePolicy(ctx, dst.EnvironmentId, dst.Namespace)
	if err != nil {
		return err
	}
	if !dstPolicy.AllowCrossEnvCopyIn {
		return exception.NewBadRequest("目标环境不允许跨环境复制进入")
	}
	return nil
}

func (i *DeployConfigServiceImpl) loadCopyAttachments(ctx context.Context, unitID string, ids []string) ([]*deployconfig.ConfigAttachment, error) {
	var atts []*deployconfig.ConfigAttachment
	q := datasource.DBFromCtx(ctx).Where("deploy_unit_id = ? AND enabled = ?", unitID, true)
	if len(ids) > 0 {
		q = q.Where("id IN ?", ids)
	}
	if err := q.Order("sort_order asc").Find(&atts).Error; err != nil {
		return nil, err
	}
	return atts, nil
}

func (i *DeployConfigServiceImpl) planSecrets(ctx context.Context, ns string, names map[string]struct{}) (deployconfig.CopySecretPlan, []string, error) {
	plan := deployconfig.CopySecretPlan{}
	warns := []string{}
	for name := range names {
		sec, err := i.findSecretByName(ctx, ns, name)
		if err != nil {
			return plan, nil, err
		}
		if sec == nil {
			plan.WillCreatePending = append(plan.WillCreatePending, name)
			continue
		}
		switch sec.SecretStatus.Status {
		case secret.STATUS_ACTIVE:
			plan.ReusedActive = append(plan.ReusedActive, name)
			warns = append(warns, fmt.Sprintf("Secret %s 已在目标空间存在且启用，将共享同一密钥", name))
		case secret.STATUS_PENDING:
			plan.PendingExisting = append(plan.PendingExisting, name)
		case secret.STATUS_INACTIVE:
			plan.BlockedInactive = append(plan.BlockedInactive, name)
			warns = append(warns, fmt.Sprintf("Secret %s 已停用，请启用或改名后再部署", name))
		default:
			plan.WillCreatePending = append(plan.WillCreatePending, name)
		}
	}
	return plan, warns, nil
}

func (i *DeployConfigServiceImpl) findSecretByName(ctx context.Context, ns, name string) (*secret.Secret, error) {
	ins := &secret.Secret{}
	err := datasource.DBFromCtx(ctx).
		Where("namespace = ? AND secret_name = ?", ns, name).
		First(ins).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return ins, nil
}

func (i *DeployConfigServiceImpl) createPendingSecret(ctx context.Context, ns, name, createBy string) error {
	spec := secret.NewCreateSecretSpec()
	spec.Namespace = ns
	spec.SecretName = name
	spec.CreateBy = createBy
	spec.SecretDesc = "pending placeholder from config copy"
	spec.Status = secret.STATUS_PENDING
	spec.SecretValue = ""
	spec.Domain = secret.DOMAIN_OPS
	_, err := secret.GetService().CreateSecret(ctx, spec)
	if err != nil {
		if strings.Contains(err.Error(), "already exists") {
			return nil
		}
		return err
	}
	return nil
}

func (i *DeployConfigServiceImpl) copyBlockToEnv(ctx context.Context, src *deployconfig.ConfigBlock, dst *deployunit.DeployUnit, vis deployconfig.VISIBILITY, createBy string) (*deployconfig.ConfigBlock, error) {
	entries := make([]deployconfig.EnvEntry, len(src.EnvEntries))
	copy(entries, src.EnvEntries)
	for idx := range entries {
		entries[idx].Normalize()
		if entries[idx].ValueMode == deployconfig.VALUE_MODE_SECRET {
			entries[idx].Value = ""
		}
	}
	name := src.Name
	if vis == deployconfig.VISIBILITY_PRIVATE {
		name = deployconfig.AutoPrivateBlockName(dst.Name, string(src.Kind))
	} else {
		name = fmt.Sprintf("%s-copy-%s", src.Name, dst.EnvName)
		if len(name) > 120 {
			name = name[:120]
		}
	}
	defaultMount := strings.TrimSpace(src.DefaultMountPath)
	if src.Kind == deployconfig.BLOCK_KIND_FILE && defaultMount == "" {
		defaultMount = fmt.Sprintf("/etc/app/%s", name)
	}
	fileMode := src.FileMode
	if src.Kind == deployconfig.BLOCK_KIND_FILE && strings.TrimSpace(fileMode) == "" {
		fileMode = "0644"
	}
	req := &deployconfig.CreateConfigBlockRequest{
		CreateConfigBlockSpec: deployconfig.CreateConfigBlockSpec{
			Namespace: dst.Namespace, EnvironmentId: dst.EnvironmentId,
			Name: name, DisplayName: src.DisplayName, Description: src.Description,
			Kind: src.Kind, Visibility: vis,
			FileFormat: src.FileFormat, FileContent: src.FileContent,
			FileEntries:      append([]deployconfig.FileEntry(nil), src.FileEntries...),
			DefaultMountPath: defaultMount, FileMode: fileMode,
			EnvEntries:        entries,
			CopiedFromBlockId: src.Id, CreateBy: createBy,
		},
	}
	if vis == deployconfig.VISIBILITY_PRIVATE {
		req.OwnerDeployUnitId = dst.Id
	} else {
		policy, err := i.resolveEffectivePolicy(ctx, dst.EnvironmentId, dst.Namespace)
		if err != nil {
			return nil, err
		}
		req.WriteMode = policy.PublicWriteModeDefault
		if policy.RequireServiceScopeOnCreate {
			req.ShareScope = deployconfig.SHARE_SCOPE_SERVICES
			req.ServiceIds = []string{dst.ServiceId}
		} else {
			req.ShareScope = deployconfig.SHARE_SCOPE_NAMESPACE
		}
	}
	return i.CreateConfigBlock(ctx, req)
}
