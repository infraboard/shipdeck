package impl

import (
	"context"
	"sort"
	"strings"

	"github.com/infraboard/shipdeck/server/flow/secret"
	deployconfig "github.com/infraboard/shipdeck/server/mdeploy/deploy_config"
	deployunit "github.com/infraboard/shipdeck/server/mdeploy/deploy_unit"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
)

func (i *DeployConfigServiceImpl) EnsureDeployConfig(ctx context.Context, in *deployconfig.EnsureDeployConfigRequest) (*deployconfig.DeployConfig, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	if err := in.Validate(); err != nil {
		return nil, err
	}
	return i.ensureDeployConfigInternalByID(ctx, in.DeployUnitId, in.Namespace, in.CreateBy)
}

func (i *DeployConfigServiceImpl) DescribeByDeployUnit(ctx context.Context, in *deployconfig.DescribeByDeployUnitRequest) (*deployconfig.DeployConfig, error) {
	if err := in.Validate(); err != nil {
		return nil, err
	}
	ins, err := i.findDeployConfig(ctx, in.DeployUnitId, in.Namespace)
	if err != nil {
		return nil, err
	}
	if ins == nil {
		return nil, nil
	}
	return ins, nil
}

func (i *DeployConfigServiceImpl) PreviewEffectiveConfig(ctx context.Context, in *deployconfig.PreviewEffectiveConfigRequest) (*deployconfig.EffectiveConfig, error) {
	if err := in.Validate(); err != nil {
		return nil, err
	}
	unit, err := i.getUnit(ctx, in.DeployUnitId, in.Namespace)
	if err != nil {
		return nil, err
	}

	if in.ReleaseNo != nil && *in.ReleaseNo > 0 {
		rel, err := i.getReleaseByNo(ctx, unit.Id, unit.Namespace, *in.ReleaseNo)
		if err != nil {
			return nil, err
		}
		eff, err := i.mergeFromSnapshot(ctx, unit, rel.AttachmentsSnapshot, !in.MaskSecret)
		if err != nil {
			return nil, err
		}
		if in.MaskSecret {
			return deployconfig.MaskEffectiveConfig(eff), nil
		}
		return eff, nil
	}

	eff, err := i.mergeFromLiveAttachments(ctx, unit, !in.MaskSecret)
	if err != nil {
		return nil, err
	}
	if in.MaskSecret {
		return deployconfig.MaskEffectiveConfig(eff), nil
	}
	return eff, nil
}

// ResolveEffectiveConfig 部署时取用：解析密文占位符后给出明文配置，供渲染挂载。
// 与 PreviewEffectiveConfig 的区别是永远不脱敏 —— 页面预览要脱敏，下发要真值。
func (i *DeployConfigServiceImpl) ResolveEffectiveConfig(ctx context.Context, in *deployconfig.ResolveEffectiveConfigRequest) (*deployconfig.EffectiveConfig, error) {
	if in == nil || strings.TrimSpace(in.DeployUnitId) == "" {
		return nil, exception.NewBadRequest("deploy_unit_id is required")
	}
	unit, err := i.getUnit(ctx, in.DeployUnitId, in.Namespace)
	if err != nil {
		return nil, err
	}
	return i.mergeFromLiveAttachments(ctx, unit, true)
}

type mergeWorkItem struct {
	blockID        string
	blockName      string
	kind           deployconfig.BLOCK_KIND
	mountPath      string
	mountMergeMode deployconfig.MOUNT_MERGE_MODE
	fileMode       string
	secret         bool
	content        deployconfig.BlockContentSnapshot
}

type pathFileAcc struct {
	blob      *deployconfig.FileBlob
	blockName string
	blockID   string
	format    deployconfig.FILE_FORMAT
}

func (i *DeployConfigServiceImpl) mergeFromLiveAttachments(ctx context.Context, unit *deployunit.DeployUnit, resolveSecrets bool) (*deployconfig.EffectiveConfig, error) {
	var atts []*deployconfig.ConfigAttachment
	if err := datasource.DBFromCtx(ctx).
		Where("deploy_unit_id = ? AND enabled = ?", unit.Id, true).
		Order("sort_order asc, id asc").
		Find(&atts).Error; err != nil {
		return nil, err
	}
	if len(atts) == 0 {
		return deployconfig.EmptyEffectiveConfig(), nil
	}

	items := make([]mergeWorkItem, 0, len(atts))
	for _, a := range atts {
		block, err := i.getBlock(ctx, a.ConfigBlockId, a.Namespace)
		if err != nil {
			return nil, err
		}
		if block.Status == deployconfig.BLOCK_STATUS_DISABLED {
			continue
		}
		rev := block.Revision
		if a.PinRevision != nil {
			rev = *a.PinRevision
		}
		var content deployconfig.BlockContentSnapshot
		if rev == block.Revision {
			content = block.ContentSnapshot()
		} else {
			hist, err := i.loadBlockRevision(ctx, block.Id, rev)
			if err != nil {
				return nil, err
			}
			content = hist.BlockContentSnapshot
		}
		items = append(items, mergeWorkItem{
			blockID: block.Id, blockName: block.Name, kind: block.Kind,
			mountPath: a.MountPath, mountMergeMode: a.MountMergeMode, fileMode: block.FileMode, content: content,
		})
	}
	return i.mergeWorkItems(ctx, unit, items, resolveSecrets)
}

func (i *DeployConfigServiceImpl) mergeFromSnapshot(ctx context.Context, unit *deployunit.DeployUnit, snap []deployconfig.AttachmentSnapshotItem, resolveSecrets bool) (*deployconfig.EffectiveConfig, error) {
	sorted := append([]deployconfig.AttachmentSnapshotItem(nil), snap...)
	sort.Slice(sorted, func(a, b int) bool {
		if sorted[a].SortOrder != sorted[b].SortOrder {
			return sorted[a].SortOrder < sorted[b].SortOrder
		}
		if sorted[a].BlockId != sorted[b].BlockId {
			return sorted[a].BlockId < sorted[b].BlockId
		}
		return sorted[a].BlockName < sorted[b].BlockName
	})
	items := make([]mergeWorkItem, 0, len(sorted))
	for _, s := range sorted {
		if !s.Enabled {
			continue
		}
		hist, err := i.loadBlockRevision(ctx, s.BlockId, s.BlockRevision)
		if err != nil {
			return nil, err
		}
		items = append(items, mergeWorkItem{
			blockID: s.BlockId, blockName: s.BlockName, kind: s.Kind,
			mountPath: s.MountPath, mountMergeMode: s.MountMergeMode, fileMode: s.FileMode, content: hist.BlockContentSnapshot,
		})
	}
	return i.mergeWorkItems(ctx, unit, items, resolveSecrets)
}

func (i *DeployConfigServiceImpl) mergeWorkItems(ctx context.Context, unit *deployunit.DeployUnit, items []mergeWorkItem, resolveSecrets bool) (*deployconfig.EffectiveConfig, error) {
	out := deployconfig.EmptyEffectiveConfig()
	envOwner := map[string]string{}
	pathAcc := map[string]*pathFileAcc{}
	secretEnvSet := map[string]struct{}{}
	secretRefSet := map[string]struct{}{}

	for _, it := range items {
		switch it.kind {
		case deployconfig.BLOCK_KIND_ENV:
			for _, e := range it.content.EnvEntries {
				if !e.Enabled {
					continue
				}
				if prev, ok := envOwner[e.Key]; ok {
					return nil, exception.NewBadRequest("环境变量 key 冲突: %s（块 %s 与 %s）", e.Key, prev, it.blockName)
				}
				val := e.Value
				if e.ValueMode == deployconfig.VALUE_MODE_SECRET {
					secretEnvSet[e.Key] = struct{}{}
					secretRefSet[e.SecretName] = struct{}{}
					if resolveSecrets {
						plain, err := i.resolveSecretValue(ctx, unit.Namespace, e.SecretName, unit)
						if err != nil {
							return nil, err
						}
						val = plain
					} else {
						val = "***"
					}
				}
				out.Env[e.Key] = val
				envOwner[e.Key] = it.blockName
				out.SourceTrace = append(out.SourceTrace, deployconfig.MergeTrace{
					KeyOrPath: e.Key, BlockId: it.blockID, BlockName: it.blockName, Kind: "env",
				})
			}
		case deployconfig.BLOCK_KIND_FILE:
			fileItems := expandFileMergeItems(it)
			for _, fi := range fileItems {
				if err := i.mergeOneFileItem(ctx, unit, out, pathAcc, secretRefSet, fi, resolveSecrets); err != nil {
					return nil, err
				}
			}
		}
	}

	for k := range secretEnvSet {
		out.SecretEnvKeys = append(out.SecretEnvKeys, k)
	}
	sort.Strings(out.SecretEnvKeys)
	for n := range secretRefSet {
		out.SecretRefs = append(out.SecretRefs, n)
	}
	sort.Strings(out.SecretRefs)
	return out, nil
}

func (i *DeployConfigServiceImpl) resolveSecretValue(ctx context.Context, ns, secretName string, unit *deployunit.DeployUnit) (string, error) {
	req := &secret.GetSecretForResourceByNameRequest{
		Namespace:      ns,
		SecretName:     secretName,
		ResourceKind:   secret.RESOURCE_APPLICATION,
		ResourceId:     unit.AppId,
		ResourceName:   unit.Name,
		WithValue:      true,
		ExpectedDomain: secret.DOMAIN_OPS,
	}
	sec, err := secret.GetService().GetSecretForResourceByName(ctx, req)
	if err != nil {
		return "", exception.NewBadRequest("解析 Secret %s 失败: %s（请确认已补值并启用）", secretName, err)
	}
	return sec.SecretValue, nil
}

func (i *DeployConfigServiceImpl) resolveFileSecrets(ctx context.Context, ns, content string, unit *deployunit.DeployUnit) (string, error) {
	out, err := secret.ExpandSecretRefsInString(content, func(ref *secret.SecretRef) (string, error) {
		return i.resolveSecretPlaceholder(ctx, ns, ref.Name, ref.FieldPath(), unit)
	})
	if err != nil {
		return "", err
	}
	return out, nil
}

func (i *DeployConfigServiceImpl) resolveSecretPlaceholder(ctx context.Context, ns, secretName, field string, unit *deployunit.DeployUnit) (string, error) {
	req := &secret.GetSecretForResourceByNameRequest{
		Namespace:      ns,
		SecretName:     secretName,
		ResourceKind:   secret.RESOURCE_APPLICATION,
		ResourceId:     unit.AppId,
		ResourceName:   unit.Name,
		WithValue:      true,
		ExpectedDomain: secret.DOMAIN_OPS,
	}
	sec, err := secret.GetService().GetSecretForResourceByName(ctx, req)
	if err != nil {
		return "", exception.NewBadRequest("解析 Secret %s 失败: %s（请确认已补值并启用）", secretName, err)
	}
	// 按字段取值只有**一处实现** ✓（value / metadata.<key>，见 flow/secret.ResolveFieldValue ✓）：
	// 原来这里与 Job 入参展开各写一份 ✗ ⇒ 语义与报错文案会各自漂移，
	// 第三个消费方（主机落点配置）只能再抄一遍 ✗。
	return secret.ResolveFieldValue(sec, secretName, field)
}

func expandFileMergeItems(it mergeWorkItem) []mergeWorkItem {
	entries := it.content.EffectiveFileEntries()
	if len(entries) == 0 {
		return []mergeWorkItem{it}
	}
	if len(entries) == 1 && entries[0].MountPath == "" {
		return []mergeWorkItem{it}
	}
	attachmentMount := strings.TrimSpace(it.mountPath)
	out := make([]mergeWorkItem, 0, len(entries))
	for _, e := range entries {
		fi := it
		mountPath := strings.TrimSpace(e.MountPath)
		// 单文件块：单元关联 mount_path 可覆盖块内路径（与 legacy 单文件行为一致）
		if len(entries) == 1 && attachmentMount != "" {
			mountPath = attachmentMount
		}
		fi.mountPath = mountPath
		if e.FileMode != "" {
			fi.fileMode = e.FileMode
		}
		// 块级或条目级任一标记敏感，该文件就走 Secret
		fi.secret = it.secret || e.Secret
		fi.content = deployconfig.BlockContentSnapshot{
			FileFormat:  it.content.FileFormat,
			FileContent: e.Content,
			FileEntries: nil,
			EnvEntries:  nil,
		}
		out = append(out, fi)
	}
	return out
}

func (i *DeployConfigServiceImpl) mergeOneFileItem(
	ctx context.Context,
	unit *deployunit.DeployUnit,
	out *deployconfig.EffectiveConfig,
	pathAcc map[string]*pathFileAcc,
	secretRefSet map[string]struct{},
	it mergeWorkItem,
	resolveSecrets bool,
) error {
	path := strings.TrimSpace(it.mountPath)
	if path == "" {
		return exception.NewBadRequest("文件块 %s 缺少 mount_path", it.blockName)
	}
	content := it.content.FileContent
	for _, n := range extractSecretNamesFromContent(content) {
		secretRefSet[n] = struct{}{}
	}
	if resolveSecrets {
		resolved, err := i.resolveFileSecrets(ctx, unit.Namespace, content, unit)
		if err != nil {
			return err
		}
		content = resolved
	}
	blob := &deployconfig.FileBlob{
		Format: it.content.FileFormat, FileMode: deployconfig.NormalizeFileMode(it.fileMode),
		Content: []byte(content), ContentText: content, Secret: it.secret,
	}
	acc, exists := pathAcc[path]
	if !exists {
		pathAcc[path] = &pathFileAcc{
			blob: blob, blockName: it.blockName, blockID: it.blockID, format: it.content.FileFormat,
		}
		out.Files[path] = blob
		out.SourceTrace = append(out.SourceTrace, deployconfig.MergeTrace{
			KeyOrPath: path, BlockId: it.blockID, BlockName: it.blockName, Kind: "file",
		})
		return nil
	}
	mode := deployconfig.NormalizeMountMergeMode(it.mountMergeMode)
	if mode == "" {
		if deployconfig.IsMergeableFileFormat(acc.format) && acc.format == it.content.FileFormat {
			mode = deployconfig.MOUNT_MERGE_MODE_MERGE
		} else {
			return exception.NewBadRequest(
				"挂载路径 %s：块 %s 无法与 %s 自动合并（格式 %s 不支持合并或格式不一致），请在后序关联上设置 mount_merge_mode=overwrite 并确认覆盖",
				path, it.blockName, acc.blockName, it.content.FileFormat,
			)
		}
	}
	switch mode {
	case deployconfig.MOUNT_MERGE_MODE_OVERWRITE:
		pathAcc[path] = &pathFileAcc{
			blob: blob, blockName: it.blockName, blockID: it.blockID, format: it.content.FileFormat,
		}
		out.Files[path] = blob
	case deployconfig.MOUNT_MERGE_MODE_MERGE:
		if !deployconfig.IsMergeableFileFormat(acc.format) || acc.format != it.content.FileFormat {
			return exception.NewBadRequest(
				"挂载路径 %s：块 %s 与 %s 格式 %s 不支持合并，请改用 overwrite",
				path, acc.blockName, it.blockName, it.content.FileFormat,
			)
		}
		merged, err := deployconfig.MergeFileContent(acc.format, acc.blob.ContentText, content)
		if err != nil {
			return exception.NewBadRequest("挂载路径 %s 合并失败（%s 与 %s）: %s", path, acc.blockName, it.blockName, err)
		}
		blob.ContentText = merged
		blob.Content = []byte(merged)
		pathAcc[path] = &pathFileAcc{
			blob: blob, blockName: it.blockName, blockID: it.blockID, format: it.content.FileFormat,
		}
		out.Files[path] = blob
	default:
		return exception.NewBadRequest("无效的 mount_merge_mode: %s", mode)
	}
	out.SourceTrace = append(out.SourceTrace, deployconfig.MergeTrace{
		KeyOrPath: path, BlockId: it.blockID, BlockName: it.blockName, Kind: "file",
	})
	return nil
}
