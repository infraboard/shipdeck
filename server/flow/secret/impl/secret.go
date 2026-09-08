package impl

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/infraboard/shipdeck/server/flow/crontab"
	"github.com/infraboard/shipdeck/server/flow/event"
	"github.com/infraboard/shipdeck/server/flow/secret"
	"github.com/infraboard/shipdeck/server/flow/secret/storage"
	"github.com/infraboard/shipdeck/server/mcenter/namespace"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"github.com/infraboard/mcube/v2/tools/diff"
	"github.com/infraboard/mcube/v2/types"
	"gorm.io/gorm"
)

func (i *SecretServiceImpl) CreateSecret(ctx context.Context, req *secret.CreateSecretSpec) (*secret.Secret, error) {
	if req == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	// 创建不配置轮转 / 细访问规则；访问按等级注入默认，细规则走 UpdateAccessPolicy
	req.RotationPolicy = secret.RotationPolicy{Mode: secret.ROTATION_MANUAL}
	access, err := secret.DefaultAccessPolicyForCreate(req.SecurityLevel)
	if err != nil {
		return nil, err
	}
	req.AccessPolicy = access
	req.SharePolicy = secret.SharePolicy{Mode: secret.SHARE_NONE, AllowedNamespaces: []string{}}
	i.applyDefaultStorageEngine(&req.StoragePolicy)
	ensureCreateLifecycleDefaults(req)
	req.Normalize()
	if err := req.Validate(); err != nil {
		return nil, err
	}
	if !req.AllowManagedPlatformCIProvision {
		if err := secret.RejectUnauthorizedPlatformCICreate(req); err != nil {
			return nil, err
		}
	}
	if err := secret.ValidatePoliciesByLevel(req.SecurityLevel, &req.AccessPolicy, &req.StoragePolicy, &req.RotationPolicy, i.allowedEngines()...); err != nil {
		return nil, err
	}
	if err := secret.ValidateLifecycleForLevel(req.SecurityLevel, &req.LifecyclePolicy, &req.RotationPolicy); err != nil {
		return nil, err
	}
	req.Namespace = strings.TrimSpace(req.Namespace)
	if req.Namespace == "" {
		req.Namespace = namespace.DEFAULT_NS_NAME
	}

	db := datasource.DBFromCtx(ctx)
	var count int64
	if err := db.Model(&secret.Secret{}).
		Where("namespace = ? AND secret_name = ?", req.Namespace, req.SecretName).
		Count(&count).Error; err != nil {
		return nil, err
	}
	if count > 0 {
		return nil, exception.NewConflict("secret %s already exists in namespace %s", req.SecretName, req.Namespace)
	}

	if secret.IsReferenceKind(req.SecretKind) {
		if err := i.validateReferenceTarget(ctx, req.Namespace, req.RefSecretId); err != nil {
			return nil, err
		}
	}

	ins := secret.NewSecret(req)
	ins.CurrentVersion = 1
	if err := secret.WriteMaterial(ctx, i.materialStore(), ins, req.SecretValue); err != nil {
		return nil, err
	}

	err = db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(ins).Error; err != nil {
			return err
		}
		if secret.IsReferenceKind(ins.SecretKind) {
			return nil
		}
		// pending 且无敏感值：不写入版本历史
		if secret.NormalizeStatus(ins.SecretStatus.Status) == secret.STATUS_PENDING && !secret.HasMaterial(ins) {
			return nil
		}
		ver := secret.NewSecretVersion(ins.Id, ins.SecretValue, ins.CreateBy, "initial", 1, secret.VERSION_CURRENT)
		ver.BackendVersion = ins.LastBackendVersion
		return tx.Create(ver).Error
	})
	if err != nil {
		i.compensateVaultWrite(ctx, secret.NormalizeStorageEngine(ins.StoragePolicy.Engine),
			ins.StoragePolicy.EngineRef, ins.LastBackendVersion, true)
		return nil, err
	}

	event.Record(ctx, event.NewEventSpec().
		SetNamespace(ins.Namespace).
		SetType(event.TypeSecretCreated).
		SetResourceKind(event.ResourceKindSecret).
		SetResourceName(ins.SecretName).
		SetMessage("创建 Secret").
		SetOperator(ins.CreateBy).
		SetLabel(event.LabelSecretID, ins.Id).
		SetLabel("version", "1").
		SetLabel("engine", string(secret.NormalizeStorageEngine(ins.StoragePolicy.Engine))))

	i.notifyCreated(ctx, ins)

	out := ins.Desensitize()
	_ = i.attachRefTarget(ctx, out)
	i.attachLifecycleSummary(ctx, out)
	return out, nil
}

func (i *SecretServiceImpl) UpdateSecret(ctx context.Context, req *secret.UpdateSecretRequest) (*secret.Secret, error) {
	if req == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	// 基础更新忽略访问 / 轮转（分别走专用接口）；校验时暂用 L1 绕过等级挂钩
	savedLevel := req.SecurityLevel
	req.SecurityLevel = secret.SECURITY_L1
	req.AccessPolicy = secret.AccessPolicy{Mode: secret.ACCESS_OPEN, Rules: []secret.AccessRule{}}
	req.RotationPolicy = secret.RotationPolicy{Mode: secret.ROTATION_MANUAL}
	req.Normalize()
	if err := req.Validate(); err != nil {
		return nil, err
	}
	req.SecurityLevel = secret.NormalizeSecurityLevel(savedLevel)

	ins, err := i.getSecret(ctx, req.SecretId)
	if err != nil {
		return nil, err
	}

	wasManagedPlatformCI := secret.IsManagedPlatformCIRef(ins)
	if err := secret.RejectManagedPlatformCIMutation(ins, req.SecretKind, req.RefSecretId, req.SecretValue, false); err != nil {
		return nil, err
	}

	before := *ins
	before.SecretLabel = cloneStringMap(ins.SecretLabel)
	before.SecretExtension = cloneStringMap(ins.SecretExtension)
	before.MetaData = cloneStringMap(ins.MetaData)
	beforeValue := ins.SecretValue
	prevVersion := ins.CurrentVersion
	if prevVersion <= 0 {
		prevVersion = 1
	}
	prevLastRotated := ins.RotationPolicy.LastRotatedAt
	prevAccess := ins.AccessPolicy
	prevShare := ins.SharePolicy
	prevRotation := ins.RotationPolicy
	prevStorage := ins.StoragePolicy
	prevLifecycle := ins.LifecyclePolicy
	prevOwnerUser := ins.OwnerUser
	prevMaintainers := append([]string(nil), ins.MaintainerUsers...)
	prevRef := ins.RefSecretId
	prevKind := ins.SecretKind
	prevDomain := ins.Domain
	prevStatus := secret.NormalizeStatus(ins.SecretStatus.Status)

	ins.UpdateSecretSpec = req.UpdateSecretSpec
	ins.Domain = prevDomain // 产品域创建后不可改
	ins.AccessPolicy = prevAccess
	ins.SharePolicy = prevShare
	ins.RotationPolicy = prevRotation
	ins.LifecyclePolicy = prevLifecycle
	ins.OwnerUser = prevOwnerUser
	ins.MaintainerUsers = prevMaintainers
	ins.SecurityLevel = req.SecurityLevel
	// 存储引擎 / engine_ref 创建后不可改；仅允许调整 max_versions
	ins.StoragePolicy = prevStorage
	maxVersionsChanged := false
	if req.StoragePolicy.MaxVersions > 0 && req.StoragePolicy.MaxVersions != prevStorage.MaxVersions {
		ins.StoragePolicy.MaxVersions = req.StoragePolicy.MaxVersions
		maxVersionsChanged = true
	}

	if wasManagedPlatformCI {
		ins.SecretLabel = secret.EnsureManagedPlatformCILabels(ins.SecretLabel)
		ins.SecretKind = prevKind
		ins.RefSecretId = prevRef
	}

	// L2+ 若仍为 open（常见于从 L1 升级），自动改为空 allowlist（默认拒绝，待配置规则）
	if secret.NormalizeSecurityLevel(ins.SecurityLevel) != secret.SECURITY_L1 {
		ins.AccessPolicy.Normalize()
		if ins.AccessPolicy.Mode != secret.ACCESS_ALLOWLIST {
			ins.AccessPolicy = secret.AccessPolicy{Mode: secret.ACCESS_ALLOWLIST, Rules: []secret.AccessRule{}}
		}
	}

	// 禁止值类型 ↔ 引用类型互转；引用目标创建后不可改
	if secret.IsReferenceKind(prevKind) {
		ins.SecretKind = prevKind
		ins.SetKind(prevKind)
		ins.RefSecretId = prevRef
		ins.SecretValue = beforeValue
		req.SecretValue = secret.MaskedValue
	} else {
		ins.RefSecretId = ""
		if secret.IsReferenceKind(req.SecretKind) {
			return nil, exception.NewBadRequest("不可将已有 Secret 改为引用类型，请新建引用")
		}
	}

	if err := secret.ValidatePoliciesByLevel(ins.SecurityLevel, &ins.AccessPolicy, &ins.StoragePolicy, &ins.RotationPolicy, i.allowedEngines()...); err != nil {
		return nil, exception.NewBadRequest("%s", err.Error())
	}
	if err := secret.ValidateLifecycleForLevel(ins.SecurityLevel, &ins.LifecyclePolicy, &ins.RotationPolicy); err != nil {
		return nil, err
	}

	valueChanged := false
	now := time.Now()
	if secret.IsReferenceKind(ins.SecretKind) || strings.TrimSpace(req.SecretValue) == "" || req.SecretValue == secret.MaskedValue {
		ins.SecretValue = beforeValue
		ins.CurrentVersion = prevVersion
		ins.RotationPolicy.LastRotatedAt = prevLastRotated
	} else {
		if err := secret.WriteMaterial(ctx, i.materialStore(), ins, req.SecretValue); err != nil {
			return nil, err
		}
		valueChanged = true
		ins.CurrentVersion = prevVersion + 1
		ins.RotationPolicy.LastRotatedAt = &now
	}

	ins.UpdateAt = &now
	ins.UpdateBy = req.UpdateBy

	// 状态变更：启用须非空密文
	if st := secret.NormalizeStatus(req.Status); st != "" {
		if !secret.IsValidStatus(st) {
			return nil, exception.NewBadRequest("status 无效")
		}
		if st == secret.STATUS_ACTIVE {
			if valueChanged {
				if !secret.HasMaterial(ins) {
					return nil, exception.NewBadRequest("启用 Secret 前必须先填写非空密文")
				}
			} else {
				tmp := *ins
				tmp.SecretValue = beforeValue
				if err := secret.ReadMaterial(ctx, i.materialStore(), &tmp); err != nil {
					return nil, err
				}
				if strings.TrimSpace(tmp.SecretValue) == "" || tmp.SecretValue == secret.MaskedValue {
					return nil, exception.NewBadRequest("启用 Secret 前必须先填写非空密文")
				}
			}
		}
		ins.SecretStatus.Status = st
	}

	err = datasource.DBFromCtx(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("id = ?", req.SecretId).Save(ins).Error; err != nil {
			return err
		}
		if valueChanged {
			if err := i.appendVersionTx(tx, ins, beforeValue, prevVersion, req.UpdateBy, "update"); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		if valueChanged {
			i.compensateVaultWrite(ctx, secret.NormalizeStorageEngine(ins.StoragePolicy.Engine),
				ins.StoragePolicy.EngineRef, ins.LastBackendVersion, false)
		}
		return nil, err
	}

	if maxVersionsChanged &&
		secret.NormalizeStorageEngine(ins.StoragePolicy.Engine) == secret.STORAGE_VAULT &&
		strings.TrimSpace(ins.StoragePolicy.EngineRef) != "" {
		if be, e := i.materialStore().Get(string(secret.STORAGE_VAULT)); e == nil {
			if syncErr := be.ConfigureRetention(ctx, ins.StoragePolicy.EngineRef, ins.StoragePolicy.MaxVersions); syncErr != nil {
				i.log.Warn().Err(syncErr).
					Str("engine_ref", ins.StoragePolicy.EngineRef).
					Int("max_versions", ins.StoragePolicy.MaxVersions).
					Msg("sync vault max_versions failed")
			}
		}
	}

	if valueChanged {
		event.Record(ctx, event.NewEventSpec().
			SetNamespace(ins.Namespace).
			SetType(event.TypeSecretVersionCreated).
			SetResourceKind(event.ResourceKindSecret).
			SetResourceName(ins.SecretName).
			SetMessage(fmt.Sprintf("Secret 新版本 v%d", ins.CurrentVersion)).
			SetOperator(req.UpdateBy).
			SetLabel(event.LabelSecretID, ins.Id).
			SetLabel("version", fmt.Sprintf("%d", ins.CurrentVersion)))
		i.notifyValueChanged(ctx, ins, "update")
	}

	newStatus := secret.NormalizeStatus(ins.SecretStatus.Status)
	if prevStatus != newStatus {
		i.notifyStatusTransition(ctx, ins, prevStatus, newStatus)
	}

	base := event.NewEventSpec().
		SetNamespace(ins.Namespace).
		SetType(event.TypeSecretUpdated).
		SetResourceKind(event.ResourceKindSecret).
		SetResourceName(ins.SecretName).
		SetMessage("更新 Secret").
		SetOperator(req.UpdateBy).
		SetLabel(event.LabelSecretID, ins.Id)

	records := diff.CompareNormalized(before, *ins, &diff.Options{OnlyTaggedFields: true})
	if valueChanged {
		records = diff.AppendRecords(records, diff.MaskedChange("SecretValue", "密钥值", secret.MaskedValue, diff.LevelWarn))
	}
	event.RecordResourceDiffs(ctx, base, records)

	return i.desensitizeWithLifecycle(ctx, ins), nil
}

func (i *SecretServiceImpl) UpdateAccessPolicy(ctx context.Context, req *secret.UpdateAccessPolicyRequest) (*secret.Secret, error) {
	if err := req.Validate(); err != nil {
		return nil, exception.NewBadRequest("%s", err.Error())
	}
	ins, err := i.getSecret(ctx, req.SecretId)
	if err != nil {
		return nil, err
	}

	before := ins.AccessPolicy
	ins.AccessPolicy = req.AccessPolicy
	ins.AccessPolicy.Normalize()
	if err := secret.ValidatePoliciesByLevel(ins.SecurityLevel, &ins.AccessPolicy, &ins.StoragePolicy, &ins.RotationPolicy, i.allowedEngines()...); err != nil {
		return nil, err
	}

	now := time.Now()
	ins.UpdateAt = &now
	ins.UpdateBy = req.Operator

	if err := datasource.DBFromCtx(ctx).Model(ins).
		Where("id = ?", req.SecretId).
		Select("access_policy", "update_at", "update_by").
		Updates(ins).Error; err != nil {
		return nil, err
	}

	base := event.NewEventSpec().
		SetNamespace(ins.Namespace).
		SetType(event.TypeSecretUpdated).
		SetResourceKind(event.ResourceKindSecret).
		SetResourceName(ins.SecretName).
		SetMessage("更新 Secret 访问策略").
		SetOperator(req.Operator).
		SetLabel(event.LabelSecretID, ins.Id).
		SetLabel("access_mode", string(ins.AccessPolicy.Mode))
	records := diff.CompareNormalized(before, ins.AccessPolicy, &diff.Options{OnlyTaggedFields: false})
	event.RecordResourceDiffs(ctx, base, records)

	return ins.Desensitize(), nil
}

func (i *SecretServiceImpl) UpdateSharePolicy(ctx context.Context, req *secret.UpdateSharePolicyRequest) (*secret.Secret, error) {
	if err := req.Validate(); err != nil {
		return nil, exception.NewBadRequest("%s", err.Error())
	}
	ins, err := i.getSecret(ctx, req.SecretId)
	if err != nil {
		return nil, err
	}
	if secret.IsReferenceKind(ins.SecretKind) {
		return nil, exception.NewBadRequest("引用类型 Secret 不能配置共享授权；请在目标 Secret 上授权")
	}

	before := ins.SharePolicy
	ins.SharePolicy = req.SharePolicy
	ins.SharePolicy.Normalize()

	now := time.Now()
	ins.UpdateAt = &now
	ins.UpdateBy = req.Operator

	if err := datasource.DBFromCtx(ctx).Model(ins).
		Where("id = ?", req.SecretId).
		Select("share_policy", "update_at", "update_by").
		Updates(ins).Error; err != nil {
		return nil, err
	}

	base := event.NewEventSpec().
		SetNamespace(ins.Namespace).
		SetType(event.TypeSecretUpdated).
		SetResourceKind(event.ResourceKindSecret).
		SetResourceName(ins.SecretName).
		SetMessage("更新 Secret 跨空间共享授权").
		SetOperator(req.Operator).
		SetLabel(event.LabelSecretID, ins.Id).
		SetLabel("share_mode", string(ins.SharePolicy.Mode))
	records := diff.CompareNormalized(before, ins.SharePolicy, &diff.Options{OnlyTaggedFields: false})
	event.RecordResourceDiffs(ctx, base, records)

	return ins.Desensitize(), nil
}

func (i *SecretServiceImpl) MigrateSecretDomain(ctx context.Context, req *secret.MigrateSecretDomainRequest) (*secret.Secret, error) {
	if err := req.Validate(); err != nil {
		return nil, exception.NewBadRequest("%s", err.Error())
	}
	ins, err := i.getSecret(ctx, req.SecretId)
	if err != nil {
		return nil, err
	}
	from := secret.NormalizeDomain(ins.Domain)
	to := secret.NormalizeDomain(req.TargetDomain)
	if from == to {
		return nil, exception.NewBadRequest("Secret 已在域 %s，无需迁移", to)
	}

	now := time.Now()
	ins.Domain = to
	ins.UpdateAt = &now
	ins.UpdateBy = req.Operator

	if err := datasource.DBFromCtx(ctx).Model(ins).
		Where("id = ?", req.SecretId).
		Select("domain", "update_at", "update_by").
		Updates(ins).Error; err != nil {
		return nil, err
	}

	event.Record(ctx, event.NewEventSpec().
		SetNamespace(ins.Namespace).
		SetType(event.TypeSecretDomainMigrated).
		SetResourceKind(event.ResourceKindSecret).
		SetResourceName(ins.SecretName).
		SetMessage(fmt.Sprintf("Secret 产品域迁移 %s → %s", from, to)).
		SetOperator(req.Operator).
		SetReason("domain_migrate").
		SetLabel(event.LabelSecretID, ins.Id).
		SetLabel("from_domain", string(from)).
		SetLabel("to_domain", string(to)).
		SetStoragePriority(event.StoragePriorityHigh))

	return ins.Desensitize(), nil
}

func (i *SecretServiceImpl) DeleteSecret(ctx context.Context, req *secret.DeleteSecretRequest) (*secret.Secret, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	ins, err := i.getSecret(ctx, req.SecretId)
	if err != nil {
		return nil, err
	}
	prevScheduleID := strings.TrimSpace(ins.RotationPolicy.ScheduleId)
	prevMode := ins.RotationPolicy.Mode

	err = datasource.DBFromCtx(ctx).Transaction(func(tx *gorm.DB) error {
		txCtx := datasource.WithTransactionCtx(ctx, tx)
		// 先清轮转标签，再删数据
		cleared := *ins
		cleared.RotationPolicy.Mode = secret.ROTATION_MANUAL
		cleared.RotationPolicy.ScheduleId = ""
		cleared.RotationPolicy.JobId = ""
		if err := i.syncRotationBinding(txCtx, &cleared, prevScheduleID, prevMode); err != nil {
			return err
		}
		if err := i.RevokeActiveRotationTokensBySecret(txCtx, ins.Id); err != nil {
			return err
		}
		if err := tx.Where("secret_id = ?", ins.Id).Delete(&secret.SecretVersion{}).Error; err != nil {
			return err
		}
		return tx.Where("id = ?", req.SecretId).Delete(&secret.Secret{}).Error
	})
	if err != nil {
		return nil, err
	}

	// Vault：元数据删除后 best-effort 清 path（失败只打日志，不挡删除）
	if secret.NormalizeStorageEngine(ins.StoragePolicy.Engine) == secret.STORAGE_VAULT {
		if ref := strings.TrimSpace(ins.StoragePolicy.EngineRef); ref != "" {
			if be, e := i.materialStore().Get(string(secret.STORAGE_VAULT)); e == nil {
				if delErr := be.Delete(ctx, ref); delErr != nil {
					i.log.Warn().Err(delErr).Str("engine_ref", ref).Msg("vault delete after secret remove failed")
				}
			}
		}
	}

	event.Record(ctx, event.NewEventSpec().
		SetNamespace(ins.Namespace).
		SetType(event.TypeSecretDeleted).
		SetResourceKind(event.ResourceKindSecret).
		SetResourceName(ins.SecretName).
		SetMessage("删除 Secret").
		SetOperator(req.Operator).
		SetLabel(event.LabelSecretID, ins.Id))
	i.notifyDeleted(ctx, ins)
	return ins.Desensitize(), nil
}

func (i *SecretServiceImpl) GetSecret(ctx context.Context, req *secret.GetSecretRequest) (*secret.Secret, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	ins, err := i.getSecret(ctx, req.SecretId)
	if err != nil {
		return nil, err
	}
	out := ins.Desensitize()
	_ = i.attachRefTarget(ctx, out)
	i.attachLifecycleSummary(ctx, out)
	return out, nil
}

func (i *SecretServiceImpl) GetSecretForResource(ctx context.Context, req *secret.GetSecretForResourceRequest) (*secret.Secret, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	ins, err := i.getSecret(ctx, req.SecretId)
	if err != nil {
		return nil, err
	}
	if err := requireActiveSecret(ins); err != nil {
		return nil, err
	}
	if err := secret.AuthorizeDomain(ins, req.ExpectedDomain, req.AllowCrossDomain); err != nil {
		recordSecretAccessAudit(ctx, ins, event.TypeSecretAccessDenied, "domain_deny",
			req.ResourceKind, req.ResourceId, req.ResourceName, req.ExpectedDomain, err.Error())
		return nil, err
	}
	if err := secret.AuthorizeAccess(ins, req.ResourceKind, req.ResourceId, req.ResourceName); err != nil {
		recordSecretAccessAudit(ctx, ins, event.TypeSecretAccessDenied, "access_deny",
			req.ResourceKind, req.ResourceId, req.ResourceName, req.ExpectedDomain, err.Error())
		return nil, err
	}
	resolved, err := i.resolveReferenceValue(ctx, ins)
	if err != nil {
		return nil, err
	}
	if !req.WithValue {
		return resolved.Desensitize(), nil
	}
	if err := secret.ReadMaterial(ctx, i.materialStore(), resolved); err != nil {
		return nil, err
	}
	recordSecretAccessAudit(ctx, resolved, event.TypeSecretResolved, "resolve_ok",
		req.ResourceKind, req.ResourceId, req.ResourceName, req.ExpectedDomain, "")
	return resolved, nil
}

func (i *SecretServiceImpl) GetSecretForResourceByName(ctx context.Context, req *secret.GetSecretForResourceByNameRequest) (*secret.Secret, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	ns := strings.TrimSpace(req.Namespace)
	if ns == "" {
		ns = namespace.DEFAULT_NS_NAME
	}
	name := strings.TrimSpace(req.SecretName)
	ins, err := i.getSecretByName(ctx, ns, name)
	if err != nil {
		return nil, err
	}
	if err := requireActiveSecret(ins); err != nil {
		return nil, err
	}
	if err := secret.AuthorizeDomain(ins, req.ExpectedDomain, req.AllowCrossDomain); err != nil {
		recordSecretAccessAudit(ctx, ins, event.TypeSecretAccessDenied, "domain_deny",
			req.ResourceKind, req.ResourceId, req.ResourceName, req.ExpectedDomain, err.Error())
		return nil, err
	}
	nameArgs := append([]string{req.ResourceName}, req.ResourceNameAliases...)
	if err := secret.AuthorizeAccess(ins, req.ResourceKind, req.ResourceId, nameArgs...); err != nil {
		recordSecretAccessAudit(ctx, ins, event.TypeSecretAccessDenied, "access_deny",
			req.ResourceKind, req.ResourceId, req.ResourceName, req.ExpectedDomain, err.Error())
		return nil, err
	}
	resolved, err := i.resolveReferenceValue(ctx, ins)
	if err != nil {
		return nil, err
	}
	if !req.WithValue {
		return resolved.Desensitize(), nil
	}
	if err := secret.ReadMaterial(ctx, i.materialStore(), resolved); err != nil {
		return nil, err
	}
	recordSecretAccessAudit(ctx, resolved, event.TypeSecretResolved, "resolve_ok",
		req.ResourceKind, req.ResourceId, req.ResourceName, req.ExpectedDomain, "")
	return resolved, nil
}

// recordSecretAccessAudit 取密审计：不记明文；失败不影响主流程。
func recordSecretAccessAudit(
	ctx context.Context,
	ins *secret.Secret,
	eventType, reason string,
	kind secret.RESOURCE_KIND,
	resourceID, resourceName string,
	expected secret.DOMAIN,
	msg string,
) {
	if ins == nil {
		return
	}
	spec := event.NewEventSpec().
		SetNamespace(ins.Namespace).
		SetType(eventType).
		SetResourceKind(event.ResourceKindSecret).
		SetResourceName(ins.SecretName).
		SetReason(reason).
		SetLabel(event.LabelSecretID, ins.Id).
		SetLabel("resource_kind", string(secret.NormalizeResourceKind(kind))).
		SetLabel("resource_id", strings.TrimSpace(resourceID)).
		SetLabel("resource_name", strings.TrimSpace(resourceName)).
		SetLabel("expected_domain", string(secret.NormalizeDomain(expected))).
		SetLabel("secret_domain", string(secret.NormalizeDomain(ins.Domain))).
		SetStoragePriority(event.StoragePriorityHigh)
	if msg != "" {
		spec.SetMessage(msg)
	}
	if eventType == event.TypeSecretResolved {
		spec.SetStoragePriority(event.StoragePriorityMedium)
		spec.SetMessage(fmt.Sprintf("resolved for %s/%s", kind, strings.TrimSpace(resourceName+resourceID)))
	}
	event.Record(ctx, spec)
}

func requireActiveSecret(ins *secret.Secret) error {
	if ins == nil {
		return exception.NewNotFound("secret not found")
	}
	st := secret.NormalizeStatus(ins.SecretStatus.Status)
	switch st {
	case secret.STATUS_ACTIVE, "":
		return nil
	case secret.STATUS_PENDING:
		return exception.NewBadRequest("Secret %s 处于 pending（待补值），请补值并启用后再使用", ins.SecretName)
	case secret.STATUS_INACTIVE:
		return exception.NewBadRequest("Secret %s 已停用，无法取用", ins.SecretName)
	default:
		return exception.NewBadRequest("Secret %s 状态不可用: %s", ins.SecretName, st)
	}
}

func (i *SecretServiceImpl) QuerySecret(ctx context.Context, req *secret.QuerySecretRequest) (*types.Set[*secret.Secret], error) {
	if req.PageRequest == nil {
		req.PageRequest = secret.NewQuerySecretRequest().PageRequest
	}
	set := types.New[*secret.Secret]()
	query := datasource.DBFromCtx(ctx).Model(&secret.Secret{})
	if ns := strings.TrimSpace(req.Namespace); ns != "" {
		if ns == namespace.DEFAULT_NS_NAME {
			query = query.Where("namespace = ? OR namespace = '' OR namespace IS NULL", ns)
		} else {
			query = query.Where("namespace = ?", ns)
		}
	}
	if req.Keywords != "" {
		query = query.Where("secret_name LIKE ? OR secret_desc LIKE ?",
			"%"+req.Keywords+"%", "%"+req.Keywords+"%")
	}
	if level := strings.TrimSpace(string(req.SecurityLevel)); level != "" {
		query = query.Where("security_level = ?", secret.NormalizeSecurityLevel(secret.SECURITY_LEVEL(level)))
	}
	if kind := strings.TrimSpace(req.LabelKind); kind != "" {
		query = query.Where("secret_kind = ?", secret.NormalizeKind(kind))
	}
	if raw := strings.TrimSpace(string(req.Domain)); raw != "" {
		d := secret.NormalizeDomain(secret.DOMAIN(raw))
		if !secret.IsValidDomain(d) {
			return nil, exception.NewBadRequest("domain 无效，可选: delivery/ops")
		}
		if d == secret.DOMAIN_DELIVERY {
			query = query.Where("domain = ? OR domain = '' OR domain IS NULL", secret.DOMAIN_DELIVERY)
		} else {
			query = query.Where("domain = ?", d)
		}
	}

	expiryWant := strings.ToLower(strings.TrimSpace(req.ExpiryState))
	rotWant := strings.ToLower(strings.TrimSpace(req.LastRotationStatus))
	if expiryWant != "" || rotWant != "" {
		var all []*secret.Secret
		if err := query.Order("create_at desc").Find(&all).Error; err != nil {
			return nil, err
		}
		now := time.Now().UTC()
		matched := make([]*secret.Secret, 0, len(all))
		for _, item := range all {
			if expiryWant != "" {
				state, _, _ := secret.ComputeExpiryState(item, now)
				if state != expiryWant {
					continue
				}
			}
			if rotWant != "" {
				st := strings.ToLower(strings.TrimSpace(item.RotationPolicy.LastRotationStatus))
				if st != rotWant {
					continue
				}
			}
			matched = append(matched, item)
		}
		set.Total = int64(len(matched))
		start := int(req.ComputeOffset())
		end := start + int(req.PageSize)
		if start > len(matched) {
			start = len(matched)
		}
		if end > len(matched) {
			end = len(matched)
		}
		set.Items = matched[start:end]
		for idx := range set.Items {
			set.Items[idx] = set.Items[idx].Desensitize()
			_ = i.attachRefTarget(ctx, set.Items[idx])
			i.attachLifecycleSummary(ctx, set.Items[idx])
		}
		return set, nil
	}

	if err := query.Count(&set.Total).Error; err != nil {
		return nil, err
	}
	err := query.Order("create_at desc").
		Offset(int(req.ComputeOffset())).
		Limit(int(req.PageSize)).
		Find(&set.Items).Error
	if err != nil {
		return nil, err
	}
	for idx := range set.Items {
		set.Items[idx] = set.Items[idx].Desensitize()
		_ = i.attachRefTarget(ctx, set.Items[idx])
		i.attachLifecycleSummary(ctx, set.Items[idx])
	}
	return set, nil
}

func (i *SecretServiceImpl) QueryShareableSecrets(ctx context.Context, req *secret.QueryShareableSecretsRequest) (*types.Set[*secret.Secret], error) {
	if req == nil {
		req = secret.NewQueryShareableSecretsRequest()
	}
	if req.PageRequest == nil {
		req.PageRequest = secret.NewQueryShareableSecretsRequest().PageRequest
	}
	forNS := strings.TrimSpace(req.ForNamespace)
	if forNS == "" {
		forNS = namespace.DEFAULT_NS_NAME
	}

	query := datasource.DBFromCtx(ctx).Model(&secret.Secret{}).
		Where("secret_kind <> ?", secret.KindReference).
		Where("namespace <> ?", forNS)
	if req.Keywords != "" {
		query = query.Where("secret_name LIKE ? OR secret_desc LIKE ?",
			"%"+req.Keywords+"%", "%"+req.Keywords+"%")
	}
	if kind := strings.TrimSpace(req.LabelKind); kind != "" {
		query = query.Where("secret_kind = ?", secret.NormalizeKind(kind))
	}
	if raw := strings.TrimSpace(string(req.Domain)); raw != "" {
		d := secret.NormalizeDomain(secret.DOMAIN(raw))
		if !secret.IsValidDomain(d) {
			return nil, exception.NewBadRequest("domain 无效，可选: delivery/ops")
		}
		if d == secret.DOMAIN_DELIVERY {
			query = query.Where("domain = ? OR domain = '' OR domain IS NULL", secret.DOMAIN_DELIVERY)
		} else {
			query = query.Where("domain = ?", d)
		}
	}

	var all []*secret.Secret
	if err := query.Order("namespace asc, secret_name asc").Find(&all).Error; err != nil {
		return nil, err
	}
	matched := make([]*secret.Secret, 0, len(all))
	for _, item := range all {
		item.Normalize()
		if item.SharePolicy.AllowsNamespace(forNS) {
			matched = append(matched, item.Desensitize())
		}
	}

	set := types.New[*secret.Secret]()
	set.Total = int64(len(matched))
	offset := int(req.ComputeOffset())
	limit := int(req.PageSize)
	if limit <= 0 {
		limit = 20
	}
	if offset > len(matched) {
		offset = len(matched)
	}
	end := offset + limit
	if end > len(matched) {
		end = len(matched)
	}
	set.Items = matched[offset:end]
	return set, nil
}

func (i *SecretServiceImpl) ListVersions(ctx context.Context, req *secret.ListVersionsRequest) (*types.Set[*secret.SecretVersionView], error) {
	if req == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	if req.PageRequest == nil {
		req.PageRequest = secret.NewListVersionsRequest(req.SecretId).PageRequest
	}
	if req.PageSize == 0 {
		req.PageSize = 20
	}
	if req.PageNumber == 0 {
		req.PageNumber = 1
	}
	if err := req.Validate(); err != nil {
		return nil, err
	}
	ins, err := i.getSecret(ctx, req.SecretId)
	if err != nil {
		return nil, err
	}
	// 历史 Secret 可能只有 current_version 计数、无版本行；首次列表时补齐
	if err := i.ensureInitialVersionRow(ctx, ins); err != nil {
		return nil, err
	}

	set := types.New[*secret.SecretVersionView]()
	query := datasource.DBFromCtx(ctx).Model(&secret.SecretVersion{}).Where("secret_id = ?", req.SecretId)
	if err := query.Count(&set.Total).Error; err != nil {
		return nil, err
	}
	var items []*secret.SecretVersion
	if err := query.Order("version desc").
		Offset(int(req.ComputeOffset())).
		Limit(int(req.PageSize)).
		Find(&items).Error; err != nil {
		return nil, err
	}
	for _, it := range items {
		set.Items = append(set.Items, it.View())
	}
	return set, nil
}

// ensureInitialVersionRow 若版本表为空，用当前密文补一条 current 版本（兼容上线前已有 Secret）。
func (i *SecretServiceImpl) ensureInitialVersionRow(ctx context.Context, ins *secret.Secret) error {
	if ins == nil || strings.TrimSpace(ins.Id) == "" {
		return nil
	}
	db := datasource.DBFromCtx(ctx)
	var cnt int64
	if err := db.Model(&secret.SecretVersion{}).Where("secret_id = ?", ins.Id).Count(&cnt).Error; err != nil {
		return err
	}
	if cnt > 0 {
		return nil
	}
	ver := ins.CurrentVersion
	if ver <= 0 {
		ver = 1
	}
	createBy := strings.TrimSpace(ins.CreateBy)
	if createBy == "" {
		createBy = "system"
	}
	row := secret.NewSecretVersion(ins.Id, ins.SecretValue, createBy, "backfill", ver, secret.VERSION_CURRENT)
	if !ins.CreateAt.IsZero() {
		row.CreateAt = ins.CreateAt
	}
	return db.Create(row).Error
}

func (i *SecretServiceImpl) GetVersion(ctx context.Context, req *secret.GetVersionRequest) (*secret.SecretVersionView, error) {
	if req == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	if err := req.Validate(); err != nil {
		return nil, err
	}
	ins, err := i.getSecret(ctx, req.SecretId)
	if err != nil {
		return nil, err
	}
	if err := i.ensureInitialVersionRow(ctx, ins); err != nil {
		return nil, err
	}
	row := &secret.SecretVersion{}
	err = datasource.DBFromCtx(ctx).
		Where("secret_id = ? AND version = ?", req.SecretId, req.Version).
		First(row).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, exception.NewNotFound("version %d not found", req.Version)
		}
		return nil, err
	}
	return row.View(), nil
}

func (i *SecretServiceImpl) RollbackVersion(ctx context.Context, req *secret.RollbackVersionRequest) (*secret.Secret, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	ins, err := i.getSecret(ctx, req.SecretId)
	if err != nil {
		return nil, err
	}

	old := &secret.SecretVersion{}
	if err := datasource.DBFromCtx(ctx).
		Where("secret_id = ? AND version = ?", req.SecretId, req.Version).
		First(old).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, exception.NewNotFound("version %d not found", req.Version)
		}
		return nil, err
	}

	beforeValue := ins.SecretValue
	prevVersion := ins.CurrentVersion
	engine := secret.NormalizeStorageEngine(ins.StoragePolicy.Engine)

	var plain string
	switch engine {
	case secret.STORAGE_VAULT:
		if old.BackendVersion <= 0 {
			return nil, exception.NewBadRequest("历史版本缺少 backend_version，无法从 Vault 回滚")
		}
		be, err := i.materialStore().Get(string(secret.STORAGE_VAULT))
		if err != nil {
			return nil, err
		}
		raw, err := be.Get(ctx, ins.StoragePolicy.EngineRef, "", storage.GetOptions{Version: old.BackendVersion})
		if err != nil {
			return nil, err
		}
		plain = string(raw)
		if err := secret.WriteMaterial(ctx, i.materialStore(), ins, plain); err != nil {
			return nil, err
		}
	default:
		// application：历史行存的是密文，直接恢复
		ins.SecretValue = old.SecretValue
		ins.LastBackendVersion = 0
	}

	ins.CurrentVersion = prevVersion + 1
	now := time.Now()
	ins.UpdateAt = &now
	ins.UpdateBy = req.Operator
	ins.RotationPolicy.LastRotatedAt = &now

	err = datasource.DBFromCtx(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("id = ?", ins.Id).Save(ins).Error; err != nil {
			return err
		}
		note := req.Note
		if note == "" {
			note = fmt.Sprintf("rollback from v%d", req.Version)
		}
		return i.appendVersionTx(tx, ins, beforeValue, prevVersion, req.Operator, note)
	})
	if err != nil {
		if engine == secret.STORAGE_VAULT {
			i.compensateVaultWrite(ctx, secret.STORAGE_VAULT, ins.StoragePolicy.EngineRef, ins.LastBackendVersion, false)
		}
		return nil, err
	}

	event.Record(ctx, event.NewEventSpec().
		SetNamespace(ins.Namespace).
		SetType(event.TypeSecretVersionRollback).
		SetResourceKind(event.ResourceKindSecret).
		SetResourceName(ins.SecretName).
		SetMessage(fmt.Sprintf("回滚至历史 v%d → 新版本 v%d", req.Version, ins.CurrentVersion)).
		SetOperator(req.Operator).
		SetLabel(event.LabelSecretID, ins.Id).
		SetLabel("version", fmt.Sprintf("%d", ins.CurrentVersion)).
		SetLabel("from_version", fmt.Sprintf("%d", req.Version)).
		SetLabel("engine", string(engine)))
	i.notifyValueChanged(ctx, ins, "rollback")
	return ins.Desensitize(), nil
}

func (i *SecretServiceImpl) appendVersionTx(tx *gorm.DB, ins *secret.Secret, oldCipher string, oldVersion int, operator, note string) error {
	if err := tx.Model(&secret.SecretVersion{}).
		Where("secret_id = ? AND status = ?", ins.Id, secret.VERSION_CURRENT).
		Update("status", secret.VERSION_PREVIOUS).Error; err != nil {
		return err
	}
	if oldCipher != "" && oldVersion > 0 {
		var cnt int64
		if err := tx.Model(&secret.SecretVersion{}).Where("secret_id = ? AND version = ?", ins.Id, oldVersion).Count(&cnt).Error; err != nil {
			return err
		}
		if cnt == 0 {
			if err := tx.Create(secret.NewSecretVersion(ins.Id, oldCipher, operator, "legacy", oldVersion, secret.VERSION_PREVIOUS)).Error; err != nil {
				return err
			}
		}
	}
	ver := secret.NewSecretVersion(ins.Id, ins.SecretValue, operator, note, ins.CurrentVersion, secret.VERSION_CURRENT)
	ver.BackendVersion = ins.LastBackendVersion
	if err := tx.Create(ver).Error; err != nil {
		return err
	}
	return i.pruneVersionsTx(tx, ins, ins.StoragePolicy.MaxVersions)
}

func (i *SecretServiceImpl) pruneVersionsTx(tx *gorm.DB, ins *secret.Secret, maxVersions int) error {
	if ins == nil {
		return nil
	}
	secretID := ins.Id
	if maxVersions <= 0 {
		maxVersions = 5
	}
	var vers []secret.SecretVersion
	if err := tx.Where("secret_id = ?", secretID).Order("version desc").Find(&vers).Error; err != nil {
		return err
	}
	if len(vers) <= maxVersions {
		return nil
	}
	for _, v := range vers[maxVersions:] {
		if err := tx.Where("id = ?", v.Id).Delete(&secret.SecretVersion{}).Error; err != nil {
			return err
		}
	}
	// Vault：按 max_versions 销毁后端多余历史（best-effort，失败不影响 DB prune）
	if secret.NormalizeStorageEngine(ins.StoragePolicy.Engine) == secret.STORAGE_VAULT {
		if be, err := i.materialStore().Get(string(secret.STORAGE_VAULT)); err == nil {
			_ = be.DestroyVersions(context.Background(), ins.StoragePolicy.EngineRef, maxVersions)
		}
	}
	return nil
}

// syncRotationBinding 绑定/换绑/解绑轮转 Schedule Labels，须在同一事务上下文中调用。
func (i *SecretServiceImpl) syncRotationBinding(ctx context.Context, ins *secret.Secret, prevScheduleID string, prevMode secret.ROTATION_MODE) error {
	if ins == nil {
		return nil
	}
	curMode := ins.RotationPolicy.Mode
	curScheduleID := strings.TrimSpace(ins.RotationPolicy.ScheduleId)
	prevScheduleID = strings.TrimSpace(prevScheduleID)

	// 清掉旧 Schedule 上属于本 Secret 的互链标签
	needClearPrev := prevScheduleID != "" && (prevMode == secret.ROTATION_AUTOMATIC) &&
		(curMode != secret.ROTATION_AUTOMATIC || prevScheduleID != curScheduleID)
	if needClearPrev {
		if err := i.clearRotationLabels(ctx, prevScheduleID, ins.Id); err != nil {
			return err
		}
	}

	// 解绑或换绑时吊销进行中的轮转 token，避免悬挂写凭证
	if needClearPrev || curMode != secret.ROTATION_AUTOMATIC {
		if err := i.RevokeActiveRotationTokensBySecret(ctx, ins.Id); err != nil {
			return err
		}
	}

	if curMode != secret.ROTATION_AUTOMATIC {
		return nil
	}

	jid := strings.TrimSpace(ins.RotationPolicy.JobId)
	if curScheduleID == "" || jid == "" {
		return exception.NewBadRequest("automatic 轮转缺少 job_id 或 schedule_id")
	}

	svc := crontab.GetService()
	sch, err := svc.DescribeSchedule(ctx, crontab.NewDescribeScheduleRequest(curScheduleID))
	if err != nil {
		return exception.NewBadRequest("rotation schedule 无效: %s", err)
	}
	if sch.TargetType != crontab.TARGET_TYPE_JOB {
		return exception.NewBadRequest("rotation schedule 的 target_type 必须为 job")
	}
	parsed, err := crontab.ParseTarget(sch.TargetType, sch.Target)
	if err != nil {
		return exception.NewBadRequest("rotation schedule target 无效: %s", err)
	}
	jt, ok := parsed.(*crontab.JobTarget)
	if !ok {
		return exception.NewBadRequest("rotation schedule target 无效")
	}
	targetJobID := strings.TrimSpace(jt.JobId)
	if targetJobID == "" {
		return exception.NewBadRequest("rotation schedule 的 job target 必须配置 job_id")
	}
	if targetJobID != jid {
		return exception.NewBadRequest("rotation schedule 未指向配置的 job_id")
	}

	if err := i.validateRotationJobAndSchedule(ctx, ins, sch, jid); err != nil {
		return err
	}

	if sch.Labels == nil {
		sch.Labels = map[string]string{}
	}
	sch.Labels[secret.LabelSecretID] = ins.Id
	sch.Labels[secret.LabelSecretName] = ins.SecretName
	sch.Labels[secret.LabelPurpose] = secret.PurposeRotation

	upd := crontab.NewUpdateScheduleRequest(sch.ID)
	upd.ScheduleSpec = sch.ScheduleSpec
	if _, err := svc.UpdateSchedule(ctx, upd); err != nil {
		return exception.NewBadRequest("回写 rotation schedule 标签失败: %s", err)
	}
	return nil
}

func (i *SecretServiceImpl) clearRotationLabels(ctx context.Context, scheduleID, secretID string) error {
	scheduleID = strings.TrimSpace(scheduleID)
	secretID = strings.TrimSpace(secretID)
	if scheduleID == "" || secretID == "" {
		return nil
	}
	svc := crontab.GetService()
	sch, err := svc.DescribeSchedule(ctx, crontab.NewDescribeScheduleRequest(scheduleID))
	if err != nil {
		// 旧调度已删除则忽略
		return nil
	}
	if sch.Labels == nil {
		return nil
	}
	if sch.Labels[secret.LabelSecretID] != secretID {
		return nil
	}
	delete(sch.Labels, secret.LabelSecretID)
	delete(sch.Labels, secret.LabelSecretName)
	delete(sch.Labels, secret.LabelPurpose)
	upd := crontab.NewUpdateScheduleRequest(sch.ID)
	upd.ScheduleSpec = sch.ScheduleSpec
	if _, err := svc.UpdateSchedule(ctx, upd); err != nil {
		return exception.NewBadRequest("清理 rotation schedule 标签失败: %s", err)
	}
	return nil
}

func (i *SecretServiceImpl) getSecret(ctx context.Context, secretId string) (*secret.Secret, error) {
	ins := &secret.Secret{}
	if err := datasource.DBFromCtx(ctx).Where("id = ?", secretId).First(ins).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, exception.NewNotFound("secret %s not found", secretId)
		}
		return nil, err
	}
	ins.Normalize()
	return ins, nil
}

func (i *SecretServiceImpl) getSecretByName(ctx context.Context, ns, name string) (*secret.Secret, error) {
	ins := &secret.Secret{}
	query := datasource.DBFromCtx(ctx).Where("secret_name = ?", name)
	if ns == namespace.DEFAULT_NS_NAME {
		query = query.Where("namespace = ? OR namespace = '' OR namespace IS NULL", ns)
	} else {
		query = query.Where("namespace = ?", ns)
	}
	if err := query.First(ins).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, exception.NewNotFound("secret %s not found in namespace %s", name, ns)
		}
		return nil, err
	}
	ins.Normalize()
	return ins, nil
}

func cloneStringMap(in map[string]string) map[string]string {
	if in == nil {
		return map[string]string{}
	}
	out := make(map[string]string, len(in))
	for k, v := range in {
		out[k] = v
	}
	return out
}

func (i *SecretServiceImpl) validateReferenceTarget(ctx context.Context, consumerNS, refID string) error {
	refID = strings.TrimSpace(refID)
	if refID == "" {
		return exception.NewBadRequest("ref_secret_id is required")
	}
	target, err := i.getSecret(ctx, refID)
	if err != nil {
		return err
	}
	if secret.IsReferenceKind(target.SecretKind) {
		return exception.NewBadRequest("不允许链式引用：目标不能是引用类型 Secret")
	}
	if strings.EqualFold(strings.TrimSpace(target.Namespace), strings.TrimSpace(consumerNS)) {
		return exception.NewBadRequest("同空间请直接使用目标 Secret，无需创建引用")
	}
	if !target.SharePolicy.AllowsNamespace(consumerNS) {
		return exception.NewPermissionDeny(
			"目标 Secret %s/%s 未授权空间 %s 创建引用；请先在目标上配置共享授权",
			target.Namespace, target.SecretName, consumerNS,
		)
	}
	return nil
}

// resolveReferenceValue 一级解引用：用目标密文替换本地空值；保留本地身份与访问策略。
func (i *SecretServiceImpl) resolveReferenceValue(ctx context.Context, local *secret.Secret) (*secret.Secret, error) {
	if local == nil {
		return nil, exception.NewNotFound("secret not found")
	}
	if !secret.IsReferenceKind(local.SecretKind) {
		return local, nil
	}
	if strings.TrimSpace(local.RefSecretId) == "" {
		return nil, exception.NewBadRequest("引用 Secret 缺少 ref_secret_id")
	}
	target, err := i.getSecret(ctx, local.RefSecretId)
	if err != nil {
		return nil, err
	}
	if secret.IsReferenceKind(target.SecretKind) {
		return nil, exception.NewBadRequest("不允许链式引用")
	}
	if !target.SharePolicy.AllowsNamespace(local.Namespace) {
		return nil, exception.NewPermissionDeny(
			"目标 Secret 已撤销对本空间 %s 的引用授权", local.Namespace,
		)
	}
	out := *local
	out.SecretValue = target.SecretValue
	out.EncryptType = target.EncryptType
	out.StoragePolicy = target.StoragePolicy
	if len(target.MetaData) > 0 {
		out.MetaData = cloneStringMap(target.MetaData)
	}
	out.RefTarget = &secret.SecretRefTarget{
		Id:         target.Id,
		Namespace:  target.Namespace,
		SecretName: target.SecretName,
		SecretKind: target.SecretKind,
	}
	return &out, nil
}

func (i *SecretServiceImpl) attachRefTarget(ctx context.Context, ins *secret.Secret) error {
	if ins == nil || !secret.IsReferenceKind(ins.SecretKind) || strings.TrimSpace(ins.RefSecretId) == "" {
		return nil
	}
	target, err := i.getSecret(ctx, ins.RefSecretId)
	if err != nil {
		return nil
	}
	ins.RefTarget = &secret.SecretRefTarget{
		Id:         target.Id,
		Namespace:  target.Namespace,
		SecretName: target.SecretName,
		SecretKind: target.SecretKind,
	}
	return nil
}
