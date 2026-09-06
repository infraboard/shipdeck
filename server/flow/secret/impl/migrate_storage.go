package impl

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/infraboard/shipdeck/server/flow/event"
	"github.com/infraboard/shipdeck/server/flow/secret"
	"github.com/infraboard/shipdeck/server/flow/secret/storage"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"gorm.io/gorm"
)

func (i *SecretServiceImpl) MigrateStorage(ctx context.Context, req *secret.MigrateStorageRequest) (*secret.Secret, error) {
	if err := req.Validate(); err != nil {
		return nil, exception.NewBadRequest("%s", err.Error())
	}
	ins, err := i.getSecret(ctx, req.SecretId)
	if err != nil {
		return nil, err
	}
	if secret.IsReferenceKind(ins.SecretKind) {
		return nil, exception.NewBadRequest("引用类型 Secret 不支持迁仓；请迁移目标 Secret")
	}

	source := secret.NormalizeStorageEngine(ins.StoragePolicy.Engine)
	if source == "" {
		source = secret.STORAGE_APPLICATION
	}
	target := secret.NormalizeStorageEngine(req.TargetEngine)
	if source == target {
		return nil, exception.NewBadRequest("Secret 已在引擎 %s，无需迁仓", target)
	}
	if !i.materialStore().Enabled(string(target)) {
		return nil, exception.NewBadRequest("目标存储引擎 %s 未启用或未配置", target)
	}

	oldRef := strings.TrimSpace(ins.StoragePolicy.EngineRef)
	oldEngine := source
	beforeCipher := ins.SecretValue
	prevVersion := ins.CurrentVersion
	if prevVersion <= 0 {
		prevVersion = 1
	}

	hasValue := secret.HasMaterial(ins)
	var plain string
	if hasValue {
		tmp := *ins
		if err := secret.ReadMaterial(ctx, i.materialStore(), &tmp); err != nil {
			return nil, err
		}
		plain = tmp.SecretValue
		if strings.TrimSpace(plain) == "" {
			return nil, exception.NewBadRequest("源引擎读取到空值，拒绝迁仓")
		}
	}

	// 切换引擎；vault 的 ref 由 WriteMaterial/EnsureRef 重新生成
	ins.StoragePolicy.Engine = target
	ins.StoragePolicy.EngineRef = ""
	ins.LastBackendVersion = 0

	if hasValue {
		if err := secret.WriteMaterial(ctx, i.materialStore(), ins, plain); err != nil {
			return nil, err
		}
		ins.CurrentVersion = prevVersion + 1
	} else if target == secret.STORAGE_VAULT {
		// pending 无值：预分配 engine_ref，便于后续补值
		be, err := i.materialStore().Get(string(secret.STORAGE_VAULT))
		if err != nil {
			return nil, err
		}
		ref, err := be.EnsureRef(storage.RefInput{
			Namespace: ins.Namespace,
			SecretID:  ins.Id,
		})
		if err != nil {
			return nil, err
		}
		ins.StoragePolicy.EngineRef = ref
		ins.EncryptType = string(secret.STORAGE_VAULT)
		ins.SecretValue = ""
	} else {
		ins.EncryptType = secret.EncryptTypeApp
		ins.SecretValue = ""
	}

	now := time.Now()
	ins.UpdateAt = &now
	ins.UpdateBy = req.Operator

	err = datasource.DBFromCtx(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("id = ?", ins.Id).Save(ins).Error; err != nil {
			return err
		}
		if hasValue {
			note := fmt.Sprintf("migrate %s → %s", oldEngine, target)
			if err := i.appendVersionTx(tx, ins, beforeCipher, prevVersion, req.Operator, note); err != nil {
				return err
			}
		}
		if req.DestroySource && oldEngine == secret.STORAGE_APPLICATION {
			// 清空历史版本中的 application 密文列（当前行已是目标引擎形态）
			if err := tx.Model(&secret.SecretVersion{}).
				Where("secret_id = ?", ins.Id).
				Update("secret_value", "").Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		if hasValue && target == secret.STORAGE_VAULT {
			i.compensateVaultWrite(ctx, secret.STORAGE_VAULT, ins.StoragePolicy.EngineRef, ins.LastBackendVersion, true)
		}
		return nil, err
	}

	if req.DestroySource && oldEngine == secret.STORAGE_VAULT && oldRef != "" {
		if be, e := i.materialStore().Get(string(secret.STORAGE_VAULT)); e == nil {
			if delErr := be.Delete(ctx, oldRef); delErr != nil {
				i.log.Warn().Err(delErr).Str("engine_ref", oldRef).Msg("migrate destroy source vault path failed")
			}
		}
	}

	event.Record(ctx, event.NewEventSpec().
		SetNamespace(ins.Namespace).
		SetType(event.TypeSecretStorageMigrated).
		SetResourceKind(event.ResourceKindSecret).
		SetResourceName(ins.SecretName).
		SetMessage(fmt.Sprintf("Secret 存储迁仓 %s → %s", oldEngine, target)).
		SetOperator(req.Operator).
		SetReason("storage_migrate").
		SetLabel(event.LabelSecretID, ins.Id).
		SetLabel("from_engine", string(oldEngine)).
		SetLabel("to_engine", string(target)).
		SetLabel("destroy_source", fmt.Sprintf("%t", req.DestroySource)).
		SetLabel("version", fmt.Sprintf("%d", ins.CurrentVersion)).
		SetStoragePriority(event.StoragePriorityHigh))

	if hasValue {
		event.Record(ctx, event.NewEventSpec().
			SetNamespace(ins.Namespace).
			SetType(event.TypeSecretVersionCreated).
			SetResourceKind(event.ResourceKindSecret).
			SetResourceName(ins.SecretName).
			SetMessage(fmt.Sprintf("迁仓生成新版本 v%d", ins.CurrentVersion)).
			SetOperator(req.Operator).
			SetLabel(event.LabelSecretID, ins.Id).
			SetLabel("version", fmt.Sprintf("%d", ins.CurrentVersion)))
	}

	return ins.Desensitize(), nil
}
