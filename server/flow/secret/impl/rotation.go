package impl

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/infraboard/shipdeck/server/flow/crontab"
	"github.com/infraboard/shipdeck/server/flow/event"
	"github.com/infraboard/shipdeck/server/flow/job"
	"github.com/infraboard/shipdeck/server/flow/secret"
	"github.com/infraboard/shipdeck/server/flow/task"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"github.com/infraboard/mcube/v2/tools/diff"
	"gorm.io/gorm"
)

func (i *SecretServiceImpl) MintRotationToken(ctx context.Context, req *secret.MintRotationTokenRequest) (*secret.MintRotationTokenResult, error) {
	if req == nil || strings.TrimSpace(req.SecretId) == "" {
		return nil, exception.NewBadRequest("secret_id is required")
	}
	ins, err := i.getSecret(ctx, req.SecretId)
	if err != nil {
		return nil, err
	}
	if ins.RotationPolicy.Mode != secret.ROTATION_AUTOMATIC {
		return nil, exception.NewBadRequest("secret 未启用 automatic 轮转")
	}

	now := time.Now().UTC()
	db := datasource.DBFromCtx(ctx)
	var active int64
	if err := db.Model(&secret.RotationToken{}).
		Where("secret_id = ? AND consumed_at IS NULL AND revoked_at IS NULL AND expires_at > ?", ins.Id, now).
		Count(&active).Error; err != nil {
		return nil, err
	}
	if active > 0 {
		return nil, exception.NewConflict("已有进行中的轮转 token，请等待完成或过期")
	}

	deleteOld := ins.RotationPolicy.DeleteOldCredential
	ttl := secret.ResolveRotationTokenTTL(req.TimeoutSecond)
	tok, plain, err := secret.NewRotationTokenRecord(ins.Id, ins.Namespace, ttl, deleteOld)
	if err != nil {
		return nil, exception.NewBadRequest("%s", err.Error())
	}
	tok.ScheduleId = strings.TrimSpace(req.ScheduleId)
	tok.CronRecordId = strings.TrimSpace(req.CronRecordId)
	tok.TaskId = strings.TrimSpace(req.TaskId)

	if err := db.Create(tok).Error; err != nil {
		return nil, err
	}

	apiBase := strings.TrimRight(strings.TrimSpace(i.RotationAPIBase), "/")
	inject := map[string]string{
		secret.ParamRotationToken:       plain,
		secret.ParamSecretID:            ins.Id,
		secret.ParamSecretName:          ins.SecretName,
		secret.ParamRotationAPIBase:     apiBase,
		secret.ParamNamespace:           ins.Namespace,
		secret.ParamRotationStep:        secret.RotationStepAll,
		secret.ParamRotationAttemptID:   tok.Id,
		secret.ParamDeleteOldCredential: fmt.Sprintf("%t", deleteOld),
		secret.ParamSecretKind:          ins.SecretKind,
		secret.ParamSecurityLevel:       string(ins.SecurityLevel),
		secret.ParamRotationExpiresAt:   tok.ExpiresAt.Format(time.RFC3339),
	}
	if tok.TaskId != "" {
		inject[secret.ParamTaskID] = tok.TaskId
	}

	return &secret.MintRotationTokenResult{
		TokenId:   tok.Id,
		Token:     plain,
		ExpiresAt: tok.ExpiresAt,
		Inject:    inject,
	}, nil
}

func (i *SecretServiceImpl) lookupToken(ctx context.Context, plain string) (*secret.RotationToken, error) {
	plain = strings.TrimSpace(plain)
	if plain == "" {
		return nil, exception.NewUnauthorized("缺少轮转 token")
	}
	hash := secret.HashRotationToken(plain)
	tok := &secret.RotationToken{}
	if err := datasource.DBFromCtx(ctx).Where("token_hash = ?", hash).First(tok).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, exception.NewUnauthorized("轮转 token 无效")
		}
		return nil, err
	}
	return tok, nil
}

func (i *SecretServiceImpl) GetRotationContext(ctx context.Context, tokenPlain string) (*secret.RotationContext, error) {
	tok, err := i.lookupToken(ctx, tokenPlain)
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	if tok.RevokedAt != nil {
		return nil, exception.NewUnauthorized("轮转 token 已吊销")
	}
	if tok.ConsumedAt == nil && now.After(tok.ExpiresAt) {
		return nil, exception.NewUnauthorized("轮转 token 已过期")
	}
	ins, err := i.getSecret(ctx, tok.SecretId)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(ins.Namespace) != strings.TrimSpace(tok.Namespace) {
		return nil, exception.NewUnauthorized("轮转 token 与 secret 空间不匹配")
	}
	return &secret.RotationContext{
		SecretId:      ins.Id,
		SecretName:    ins.SecretName,
		Namespace:     ins.Namespace,
		SecretKind:    ins.SecretKind,
		SecurityLevel: string(ins.SecurityLevel),
		Labels:        cloneStringMap(ins.SecretLabel),
		Metadata:      cloneStringMap(ins.MetaData),
		ExpiresAt:     tok.ExpiresAt,
		TokenId:       tok.Id,
	}, nil
}

func (i *SecretServiceImpl) RotateWithToken(ctx context.Context, req *secret.RotateWithTokenRequest) (*secret.RotateWithTokenResult, error) {
	if req == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	tok, err := i.lookupToken(ctx, req.Token)
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()

	// 幂等：已消费 → 200
	if tok.ConsumedAt != nil {
		ins, err := i.getSecret(ctx, tok.SecretId)
		if err != nil {
			return nil, err
		}
		return &secret.RotateWithTokenResult{
			SecretId:       ins.Id,
			SecretName:     ins.SecretName,
			CurrentVersion: ins.CurrentVersion,
			AlreadyRotated: true,
			Message:        "already rotated",
		}, nil
	}
	if tok.RevokedAt != nil {
		return nil, exception.NewUnauthorized("轮转 token 已吊销")
	}
	if now.After(tok.ExpiresAt) {
		return nil, exception.NewUnauthorized("轮转 token 已过期")
	}

	value := strings.TrimSpace(req.SecretValue)
	if value == "" || value == secret.MaskedValue {
		return nil, exception.NewBadRequest("secret_value 不能为空")
	}

	ins, err := i.getSecret(ctx, tok.SecretId)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(ins.Namespace) != strings.TrimSpace(tok.Namespace) {
		return nil, exception.NewUnauthorized("轮转 token 与 secret 空间不匹配")
	}

	beforeValue := ins.SecretValue
	prevVersion := ins.CurrentVersion
	if prevVersion <= 0 {
		prevVersion = 1
	}
	ins.SecretValue = value
	if err := secret.WriteMaterial(ctx, i.materialStore(), ins, value); err != nil {
		return nil, err
	}
	ins.CurrentVersion = prevVersion + 1
	ins.RotationPolicy.LastRotatedAt = &now
	ins.RotationPolicy.LastRotationStatus = secret.RotationStatusSucceeded
	ins.RotationPolicy.LastRotationTaskId = tok.TaskId
	ins.RotationPolicy.LastRotationResult = "SUCCESS"
	ins.UpdateAt = &now
	ins.UpdateBy = "rotation_token"

	err = datasource.DBFromCtx(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("id = ?", ins.Id).Save(ins).Error; err != nil {
			return err
		}
		if err := i.appendVersionTx(tx, ins, beforeValue, prevVersion, "rotation", "rotate"); err != nil {
			return err
		}
		consumed := now
		res := tx.Model(&secret.RotationToken{}).
			Where("id = ? AND consumed_at IS NULL AND revoked_at IS NULL", tok.Id).
			Updates(map[string]any{
				"consumed_at":      consumed,
				"consumed_version": ins.CurrentVersion,
			})
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return exception.NewConflict("轮转 token 已被消费")
		}
		return nil
	})
	if err != nil {
		// 并发下可能已被消费 → 再查幂等（此时对端已成功落库，勿补偿销毁）
		if tok2, e2 := i.lookupToken(ctx, req.Token); e2 == nil && tok2.ConsumedAt != nil {
			ins2, _ := i.getSecret(ctx, tok2.SecretId)
			if ins2 != nil {
				return &secret.RotateWithTokenResult{
					SecretId:       ins2.Id,
					SecretName:     ins2.SecretName,
					CurrentVersion: ins2.CurrentVersion,
					AlreadyRotated: true,
					Message:        "already rotated",
				}, nil
			}
		}
		i.compensateVaultWrite(ctx, secret.NormalizeStorageEngine(ins.StoragePolicy.Engine),
			ins.StoragePolicy.EngineRef, ins.LastBackendVersion, false)
		return nil, err
	}

	event.Record(ctx, event.NewEventSpec().
		SetNamespace(ins.Namespace).
		SetType(event.TypeSecretRotated).
		SetResourceKind(event.ResourceKindSecret).
		SetResourceName(ins.SecretName).
		SetMessage(fmt.Sprintf("Secret 轮转成功 v%d", ins.CurrentVersion)).
		SetOperator("rotation_token").
		SetLabel(event.LabelSecretID, ins.Id).
		SetLabel("version", fmt.Sprintf("%d", ins.CurrentVersion)).
		SetLabel("engine", string(secret.NormalizeStorageEngine(ins.StoragePolicy.Engine))).
		SetLabel("rotation_token_id", tok.Id).
		SetLabel("task_id", tok.TaskId).
		SetLabel("delete_old_credential", fmt.Sprintf("%t", tok.DeleteOldCredential)).
		SetStoragePriority(event.StoragePriorityPermanent))

	i.notifyRotationOutcome(ctx, ins.Id, secret.RotationStatusSucceeded, "SUCCESS", tok.TaskId)

	return &secret.RotateWithTokenResult{
		SecretId:       ins.Id,
		SecretName:     ins.SecretName,
		CurrentVersion: ins.CurrentVersion,
		Message:        "rotated",
	}, nil
}

func (i *SecretServiceImpl) RevokeRotationTokenByTask(ctx context.Context, taskID string) error {
	taskID = strings.TrimSpace(taskID)
	if taskID == "" {
		return nil
	}
	now := time.Now().UTC()
	return datasource.DBFromCtx(ctx).Model(&secret.RotationToken{}).
		Where("task_id = ? AND consumed_at IS NULL AND revoked_at IS NULL", taskID).
		Updates(map[string]any{"revoked_at": now}).Error
}

func (i *SecretServiceImpl) RevokeActiveRotationTokensBySecret(ctx context.Context, secretID string) error {
	secretID = strings.TrimSpace(secretID)
	if secretID == "" {
		return nil
	}
	now := time.Now().UTC()
	return datasource.DBFromCtx(ctx).Model(&secret.RotationToken{}).
		Where("secret_id = ? AND consumed_at IS NULL AND revoked_at IS NULL", secretID).
		Updates(map[string]any{"revoked_at": now}).Error
}

func (i *SecretServiceImpl) HandleRotationTaskFinished(ctx context.Context, taskID, status, message string) error {
	taskID = strings.TrimSpace(taskID)
	if taskID == "" {
		return nil
	}
	db := datasource.DBFromCtx(ctx)
	tok := &secret.RotationToken{}
	err := db.Where("task_id = ?", taskID).Order("create_at desc").First(tok).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil
		}
		return err
	}

	status = strings.TrimSpace(status)
	resultCode := parseRotationResultCode(message)
	now := time.Now().UTC()

	// 失败 / 取消 → 吊销未消费 token
	if isFailureStatus(status) {
		if tok.ConsumedAt == nil && tok.RevokedAt == nil {
			_ = db.Model(tok).Updates(map[string]any{"revoked_at": now}).Error
		}
		_ = i.patchRotationObservability(ctx, tok.SecretId, secret.RotationStatusFailed, taskID, resultCode)
		return nil
	}

	// 成功 → 空转检测
	if isSuccessStatus(status) {
		if tok.ConsumedAt == nil {
			if tok.RevokedAt == nil {
				_ = db.Model(tok).Updates(map[string]any{"revoked_at": now}).Error
			}
			_ = i.patchRotationObservability(ctx, tok.SecretId, secret.RotationStatusIncomplete, taskID, "INCOMPLETE")
			msg := secret.RedactRotationSecrets("ROTATION_RESULT=INCOMPLETE token not consumed")
			_ = i.markCronRecordFailed(ctx, tok.CronRecordId, msg)
			return secret.ErrRotationIncomplete
		}
		code := resultCode
		if code == "" {
			code = "SUCCESS"
		}
		_ = i.patchRotationObservability(ctx, tok.SecretId, secret.RotationStatusSucceeded, taskID, code)
	}
	return nil
}

func (i *SecretServiceImpl) markCronRecordFailed(ctx context.Context, cronRecordID, message string) error {
	cronRecordID = strings.TrimSpace(cronRecordID)
	if cronRecordID == "" {
		return nil
	}
	message = secret.RedactRotationSecrets(message)
	if len(message) > 2000 {
		message = message[:2000]
	}
	return datasource.DBFromCtx(ctx).Model(&crontab.CronRecord{}).
		Where("id = ? AND status IN ?", cronRecordID, []string{
			string(crontab.RECORD_STATUS_RECEIVED),
			string(crontab.RECORD_STATUS_SUCCESS),
		}).
		Updates(map[string]any{
			"status":  crontab.RECORD_STATUS_FAILED,
			"message": message,
		}).Error
}

func (i *SecretServiceImpl) patchRotationObservability(ctx context.Context, secretID, status, taskID, result string) error {
	ins, err := i.getSecret(ctx, secretID)
	if err != nil {
		return err
	}
	ins.RotationPolicy.LastRotationStatus = status
	ins.RotationPolicy.LastRotationTaskId = taskID
	if result != "" {
		ins.RotationPolicy.LastRotationResult = result
	}
	now := time.Now()
	ins.UpdateAt = &now
	if err := datasource.DBFromCtx(ctx).Model(ins).Select("rotation_policy", "update_at").Updates(ins).Error; err != nil {
		return err
	}
	i.notifyRotationOutcome(ctx, secretID, status, result, taskID)
	return nil
}

func (i *SecretServiceImpl) UpdateRotationPolicy(ctx context.Context, req *secret.UpdateRotationPolicyRequest) (*secret.Secret, error) {
	if err := req.Validate(); err != nil {
		return nil, exception.NewBadRequest("%s", err.Error())
	}
	ins, err := i.getSecret(ctx, req.SecretId)
	if err != nil {
		return nil, err
	}
	if secret.IsReferenceKind(ins.SecretKind) {
		return nil, exception.NewBadRequest("引用类型 Secret 不支持轮转；请在目标 Secret 上配置轮转")
	}

	before := *ins
	prevScheduleID := strings.TrimSpace(ins.RotationPolicy.ScheduleId)
	prevMode := ins.RotationPolicy.Mode
	ins.RotationPolicy = req.ToPolicy(ins.RotationPolicy)
	if err := secret.ValidateLifecycleForLevel(ins.SecurityLevel, &ins.LifecyclePolicy, &ins.RotationPolicy); err != nil {
		return nil, err
	}

	now := time.Now()
	ins.UpdateAt = &now
	ins.UpdateBy = req.Operator

	err = datasource.DBFromCtx(ctx).Transaction(func(tx *gorm.DB) error {
		txCtx := datasource.WithTransactionCtx(ctx, tx)
		if err := tx.Where("id = ?", req.SecretId).Select("rotation_policy", "update_at", "update_by").Updates(ins).Error; err != nil {
			return err
		}
		return i.syncRotationBinding(txCtx, ins, prevScheduleID, prevMode)
	})
	if err != nil {
		return nil, err
	}

	base := event.NewEventSpec().
		SetNamespace(ins.Namespace).
		SetType(event.TypeSecretUpdated).
		SetResourceKind(event.ResourceKindSecret).
		SetResourceName(ins.SecretName).
		SetMessage("更新 Secret 轮转策略").
		SetOperator(req.Operator).
		SetLabel(event.LabelSecretID, ins.Id).
		SetLabel("rotation_mode", string(ins.RotationPolicy.Mode))
	records := diff.CompareNormalized(before.RotationPolicy, ins.RotationPolicy, &diff.Options{OnlyTaggedFields: false})
	event.RecordResourceDiffs(ctx, base, records)

	return i.desensitizeWithLifecycle(ctx, ins), nil
}

func (i *SecretServiceImpl) TriggerRotationNow(ctx context.Context, req *secret.TriggerRotationNowRequest) (*secret.TriggerRotationNowResult, error) {
	if err := req.Validate(); err != nil {
		return nil, exception.NewBadRequest("%s", err.Error())
	}
	ins, err := i.getSecret(ctx, req.SecretId)
	if err != nil {
		return nil, err
	}
	if ins.RotationPolicy.Mode != secret.ROTATION_AUTOMATIC {
		return nil, exception.NewBadRequest("仅 automatic 轮转支持立即执行")
	}
	sid := strings.TrimSpace(ins.RotationPolicy.ScheduleId)
	if sid == "" {
		return nil, exception.NewBadRequest("未绑定 schedule_id")
	}
	rec, err := crontab.GetService().ManualTrigger(ctx, crontab.NewManualTriggerRequest(sid))
	if err != nil {
		return nil, err
	}
	out := &secret.TriggerRotationNowResult{
		ScheduleId: sid,
		Message:    "triggered",
	}
	if rec != nil {
		out.RecordId = rec.ID
	}
	return out, nil
}

// ValidateRotationBindingExtras 同空间 / purpose / 删旧能力（在 syncRotationBinding 中调用）。
func (i *SecretServiceImpl) validateRotationJobAndSchedule(ctx context.Context, ins *secret.Secret, sch *crontab.Schedule, jobID string) error {
	if ins == nil || sch == nil {
		return exception.NewBadRequest("rotation binding invalid")
	}
	secNS := strings.TrimSpace(ins.Namespace)
	schNS := strings.TrimSpace(sch.Namespace)
	if secNS == "" {
		secNS = "default"
	}
	if schNS == "" {
		schNS = "default"
	}
	if secNS != schNS {
		return exception.NewBadRequest("轮转 Schedule 必须与 Secret 同一空间")
	}

	j, err := job.GetService().DescribeJob(ctx, job.NewDescribeJobRequest(jobID).SetNamespace(secNS))
	if err != nil {
		return exception.NewBadRequest("rotation job 无效: %s", err)
	}
	jobNS := strings.TrimSpace(j.Namespace)
	if jobNS == "" {
		jobNS = "default"
	}
	if jobNS != secNS {
		return exception.NewBadRequest("轮转 Job 必须与 Secret 同一空间（禁止跨空间公开 Job）")
	}
	if job.NormalizePurpose(j.Purpose) != job.PURPOSE_SECRET_ROTATION {
		return exception.NewBadRequest("轮转 Job 的 purpose 必须为 secret_rotation")
	}
	if job.NormalizeStatus(j.Status) != job.STATUS_PUBLISHED {
		return exception.NewBadRequest("轮转 Job 必须已发布")
	}

	paramNames := make([]string, 0, len(j.InputParams))
	for _, p := range j.InputParams {
		if p != nil {
			paramNames = append(paramNames, p.Name)
		}
	}
	supports := secret.JobSupportsDeleteOldCredential(j.Extension, paramNames)
	if ins.RotationPolicy.DeleteOldCredential && !supports {
		return exception.NewBadRequest("当前轮转 Job 不支持删除旧凭证（delete_old_credential）")
	}
	return nil
}

func isSuccessStatus(s string) bool {
	s = strings.TrimSpace(s)
	return s == string(task.STATUS_SUCCESS) || s == "success"
}

func isFailureStatus(s string) bool {
	s = strings.TrimSpace(s)
	switch task.STATUS(s) {
	case task.STATUS_FAILED, task.STATUS_CANCELED, task.STATUS_SKIP:
		return true
	}
	switch s {
	case "failed", "canceled", "cancelled", "skip", "超时":
		return true
	default:
		return false
	}
}

func parseRotationResultCode(msg string) string {
	msg = strings.TrimSpace(msg)
	const prefix = "ROTATION_RESULT="
	idx := strings.Index(msg, prefix)
	if idx < 0 {
		return ""
	}
	rest := strings.TrimSpace(msg[idx+len(prefix):])
	if rest == "" {
		return ""
	}
	fields := strings.Fields(rest)
	if len(fields) == 0 {
		return ""
	}
	return fields[0]
}
