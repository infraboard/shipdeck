package impl

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/infraboard/shipdeck/server/flow/crontab"
	"github.com/infraboard/shipdeck/server/flow/event"
	"github.com/infraboard/shipdeck/server/flow/secret"
	"github.com/infraboard/shipdeck/server/mcenter/namespace"
	"github.com/infraboard/shipdeck/server/mcenter/user"
	"github.com/infraboard/shipdeck/server/mdeploy/apprelease"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"github.com/infraboard/mcube/v2/types"
	"gorm.io/gorm/clause"
)

const envSecretNotifyWebhook = "SECRET_NOTIFY_WEBHOOK_URL"
const envSecretDetailBaseURL = "SECRET_DETAIL_BASE_URL"

func (i *SecretServiceImpl) UpdateOwners(ctx context.Context, req *secret.UpdateOwnersRequest) (*secret.Secret, error) {
	if err := req.Validate(); err != nil {
		return nil, exception.NewBadRequest("%s", err.Error())
	}
	ins, err := i.getSecret(ctx, req.SecretId)
	if err != nil {
		return nil, err
	}
	ins.OwnerUser = req.OwnerUser
	ins.MaintainerUsers = req.MaintainerUsers
	now := time.Now()
	ins.UpdateAt = &now
	ins.UpdateBy = req.Operator
	if err := datasource.DBFromCtx(ctx).Model(ins).
		Select("owner_user", "maintainer_users", "update_at", "update_by").
		Updates(ins).Error; err != nil {
		return nil, err
	}
	return i.desensitizeWithLifecycle(ctx, ins), nil
}

func (i *SecretServiceImpl) UpdateLifecyclePolicy(ctx context.Context, req *secret.UpdateLifecyclePolicyRequest) (*secret.Secret, error) {
	if err := req.Validate(); err != nil {
		return nil, exception.NewBadRequest("%s", err.Error())
	}
	ins, err := i.getSecret(ctx, req.SecretId)
	if err != nil {
		return nil, err
	}
	pol := req.LifecyclePolicy
	pol.Normalize()
	if err := secret.ValidateLifecycleForLevel(ins.SecurityLevel, &pol, &ins.RotationPolicy); err != nil {
		return nil, err
	}
	ins.LifecyclePolicy = pol
	now := time.Now()
	ins.UpdateAt = &now
	ins.UpdateBy = req.Operator
	if err := datasource.DBFromCtx(ctx).Model(ins).
		Select("lifecycle_policy", "update_at", "update_by").
		Updates(ins).Error; err != nil {
		return nil, err
	}
	return i.desensitizeWithLifecycle(ctx, ins), nil
}

func (i *SecretServiceImpl) ListNotifyInbox(ctx context.Context, req *secret.ListNotifyInboxRequest) (*types.Set[*secret.NotifyInbox], error) {
	if req == nil {
		req = secret.NewListNotifyInboxRequest()
	}
	user := strings.TrimSpace(req.UserName)
	if user == "" {
		return nil, exception.NewBadRequest("user_name is required")
	}
	db := datasource.DBFromCtx(ctx).Model(&secret.NotifyInbox{}).Where("user_name = ?", user)
	if req.UnreadOnly {
		db = db.Where("read_at IS NULL")
	}
	set := types.NewSet[*secret.NotifyInbox]()
	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, err
	}
	set.Total = total
	q := db.Order("create_at desc")
	if req.PageRequest != nil {
		q = q.Offset(int(req.ComputeOffset())).Limit(int(req.PageSize))
	}
	if err := q.Find(&set.Items).Error; err != nil {
		return nil, err
	}
	return set, nil
}

func (i *SecretServiceImpl) MarkNotifyInboxRead(ctx context.Context, req *secret.MarkNotifyInboxReadRequest) error {
	if req == nil {
		req = secret.NewMarkNotifyInboxReadRequest()
	}
	user := strings.TrimSpace(req.UserName)
	if user == "" {
		return exception.NewBadRequest("user_name is required")
	}
	now := time.Now().UTC()
	db := datasource.DBFromCtx(ctx).Model(&secret.NotifyInbox{}).
		Where("user_name = ? AND read_at IS NULL", user)
	if len(req.Ids) > 0 {
		db = db.Where("id IN ?", req.Ids)
	}
	return db.Update("read_at", now).Error
}

func (i *SecretServiceImpl) PreviewNotify(ctx context.Context, req *secret.PreviewNotifyRequest) (*secret.NotifyPreview, error) {
	if err := req.Validate(); err != nil {
		return nil, exception.NewBadRequest("%s", err.Error())
	}
	ins, err := i.getSecret(ctx, req.SecretId)
	if err != nil {
		return nil, err
	}
	if req.LifecyclePolicy != nil {
		pol := *req.LifecyclePolicy
		pol.Normalize()
		ins.LifecyclePolicy = pol
	}
	if ou := strings.TrimSpace(req.OwnerUser); ou != "" {
		ins.OwnerUser = ou
	}
	if req.MaintainerUsers != nil {
		ins.MaintainerUsers = secret.NormalizeOwnerUserList(req.MaintainerUsers)
	}
	next, cron, job := i.lookupRotationSchedule(ctx, ins)
	return secret.BuildNotifyPreview(ins, time.Now().UTC(), next, cron, job), nil
}

func (i *SecretServiceImpl) TestNotify(ctx context.Context, req *secret.TestNotifyRequest) (*secret.TestNotifyResult, error) {
	if err := req.Validate(); err != nil {
		return nil, exception.NewBadRequest("%s", err.Error())
	}
	ins, err := i.getSecret(ctx, req.SecretId)
	if err != nil {
		return nil, err
	}
	// 测通道：强制启用并至少走站内，避免「通知关了测不出」
	clone := *ins
	clone.LifecyclePolicy.Normalize()
	clone.LifecyclePolicy.Notify.Enabled = true
	if len(clone.LifecyclePolicy.Notify.Channels) == 0 {
		clone.LifecyclePolicy.Notify.Channels = []string{secret.NotifyChannelInApp, secret.NotifyChannelWebhook}
	}
	title := fmt.Sprintf("密钥「%s」通知通道测试", clone.SecretName)
	body := "这是一条测试通知。若你收到本消息，说明站内 / Webhook 通道配置可用。不含任何密文。"
	windowKey := fmt.Sprintf("test:%d", time.Now().UnixNano())
	sent := i.dispatchNotify(ctx, &clone, secret.NotifyEventExpiryRemind, windowKey, title, body, secret.ActionHintNone)
	out := &secret.TestNotifyResult{
		Sent:      sent,
		EventType: secret.NotifyEventExpiryRemind,
		Title:     title,
		Body:      body,
	}
	var ledger secret.NotifyLedger
	if err := datasource.DBFromCtx(ctx).
		Where("secret_id = ? AND event_type = ? AND window_key = ?", clone.Id, secret.NotifyEventExpiryRemind, windowKey).
		First(&ledger).Error; err == nil && strings.TrimSpace(ledger.ChannelStatus) != "" {
		_ = json.Unmarshal([]byte(ledger.ChannelStatus), &out.ChannelStatus)
	}
	return out, nil
}

func (i *SecretServiceImpl) ScanLifecycleNotifications(ctx context.Context) (*secret.LifecycleScanResult, error) {
	res := &secret.LifecycleScanResult{}
	db := datasource.DBFromCtx(ctx)
	now := time.Now().UTC()
	// 账本保留 ≥180 天：扫描时顺带清理更早记录
	cutoff := now.AddDate(0, 0, -secret.NotifyLedgerRetainDays)
	if err := db.Where("sent_at < ?", cutoff).Delete(&secret.NotifyLedger{}).Error; err != nil {
		i.log.Warn().Err(err).Msg("prune notify ledger failed")
	}
	var items []*secret.Secret
	if err := db.Find(&items).Error; err != nil {
		return nil, err
	}
	for _, ins := range items {
		if ins == nil {
			continue
		}
		st := secret.NormalizeStatus(ins.SecretStatus.Status)
		res.Scanned++
		ins.LifecyclePolicy.Normalize()

		// pending 长时间未补值：仍受 notify.enabled 约束（验收 #8）
		if st == secret.STATUS_PENDING {
			if ins.LifecyclePolicy.Notify.Enabled {
				i.scanPendingStale(ctx, ins, now, res)
			}
			continue
		}
		if st != secret.STATUS_ACTIVE {
			continue
		}
		if !ins.LifecyclePolicy.Notify.Enabled {
			continue
		}
		state, days, window := secret.ComputeExpiryState(ins, now)
		nextRun, cronExpr, jobName := i.lookupRotationSchedule(ctx, ins)
		switch state {
		case secret.ExpiryStateRemind:
			if days != nil {
				expKey := "unknown"
				if exp := secret.EffectiveExpiresAt(ins); exp != nil {
					expKey = exp.UTC().Format("2006-01-02")
				}
				// 同一提醒窗口只投一次：remind:{窗口天数}:{有效到期日}（非按自然日刷屏）
				windowKey := fmt.Sprintf("remind:%d:%s", window, expKey)
				title, body, hint := secret.BuildExpiryNotifyMessage(ins, state, nextRun, cronExpr, jobName)
				if i.dispatchNotify(ctx, ins, secret.NotifyEventExpiryRemind, windowKey, title, body, hint) {
					res.Sent++
					i.notifyRefConsumers(ctx, ins, secret.ExpiryStateRemind, now, res)
				} else {
					res.Skipped++
				}
			}
		case secret.ExpiryStateOverdue:
			if ins.LifecyclePolicy.Notify.OverdueEnabled {
				interval := ins.LifecyclePolicy.Notify.OverdueIntervalDays
				if interval <= 0 {
					interval = 1
				}
				dayIndex := int(now.Unix() / 86400)
				bucket := dayIndex / interval
				windowKey := fmt.Sprintf("overdue:%d", bucket)
				title, body, hint := secret.BuildExpiryNotifyMessage(ins, state, nextRun, cronExpr, jobName)
				if i.dispatchNotify(ctx, ins, secret.NotifyEventExpiryOverdue, windowKey, title, body, hint) {
					res.Sent++
					i.notifyRefConsumers(ctx, ins, secret.ExpiryStateOverdue, now, res)
					i.maybeEscalateOverdue(ctx, ins, now, res)
				} else {
					res.Skipped++
				}
			}
		}

		// 自动轮转预告
		if secret.ShouldNotifyRotationUpcoming(ins) && nextRun != nil &&
			secret.InUpcomingLeadWindow(now, nextRun, ins.LifecyclePolicy.Notify.UpcomingLeadHours) {
			windowKey := fmt.Sprintf("upcoming:%s", nextRun.UTC().Format("2006-01-02T15:04"))
			title, body, hint := secret.BuildRotationUpcomingMessage(ins, nextRun, cronExpr, jobName)
			if i.dispatchNotify(ctx, ins, secret.NotifyEventRotationUpcoming, windowKey, title, body, hint) {
				res.Sent++
			} else {
				res.Skipped++
			}
		}
	}
	return res, nil
}

func (i *SecretServiceImpl) scanPendingStale(ctx context.Context, ins *secret.Secret, now time.Time, res *secret.LifecycleScanResult) {
	threshold := secret.EffectivePendingStaleDays(ins)
	if threshold <= 0 {
		return
	}
	base := ins.CreateAt.UTC()
	ageDays := int(now.Sub(base).Hours() / 24)
	if ageDays < threshold {
		return
	}
	windowKey := fmt.Sprintf("pending_stale:%d:%s", threshold, now.Format("2006-01-02"))
	title, body := secret.BuildPendingStaleMessage(ins, ageDays)
	if i.dispatchNotify(ctx, ins, secret.NotifyEventPendingStale, windowKey, title, body, secret.ActionHintManualRequired) {
		res.Sent++
	} else {
		res.Skipped++
	}
}

// notifyRefConsumers 目标临期/逾期时，向引用方 Secret 责任人发摘要（目标策略开关，默认关）。
func (i *SecretServiceImpl) notifyRefConsumers(ctx context.Context, target *secret.Secret, state string, now time.Time, res *secret.LifecycleScanResult) {
	if target == nil || !target.LifecyclePolicy.Notify.NotifyRefConsumers {
		return
	}
	if secret.IsReferenceKind(target.SecretKind) {
		return
	}
	var refs []*secret.Secret
	if err := datasource.DBFromCtx(ctx).
		Where("ref_secret_id = ? AND secret_kind = ?", target.Id, secret.KindReference).
		Find(&refs).Error; err != nil || len(refs) == 0 {
		return
	}
	eventType := secret.NotifyEventRefTargetRemind
	if state == secret.ExpiryStateOverdue {
		eventType = secret.NotifyEventRefTargetOverdue
	}
	for _, ref := range refs {
		if ref == nil {
			continue
		}
		st := secret.NormalizeStatus(ref.SecretStatus.Status)
		if st == secret.STATUS_INACTIVE {
			continue
		}
		title, body := secret.BuildRefTargetNotifyMessage(ref, target, state)
		windowKey := fmt.Sprintf("ref:%s:%s:%s", state, target.Id, now.Format("2006-01-02"))
		if i.dispatchNotify(ctx, ref, eventType, windowKey, title, body, secret.ActionHintManualRequired) {
			res.Sent++
		} else {
			res.Skipped++
		}
	}
}

// maybeEscalateOverdue 连续 overdue 达到阈值时升级通知空间负责人。
func (i *SecretServiceImpl) maybeEscalateOverdue(ctx context.Context, ins *secret.Secret, now time.Time, res *secret.LifecycleScanResult) {
	threshold := secret.EffectiveEscalateAfterOverdueCount(ins)
	if threshold <= 0 || ins == nil {
		return
	}
	var n int64
	if err := datasource.DBFromCtx(ctx).Model(&secret.NotifyLedger{}).
		Where("secret_id = ? AND event_type = ?", ins.Id, secret.NotifyEventExpiryOverdue).
		Count(&n).Error; err != nil {
		return
	}
	if n < int64(threshold) || int(n)%threshold != 0 {
		return
	}
	owner := i.lookupNamespaceOwnerUserName(ctx, ins.Namespace)
	if owner == "" {
		i.log.Warn().Str("namespace", ins.Namespace).Str("secret_id", ins.Id).
			Msg("overdue escalate skipped: namespace owner not found")
		return
	}
	title, body := secret.BuildEscalationMessage(ins, int(n), threshold)
	windowKey := fmt.Sprintf("escalate:%d", int(n)/threshold)
	clone := *ins
	clone.LifecyclePolicy.Notify.Recipients.ExtraUsers = secret.NormalizeOwnerUserList(
		append(clone.LifecyclePolicy.Notify.Recipients.ExtraUsers, owner),
	)
	clone.LifecyclePolicy.Notify.Recipients.IncludeOwner = true
	clone.LifecyclePolicy.Notify.Recipients.IncludeMaintainers = true
	if i.dispatchNotify(ctx, &clone, secret.NotifyEventExpiryEscalated, windowKey, title, body, secret.ActionHintManualRequired) {
		res.Sent++
	} else {
		res.Skipped++
	}
}

func (i *SecretServiceImpl) lookupNamespaceOwnerUserName(ctx context.Context, nsCode string) string {
	nsCode = strings.TrimSpace(nsCode)
	if nsCode == "" {
		return ""
	}
	nsIns, err := namespace.GetService().DescribeNamespace(
		ctx, namespace.NewDescribeNamespaceRequest().SetNamespaceCode(nsCode),
	)
	if err != nil || nsIns == nil || nsIns.OwnerUserId == 0 {
		return ""
	}
	u, err := user.GetService().DescribeUser(ctx, user.NewDescribeUserRequestById(fmt.Sprintf("%d", nsIns.OwnerUserId)))
	if err != nil || u == nil {
		return ""
	}
	return strings.TrimSpace(u.UserName)
}

func (i *SecretServiceImpl) LifecycleStats(ctx context.Context, req *secret.LifecycleStatsRequest) (*secret.LifecycleStats, error) {
	if req == nil {
		req = secret.NewLifecycleStatsRequest()
	}
	db := datasource.DBFromCtx(ctx).Model(&secret.Secret{})
	if raw := strings.TrimSpace(string(req.Domain)); raw != "" {
		db = db.Where("domain = ?", secret.NormalizeDomain(req.Domain))
	}
	if ns := strings.TrimSpace(req.Namespace); ns != "" {
		db = db.Where("namespace = ?", ns)
	}
	var items []*secret.Secret
	if err := db.Find(&items).Error; err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	out := &secret.LifecycleStats{GeneratedAt: now}
	for _, ins := range items {
		if ins == nil {
			continue
		}
		out.Total++
		st := secret.NormalizeStatus(ins.SecretStatus.Status)
		switch st {
		case secret.STATUS_ACTIVE:
			out.Active++
		case secret.STATUS_PENDING:
			out.Pending++
			th := secret.EffectivePendingStaleDays(ins)
			age := int(now.Sub(ins.CreateAt.UTC()).Hours() / 24)
			if th > 0 && age >= th {
				out.PendingStale++
			}
		case secret.STATUS_INACTIVE:
			out.Inactive++
		}
		if st != secret.STATUS_ACTIVE {
			continue
		}
		state, _, _ := secret.ComputeExpiryState(ins, now)
		switch state {
		case secret.ExpiryStateNone:
			out.ExpiryNone++
		case secret.ExpiryStateOK:
			out.ExpiryOK++
		case secret.ExpiryStateRemind:
			out.ExpiryRemind++
		case secret.ExpiryStateOverdue:
			out.ExpiryOverdue++
		}
		rs := strings.TrimSpace(ins.RotationPolicy.LastRotationStatus)
		if rs == secret.RotationStatusFailed || rs == secret.RotationStatusIncomplete {
			out.RotationAbnormal++
		}
	}

	since := now.AddDate(0, 0, -7)
	ledgerDB := datasource.DBFromCtx(ctx).Model(&secret.NotifyLedger{}).Where("sent_at >= ?", since)
	if err := ledgerDB.Count(&out.NotifySent7d).Error; err != nil {
		return nil, err
	}
	var ledgers []secret.NotifyLedger
	_ = datasource.DBFromCtx(ctx).Model(&secret.NotifyLedger{}).
		Where("sent_at >= ?", since).
		Select("channel_status").
		Find(&ledgers).Error
	for _, row := range ledgers {
		if strings.Contains(row.ChannelStatus, "error:") {
			out.NotifyChannelError7d++
		}
	}
	if out.NotifySent7d > 0 {
		ok := out.NotifySent7d - out.NotifyChannelError7d
		if ok < 0 {
			ok = 0
		}
		out.NotifyDeliveryOKRate7d = float64(ok) / float64(out.NotifySent7d)
	}
	return out, nil
}

func (i *SecretServiceImpl) notifyRotationOutcome(ctx context.Context, secretID, status, resultCode, taskID string) {
	ins, err := i.getSecret(ctx, secretID)
	if err != nil || ins == nil {
		return
	}
	var eventType string
	switch status {
	case secret.RotationStatusSucceeded:
		if !secret.ShouldNotifyRotationSuccess(ins) {
			return
		}
		eventType = secret.NotifyEventRotationSucceeded
	case secret.RotationStatusIncomplete:
		if !secret.ShouldNotifyRotationFailure(ins) {
			return
		}
		eventType = secret.NotifyEventRotationIncomplete
	default:
		if !secret.ShouldNotifyRotationFailure(ins) {
			return
		}
		eventType = secret.NotifyEventRotationFailed
	}
	title, body := secret.BuildRotationResultMessage(ins, status, resultCode, taskID)
	windowKey := fmt.Sprintf("rot:%s:%s", status, strings.TrimSpace(taskID))
	if strings.TrimSpace(taskID) == "" {
		windowKey = fmt.Sprintf("rot:%s:%d", status, time.Now().UnixNano())
	}
	_ = i.dispatchNotify(ctx, ins, eventType, windowKey, title, body, secret.ActionHintNone)
}

func (i *SecretServiceImpl) notifyLifecycleHuman(ctx context.Context, ins *secret.Secret, eventType, title, body, windowKey string) {
	if ins == nil {
		return
	}
	ins.LifecyclePolicy.Normalize()
	// 删除事件始终尝试通知；其余受 enabled 约束
	if eventType != secret.NotifyEventDeleted && !ins.LifecyclePolicy.Notify.Enabled {
		return
	}
	if strings.TrimSpace(windowKey) == "" {
		windowKey = fmt.Sprintf("%s:%d", eventType, time.Now().UnixNano())
	}
	_ = i.dispatchNotify(ctx, ins, eventType, windowKey, title, body, secret.ActionHintNone)
}

func (i *SecretServiceImpl) notifyCreated(ctx context.Context, ins *secret.Secret) {
	if ins == nil {
		return
	}
	title := fmt.Sprintf("密钥「%s」已创建", ins.SecretName)
	body := fmt.Sprintf("空间 %s · 等级 %s。请确认责任人与到期/轮转策略。",
		nzStr(ins.Namespace, "—"), string(secret.NormalizeSecurityLevel(ins.SecurityLevel)))
	i.notifyLifecycleHuman(ctx, ins, secret.NotifyEventCreated, title, body, "created:"+ins.Id)
}

func (i *SecretServiceImpl) notifyValueChanged(ctx context.Context, ins *secret.Secret, reason string) {
	if ins == nil {
		return
	}
	title := fmt.Sprintf("密钥「%s」密文已变更", ins.SecretName)
	body := fmt.Sprintf("版本现为 v%d（原因：%s）。请确认引用方与下游是否需同步。",
		ins.CurrentVersion, nzStr(reason, "update"))
	windowKey := fmt.Sprintf("value:%d:%s", ins.CurrentVersion, nzStr(reason, "update"))
	i.notifyLifecycleHuman(ctx, ins, secret.NotifyEventValueChanged, title, body, windowKey)
}

func (i *SecretServiceImpl) notifyStatusTransition(ctx context.Context, ins *secret.Secret, from, to secret.STATUS) {
	if ins == nil || from == to {
		return
	}
	switch to {
	case secret.STATUS_INACTIVE:
		title := fmt.Sprintf("密钥「%s」已停用", ins.SecretName)
		body := "Secret 已设为 inactive，运行时取密将被拒绝，直至重新启用。"
		i.notifyLifecycleHuman(ctx, ins, secret.NotifyEventInactive, title, body,
			fmt.Sprintf("inactive:%s", time.Now().UTC().Format("2006-01-02")))
	case secret.STATUS_ACTIVE:
		if from == secret.STATUS_INACTIVE || from == secret.STATUS_PENDING {
			title := fmt.Sprintf("密钥「%s」已启用", ins.SecretName)
			body := "Secret 已恢复 active，可被授权资源取用。"
			i.notifyLifecycleHuman(ctx, ins, secret.NotifyEventReactivated, title, body,
				fmt.Sprintf("reactivated:%s", time.Now().UTC().Format("2006-01-02")))
		}
	}
}

func (i *SecretServiceImpl) notifyDeleted(ctx context.Context, ins *secret.Secret) {
	if ins == nil {
		return
	}
	// 删除默认抄送创建人
	clone := *ins
	clone.LifecyclePolicy.Normalize()
	clone.LifecyclePolicy.Notify.Recipients.IncludeCreateBy = true
	clone.LifecyclePolicy.Notify.Enabled = true
	title := fmt.Sprintf("密钥「%s」已删除", ins.SecretName)
	body := fmt.Sprintf("空间 %s 中的该 Secret 已被删除。引用方需改用其它凭证。", nzStr(ins.Namespace, "—"))
	_ = i.dispatchNotify(ctx, &clone, secret.NotifyEventDeleted, "deleted:"+ins.Id, title, body, secret.ActionHintNone)
}

func nzStr(s, def string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return def
	}
	return s
}

// dispatchNotify 去重后投递；返回 true 表示本次新发送。
func (i *SecretServiceImpl) dispatchNotify(ctx context.Context, ins *secret.Secret, eventType, windowKey, title, body, actionHint string) bool {
	if ins == nil {
		return false
	}
	db := datasource.DBFromCtx(ctx)
	ledger := secret.NewNotifyLedger(ins.Id, eventType, windowKey, title, body, actionHint)
	tx := db.Clauses(clause.OnConflict{DoNothing: true}).Create(ledger)
	if tx.Error != nil {
		i.log.Warn().Err(tx.Error).Str("secret_id", ins.Id).Str("event", eventType).Msg("notify ledger insert failed")
		return false
	}
	if tx.RowsAffected == 0 {
		return false
	}

	channels := ins.LifecyclePolicy.Notify.Channels
	if len(channels) == 0 {
		channels = []string{secret.NotifyChannelInApp, secret.NotifyChannelWebhook}
	}
	statusMap := map[string]string{}
	detailURL := i.secretDetailURL(ins)
	recipients := secret.ResolveNotifyRecipients(ins)

	for _, ch := range channels {
		switch strings.TrimSpace(ch) {
		case secret.NotifyChannelInApp:
			if err := i.sendInApp(ctx, ins, recipients, eventType, title, body, detailURL); err != nil {
				statusMap[ch] = "error:" + err.Error()
			} else {
				statusMap[ch] = "ok"
			}
		case secret.NotifyChannelWebhook:
			if err := i.sendWebhook(ctx, ins, eventType, title, body, actionHint, detailURL); err != nil {
				statusMap[ch] = "error:" + err.Error()
			} else {
				statusMap[ch] = "ok"
			}
		}
	}
	if b, err := json.Marshal(statusMap); err == nil {
		_ = db.Model(ledger).Update("channel_status", string(b)).Error
	}

	event.Record(ctx, event.NewEventSpec().
		SetNamespace(ins.Namespace).
		SetType(eventType).
		SetResourceKind(event.ResourceKindSecret).
		SetResourceName(ins.SecretName).
		SetMessage(title).
		SetLabel(event.LabelSecretID, ins.Id).
		SetLabel("action_hint", actionHint).
		SetLabel("window_key", windowKey))

	return true
}

func (i *SecretServiceImpl) sendInApp(ctx context.Context, ins *secret.Secret, users []string, eventType, title, body, detailURL string) error {
	db := datasource.DBFromCtx(ctx)
	for _, u := range users {
		row := secret.NewNotifyInbox(u, ins.Id, ins.Namespace, eventType, title, body, detailURL)
		if err := db.Create(row).Error; err != nil {
			return err
		}
	}
	return nil
}

func (i *SecretServiceImpl) sendWebhook(ctx context.Context, ins *secret.Secret, eventType, title, body, actionHint, detailURL string) error {
	url := strings.TrimSpace(ins.LifecyclePolicy.Notify.WebhookURL)
	if url == "" {
		url = strings.TrimSpace(os.Getenv(envSecretNotifyWebhook))
	}
	if url == "" {
		url = apprelease.LookupNotifyWebhookURL(ctx, ins.Namespace)
	}
	if url == "" {
		return nil
	}
	payload := map[string]any{
		"msg_type": "text",
		"content": map[string]string{
			"text": title + "\n" + body,
		},
		"event_type":     eventType,
		"secret_id":      ins.Id,
		"secret_name":    ins.SecretName,
		"namespace":      ins.Namespace,
		"domain":         string(secret.NormalizeDomain(ins.Domain)),
		"security_level": string(secret.NormalizeSecurityLevel(ins.SecurityLevel)),
		"severity":       webhookSeverity(eventType),
		"action_hint":    actionHint,
		"detail_url":     detailURL,
		"rotation_mode":  string(ins.RotationPolicy.Mode),
	}
	if exp := secret.EffectiveExpiresAt(ins); exp != nil {
		payload["effective_expires_at"] = exp.Format(time.RFC3339)
	}
	raw, _ := json.Marshal(payload)
	client := &http.Client{Timeout: 8 * time.Second}
	var lastErr error
	for attempt := 1; attempt <= secret.WebhookMaxAttempts; attempt++ {
		if attempt > 1 {
			backoff := time.Duration(1<<(attempt-2)) * 200 * time.Millisecond
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(backoff):
			}
		}
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(raw))
		if err != nil {
			return err
		}
		req.Header.Set("Content-Type", "application/json")
		resp, err := client.Do(req)
		if err != nil {
			lastErr = err
			continue
		}
		_ = resp.Body.Close()
		if resp.StatusCode < 300 {
			return nil
		}
		lastErr = fmt.Errorf("webhook status %d", resp.StatusCode)
	}
	return lastErr
}

func webhookSeverity(eventType string) string {
	switch eventType {
	case secret.NotifyEventExpiryOverdue,
		secret.NotifyEventExpiryEscalated,
		secret.NotifyEventRotationFailed,
		secret.NotifyEventRotationIncomplete:
		return "critical"
	case secret.NotifyEventExpiryRemind,
		secret.NotifyEventPendingStale,
		secret.NotifyEventRefTargetRemind,
		secret.NotifyEventRefTargetOverdue,
		secret.NotifyEventValueChanged,
		secret.NotifyEventInactive,
		secret.NotifyEventDeleted:
		return "warning"
	default:
		return "info"
	}
}

func (i *SecretServiceImpl) secretDetailURL(ins *secret.Secret) string {
	base := strings.TrimRight(strings.TrimSpace(os.Getenv(envSecretDetailBaseURL)), "/")
	path := "/develop/secrets/" + ins.Id
	if secret.NormalizeDomain(ins.Domain) == secret.DOMAIN_OPS {
		path = "/ops/secrets/" + ins.Id
	}
	return base + path
}

func (i *SecretServiceImpl) lookupRotationSchedule(ctx context.Context, ins *secret.Secret) (next *time.Time, cronExpr, jobName string) {
	if !secret.HasAutomaticRotation(ins) {
		return nil, "", ""
	}
	sid := strings.TrimSpace(ins.RotationPolicy.ScheduleId)
	if sid == "" {
		return nil, "", ""
	}
	var sch crontab.Schedule
	if err := datasource.DBFromCtx(ctx).Where("id = ?", sid).First(&sch).Error; err != nil {
		return nil, "", ""
	}
	cronExpr = sch.CronExpr
	jobName = strings.TrimSpace(ins.RotationPolicy.JobId)
	if sch.NextTriggeredAt != nil {
		t := sch.NextTriggeredAt.UTC()
		next = &t
	}
	return next, cronExpr, jobName
}

func (i *SecretServiceImpl) desensitizeWithLifecycle(ctx context.Context, ins *secret.Secret) *secret.Secret {
	out := ins.Desensitize()
	_ = i.attachRefTarget(ctx, out)
	i.attachLifecycleSummary(ctx, out)
	return out
}

func (i *SecretServiceImpl) attachLifecycleSummary(ctx context.Context, ins *secret.Secret) {
	if ins == nil {
		return
	}
	next, cron, job := i.lookupRotationSchedule(ctx, ins)
	ins.LifecycleSummary = secret.BuildLifecycleSummary(ins, time.Now().UTC(), next, cron, job)
}

func ensureCreateLifecycleDefaults(req *secret.CreateSecretSpec) {
	if req == nil {
		return
	}
	if strings.TrimSpace(req.OwnerUser) == "" {
		req.OwnerUser = strings.TrimSpace(req.CreateBy)
	}
	req.MaintainerUsers = secret.NormalizeOwnerUserList(req.MaintainerUsers)
	req.LifecyclePolicy.Normalize()
	if len(req.LifecyclePolicy.Notify.RemindBeforeDays) == 0 {
		req.LifecyclePolicy = secret.DefaultLifecyclePolicyForLevel(req.SecurityLevel)
	}
}
