package secret

import (
	"fmt"
	"strings"
	"time"

	"github.com/infraboard/mcube/v2/exception"
)

// 到期状态（Describe / 列表投影）。
const (
	ExpiryStateNone    = "none"    // 无到期配置
	ExpiryStateOK      = "ok"      // 未进入提醒窗口
	ExpiryStateRemind  = "remind"  // 临期
	ExpiryStateOverdue = "overdue" // 已过期
)

// 通知通道。
const (
	NotifyChannelInApp   = "in_app"
	NotifyChannelWebhook = "webhook"
)

// 人读通知事件（与 Event type 对齐时可共用字符串）。
const (
	NotifyEventExpiryRemind         = "secret.expiry.remind"
	NotifyEventExpiryOverdue        = "secret.expiry.overdue"
	NotifyEventExpiryEscalated      = "secret.expiry.escalated"
	NotifyEventPendingStale         = "secret.pending_stale"
	NotifyEventRefTargetRemind      = "secret.ref_target.remind"
	NotifyEventRefTargetOverdue     = "secret.ref_target.overdue"
	NotifyEventRotationUpcoming     = "secret.rotation.upcoming"
	NotifyEventRotationSucceeded    = "secret.rotation.succeeded"
	NotifyEventRotationFailed       = "secret.rotation.failed"
	NotifyEventRotationIncomplete   = "secret.rotation.incomplete"
	NotifyEventCreated              = "secret.created"
	NotifyEventValueChanged         = "secret.value_changed"
	NotifyEventDeleted              = "secret.deleted"
	NotifyEventInactive             = "secret.inactive"
	NotifyEventReactivated          = "secret.reactivated"
)

// 默认：自动轮转预告提前量（小时）、pending 未补值告警阈值（天）。
const (
	DefaultUpcomingLeadHours       = 24
	DefaultPendingStaleDays        = 7
	DefaultEscalateAfterOverdueCnt = 3
	NotifyLedgerRetainDays         = 180
	WebhookMaxAttempts             = 3
)

// 行动指引（提醒文案分支）。
const (
	ActionHintAutoScheduled = "auto_rotation_scheduled"
	ActionHintManualRequired  = "manual_required"
	ActionHintNone            = "none"
)

// LifecyclePolicy 凭证到期 + 通知策略。
type LifecyclePolicy struct {
	// ExpiresAt 绝对过期时刻（UTC 存库，API 可为 RFC3339）。
	ExpiresAt *time.Time `json:"expires_at,omitempty" description:"绝对过期时间"`
	// MaxAgeDays 相对有效期：自 last_rotated_at ?? create_at 起算。
	MaxAgeDays *int `json:"max_age_days,omitempty" description:"相对有效天数"`
	// GraceDays 过期后宽限天数（仅影响告警升级文案，不自动放行取密）。
	GraceDays int `json:"grace_days,omitempty" description:"过期宽限天数"`
	Notify    NotifyPolicy `json:"notify" description:"通知策略"`
}

// NotifyPolicy 人读通知配置。
type NotifyPolicy struct {
	Enabled bool `json:"enabled" description:"是否启用生命周期扫描通知"`
	// Channels in_app | webhook；空则按默认双通道。
	Channels []string `json:"channels,omitempty" description:"通知通道"`
	// WebhookURL 空则回落空间/平台默认（Dispatcher 解析）。
	WebhookURL string `json:"webhook_url,omitempty" description:"出站 Webhook"`
	// RemindBeforeDays 临期窗口，如 [30,14,7,1]。
	RemindBeforeDays []int `json:"remind_before_days,omitempty" description:"临期提前提醒天数"`
	// OverdueEnabled 过期后是否继续提醒。
	OverdueEnabled bool `json:"overdue_enabled,omitempty" description:"是否启用逾期提醒"`
	// OverdueIntervalDays 逾期重提醒间隔，默认 1。
	OverdueIntervalDays int `json:"overdue_interval_days,omitempty" description:"逾期重提醒间隔天数"`
	// NotifyOnRotationSuccess 轮转成功是否通知；默认 true。
	NotifyOnRotationSuccess *bool `json:"notify_on_rotation_success,omitempty" description:"轮转成功通知"`
	// NotifyOnRotationFailure 轮转失败/空转是否通知；L3+ 强制 true。
	NotifyOnRotationFailure *bool `json:"notify_on_rotation_failure,omitempty" description:"轮转失败通知"`
	// NotifyRotationUpcoming 自动轮转预告；默认 true。
	NotifyRotationUpcoming *bool `json:"notify_rotation_upcoming,omitempty" description:"自动轮转预告"`
	// UpcomingLeadHours 距 next_run 多少小时内发预告；默认 24。
	UpcomingLeadHours int `json:"upcoming_lead_hours,omitempty" description:"轮转预告提前小时数"`
	// PendingStaleDays pending 超过 N 天未补值告警；默认 7；0 表示关闭。
	PendingStaleDays int `json:"pending_stale_days,omitempty" description:"pending 未补值告警天数"`
	// NotifyRefConsumers 目标临期/逾期时通知引用方空间责任人；默认 false。
	NotifyRefConsumers bool `json:"notify_ref_consumers,omitempty" description:"是否通知引用方"`
	// EscalateAfterOverdueCount 连续 overdue 投递达到 N 次后升级通知空间负责人；默认 3；0 关闭。
	EscalateAfterOverdueCount int `json:"escalate_after_overdue_count,omitempty" description:"逾期升级阈值"`
	Recipients                NotifyRecipients `json:"recipients" description:"收件人策略"`
}

// NotifyRecipients 收件人开关。
type NotifyRecipients struct {
	IncludeOwner       bool     `json:"include_owner" description:"包含负责人"`
	IncludeMaintainers bool     `json:"include_maintainers" description:"包含维护人"`
	IncludeCreateBy    bool     `json:"include_create_by" description:"包含创建人"`
	ExtraUsers         []string `json:"extra_users,omitempty" description:"额外用户"`
}

func (p *LifecyclePolicy) Normalize() {
	if p == nil {
		return
	}
	if p.GraceDays < 0 {
		p.GraceDays = 0
	}
	if p.MaxAgeDays != nil && *p.MaxAgeDays <= 0 {
		p.MaxAgeDays = nil
	}
	p.Notify.Normalize()
}

func (p *NotifyPolicy) Normalize() {
	if p == nil {
		return
	}
	p.WebhookURL = strings.TrimSpace(p.WebhookURL)
	p.Channels = uniqueTrimmed(p.Channels)
	if len(p.Channels) == 0 {
		p.Channels = []string{NotifyChannelInApp, NotifyChannelWebhook}
	}
	days := make([]int, 0, len(p.RemindBeforeDays))
	seen := map[int]struct{}{}
	for _, d := range p.RemindBeforeDays {
		if d <= 0 {
			continue
		}
		if _, ok := seen[d]; ok {
			continue
		}
		seen[d] = struct{}{}
		days = append(days, d)
	}
	p.RemindBeforeDays = days
	if p.OverdueIntervalDays <= 0 {
		p.OverdueIntervalDays = 1
	}
	if p.NotifyOnRotationSuccess == nil {
		t := true
		p.NotifyOnRotationSuccess = &t
	}
	if p.NotifyOnRotationFailure == nil {
		t := true
		p.NotifyOnRotationFailure = &t
	}
	if p.NotifyRotationUpcoming == nil {
		t := true
		p.NotifyRotationUpcoming = &t
	}
	if p.UpcomingLeadHours <= 0 {
		p.UpcomingLeadHours = DefaultUpcomingLeadHours
	}
	if p.PendingStaleDays < 0 {
		p.PendingStaleDays = 0
	}
	if p.EscalateAfterOverdueCount < 0 {
		p.EscalateAfterOverdueCount = 0
	}
	p.Recipients.ExtraUsers = uniqueTrimmed(p.Recipients.ExtraUsers)
	// 默认打开负责人 + 维护人
	if !p.Recipients.IncludeOwner && !p.Recipients.IncludeMaintainers &&
		!p.Recipients.IncludeCreateBy && len(p.Recipients.ExtraUsers) == 0 {
		p.Recipients.IncludeOwner = true
		p.Recipients.IncludeMaintainers = true
	}
}

// DefaultLifecyclePolicyForLevel 按等级注入默认生命周期/通知。
func DefaultLifecyclePolicyForLevel(level SECURITY_LEVEL) LifecyclePolicy {
	level = NormalizeSecurityLevel(level)
	p := LifecyclePolicy{
		Notify: NotifyPolicy{
			Enabled:             true,
			Channels:            []string{NotifyChannelInApp, NotifyChannelWebhook},
			RemindBeforeDays:    defaultRemindDays(level),
			OverdueEnabled:      level == SECURITY_L3 || level == SECURITY_L4,
			OverdueIntervalDays: 1,
			UpcomingLeadHours:   DefaultUpcomingLeadHours,
			PendingStaleDays:    DefaultPendingStaleDays,
			EscalateAfterOverdueCount: DefaultEscalateAfterOverdueCnt,
			Recipients: NotifyRecipients{
				IncludeOwner:       true,
				IncludeMaintainers: true,
			},
		},
	}
	p.Normalize()
	return p
}

func defaultRemindDays(level SECURITY_LEVEL) []int {
	switch NormalizeSecurityLevel(level) {
	case SECURITY_L1:
		return []int{7}
	case SECURITY_L2:
		return []int{14, 7, 1}
	default:
		return []int{30, 14, 7, 1}
	}
}

// ValidateLifecycleForLevel L4 必须到期或 automatic；Webhook 仅 http(s)。
func ValidateLifecycleForLevel(level SECURITY_LEVEL, lc *LifecyclePolicy, rotation *RotationPolicy) error {
	if lc == nil {
		lc = &LifecyclePolicy{}
	}
	lc.Normalize()
	if err := validateWebhookURL(lc.Notify.WebhookURL); err != nil {
		return err
	}
	level = NormalizeSecurityLevel(level)
	if level != SECURITY_L4 {
		return nil
	}
	hasExpiry := lc.ExpiresAt != nil || (lc.MaxAgeDays != nil && *lc.MaxAgeDays > 0)
	hasAuto := false
	if rotation != nil {
		rotation.Normalize()
		hasAuto = rotation.Mode == ROTATION_AUTOMATIC &&
			strings.TrimSpace(rotation.JobId) != "" &&
			strings.TrimSpace(rotation.ScheduleId) != ""
	}
	if !hasExpiry && !hasAuto {
		return exception.NewBadRequest("L4 必须配置到期（expires_at / max_age_days）或绑定自动轮转")
	}
	return nil
}

func validateWebhookURL(u string) error {
	u = strings.TrimSpace(u)
	if u == "" {
		return nil
	}
	if !strings.HasPrefix(u, "https://") && !strings.HasPrefix(u, "http://") {
		return exception.NewBadRequest("notify.webhook_url 仅支持 http(s)")
	}
	return nil
}

// EffectiveExpiresAt 取 expires_at 与 max_age 推算的较早者。
func EffectiveExpiresAt(sec *Secret) *time.Time {
	if sec == nil {
		return nil
	}
	lc := sec.LifecyclePolicy
	lc.Normalize()
	var candidates []*time.Time
	if lc.ExpiresAt != nil {
		t := lc.ExpiresAt.UTC()
		candidates = append(candidates, &t)
	}
	if lc.MaxAgeDays != nil && *lc.MaxAgeDays > 0 {
		base := sec.CreateAt
		if sec.RotationPolicy.LastRotatedAt != nil {
			base = *sec.RotationPolicy.LastRotatedAt
		}
		t := base.UTC().AddDate(0, 0, *lc.MaxAgeDays)
		candidates = append(candidates, &t)
	}
	if len(candidates) == 0 {
		return nil
	}
	min := candidates[0]
	for _, c := range candidates[1:] {
		if c.Before(*min) {
			min = c
		}
	}
	return min
}

// ComputeExpiryState 根据 now 与提醒窗口计算状态。
func ComputeExpiryState(sec *Secret, now time.Time) (state string, daysRemaining *int, remindWindow int) {
	exp := EffectiveExpiresAt(sec)
	if exp == nil {
		return ExpiryStateNone, nil, 0
	}
	now = now.UTC()
	expDay := time.Date(exp.Year(), exp.Month(), exp.Day(), 0, 0, 0, 0, time.UTC)
	nowDay := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	days := int(expDay.Sub(nowDay).Hours() / 24)
	daysRemaining = &days
	if days < 0 {
		return ExpiryStateOverdue, daysRemaining, 0
	}
	lc := sec.LifecyclePolicy
	lc.Normalize()
	window := 0
	for _, d := range lc.Notify.RemindBeforeDays {
		if days <= d && (window == 0 || d < window) {
			window = d
		}
	}
	// 进入任一提醒窗口（days <= max remind）
	maxRemind := 0
	for _, d := range lc.Notify.RemindBeforeDays {
		if d > maxRemind {
			maxRemind = d
		}
	}
	if maxRemind > 0 && days <= maxRemind {
		return ExpiryStateRemind, daysRemaining, window
	}
	return ExpiryStateOK, daysRemaining, 0
}

// HasAutomaticRotation 是否绑定有效自动轮转。
func HasAutomaticRotation(sec *Secret) bool {
	if sec == nil {
		return false
	}
	p := sec.RotationPolicy
	p.Normalize()
	return p.Mode == ROTATION_AUTOMATIC && p.JobId != "" && p.ScheduleId != ""
}

// BuildExpiryNotifyMessage 临期/逾期人读文案（含自动 vs 手动分支）。
func BuildExpiryNotifyMessage(sec *Secret, state string, nextRunAt *time.Time, cronExpr, jobName string) (title, body, actionHint string) {
	name := ""
	if sec != nil {
		name = sec.SecretName
	}
	exp := EffectiveExpiresAt(sec)
	expStr := ""
	if exp != nil {
		expStr = exp.Local().Format("2006-01-02 15:04")
	}
	stateLabel := "临期"
	if state == ExpiryStateOverdue {
		stateLabel = "已逾期"
		title = fmt.Sprintf("密钥「%s」已过期", name)
	} else {
		title = fmt.Sprintf("密钥「%s」即将到期", name)
	}

	if HasAutomaticRotation(sec) {
		actionHint = ActionHintAutoScheduled
		nextStr := "暂不可用，请打开定时任务详情"
		if nextRunAt != nil {
			nextStr = nextRunAt.Local().Format("2006-01-02 15:04")
		}
		job := strings.TrimSpace(jobName)
		if job == "" {
			job = sec.RotationPolicy.JobId
		}
		cron := strings.TrimSpace(cronExpr)
		if cron == "" {
			cron = "—"
		}
		body = fmt.Sprintf(
			"密钥「%s」将于 %s 到期（状态：%s）。\n已启用自动轮转：下次计划执行时间 %s（Cron：%s，Job：%s）。\n请确认 Agent 在线且能访问轮转 API；若下次执行晚于到期时刻，请提前「立即轮转」或调整 Schedule。",
			name, expStr, stateLabel, nextStr, cron, job,
		)
		if nextRunAt != nil && exp != nil && nextRunAt.After(*exp) {
			body += "\n注意：下次自动轮转晚于到期时间，建议立即轮转。"
		}
		return title, body, actionHint
	}

	actionHint = ActionHintManualRequired
	body = fmt.Sprintf(
		"密钥「%s」将于 %s 到期（状态：%s）。\n当前为手动轮转：请负责人/维护人尽快手动更新凭证或点击「立即轮转」，亦可在「轮转」页改为自动轮转并绑定 Job + 定时。",
		name, expStr, stateLabel,
	)
	return title, body, actionHint
}

// BuildRotationResultMessage 轮转结果通知文案。
func BuildRotationResultMessage(sec *Secret, status, resultCode, taskID string) (title, body string) {
	name := ""
	ver := 0
	if sec != nil {
		name = sec.SecretName
		ver = sec.CurrentVersion
	}
	switch status {
	case RotationStatusSucceeded:
		title = fmt.Sprintf("密钥「%s」轮转成功", name)
		body = fmt.Sprintf("版本已更新为 v%d。结果码：%s。任务：%s。", ver, nz(resultCode, "SUCCESS"), nz(taskID, "—"))
	case RotationStatusIncomplete:
		title = fmt.Sprintf("密钥「%s」轮转空转", name)
		body = fmt.Sprintf("任务显示成功但平台值未更新（空转）。请检查 Job 是否调用 Rotate API。任务：%s。", nz(taskID, "—"))
	default:
		title = fmt.Sprintf("密钥「%s」轮转失败", name)
		body = fmt.Sprintf("轮转失败，结果码：%s。任务：%s。Token 通常已吊销，可修复后「立即轮转」重试。", nz(resultCode, "FAILED"), nz(taskID, "—"))
	}
	return title, body
}

// BuildRotationUpcomingMessage 自动轮转预告文案。
func BuildRotationUpcomingMessage(sec *Secret, nextRunAt *time.Time, cronExpr, jobName string) (title, body, actionHint string) {
	name := ""
	if sec != nil {
		name = sec.SecretName
	}
	title = fmt.Sprintf("密钥「%s」即将自动轮转", name)
	actionHint = ActionHintAutoScheduled
	nextStr := "暂不可用，请打开定时任务详情"
	if nextRunAt != nil {
		nextStr = nextRunAt.Local().Format("2006-01-02 15:04")
	}
	job := strings.TrimSpace(jobName)
	if job == "" && sec != nil {
		job = sec.RotationPolicy.JobId
	}
	cron := strings.TrimSpace(cronExpr)
	if cron == "" {
		cron = "—"
	}
	body = fmt.Sprintf(
		"密钥「%s」将于 %s 按计划自动轮转（Cron：%s，Job：%s）。\n请确认 Agent 在线且能访问轮转 API；如需提前更换可「立即轮转」。",
		name, nextStr, cron, nz(job, "—"),
	)
	return title, body, actionHint
}

// BuildPendingStaleMessage pending 长时间未补值文案。
func BuildPendingStaleMessage(sec *Secret, staleDays int) (title, body string) {
	name := ""
	if sec != nil {
		name = sec.SecretName
	}
	title = fmt.Sprintf("密钥「%s」待补值已超过 %d 天", name, staleDays)
	body = fmt.Sprintf(
		"密钥「%s」仍为 pending（待补值）状态，已超过 %d 天。\n请尽快补全密文并启用，否则无法被 Job / 部署引用取用。",
		name, staleDays,
	)
	return title, body
}

// BuildRefTargetNotifyMessage 引用方收到的目标临期/逾期摘要（无明文）。
func BuildRefTargetNotifyMessage(consumer, target *Secret, state string) (title, body string) {
	cName, tName, tNS := "", "", ""
	if consumer != nil {
		cName = consumer.SecretName
	}
	if target != nil {
		tName = target.SecretName
		tNS = target.Namespace
	}
	stateLabel := "临期"
	if state == ExpiryStateOverdue {
		stateLabel = "已逾期"
		title = fmt.Sprintf("引用目标「%s」已过期", tName)
	} else {
		title = fmt.Sprintf("引用目标「%s」即将到期", tName)
	}
	exp := EffectiveExpiresAt(target)
	expStr := "—"
	if exp != nil {
		expStr = exp.Local().Format("2006-01-02 15:04")
	}
	body = fmt.Sprintf(
		"本空间引用密钥「%s」指向的目标（空间 %s / %s）状态：%s，有效到期 %s。\n本地引用不存密文；请联系目标空间负责人处理到期/轮转，或确认本引用是否仍需要。",
		cName, nz(tNS, "—"), tName, stateLabel, expStr,
	)
	return title, body
}

// NotifyPreview 「若现在提醒会说什么」投影。
type NotifyPreview struct {
	EventType   string   `json:"event_type" description:"预览事件类型"`
	Title       string   `json:"title" description:"标题"`
	Body        string   `json:"body" description:"正文"`
	ActionHint  string   `json:"action_hint" description:"行动指引"`
	ExpiryState string   `json:"expiry_state" description:"到期状态"`
	Channels    []string `json:"channels" description:"将使用的通道"`
	Recipients  []string `json:"recipients" description:"将通知的用户"`
	Note        string   `json:"note,omitempty" description:"补充说明"`
}

// BuildNotifyPreview 按当前策略渲染预览（不落库、不投递）。
func BuildNotifyPreview(sec *Secret, now time.Time, nextRun *time.Time, cronExpr, jobName string) *NotifyPreview {
	if sec == nil {
		return nil
	}
	lc := sec.LifecyclePolicy
	lc.Normalize()
	prev := &NotifyPreview{
		Channels:   append([]string{}, lc.Notify.Channels...),
		Recipients: ResolveNotifyRecipients(sec),
	}
	st := NormalizeStatus(sec.SecretStatus.Status)
	if st == STATUS_PENDING {
		days := EffectivePendingStaleDays(sec)
		title, body := BuildPendingStaleMessage(sec, days)
		prev.EventType = NotifyEventPendingStale
		prev.ExpiryState = ExpiryStateNone
		prev.Title = title
		prev.Body = body
		prev.ActionHint = ActionHintManualRequired
		prev.Note = "当前为 pending；扫描在超过滞留天数后投递。"
		return prev
	}
	state, _, _ := ComputeExpiryState(sec, now)
	prev.ExpiryState = state
	switch state {
	case ExpiryStateRemind:
		title, body, hint := BuildExpiryNotifyMessage(sec, state, nextRun, cronExpr, jobName)
		prev.EventType = NotifyEventExpiryRemind
		prev.Title, prev.Body, prev.ActionHint = title, body, hint
	case ExpiryStateOverdue:
		title, body, hint := BuildExpiryNotifyMessage(sec, state, nextRun, cronExpr, jobName)
		prev.EventType = NotifyEventExpiryOverdue
		prev.Title, prev.Body, prev.ActionHint = title, body, hint
		if !lc.Notify.OverdueEnabled {
			prev.Note = "已逾期，但 overdue_enabled=false，扫描不会投递逾期提醒。"
		}
	default:
		if ShouldNotifyRotationUpcoming(sec) && InUpcomingLeadWindow(now, nextRun, lc.Notify.UpcomingLeadHours) {
			title, body, hint := BuildRotationUpcomingMessage(sec, nextRun, cronExpr, jobName)
			prev.EventType = NotifyEventRotationUpcoming
			prev.Title, prev.Body, prev.ActionHint = title, body, hint
			prev.Note = "当前未进临期窗口，但已进入自动轮转预告窗口。"
		} else {
			// 展示「若进入临期」样例文案（强制按 remind 渲染）
			title, body, hint := BuildExpiryNotifyMessage(sec, ExpiryStateRemind, nextRun, cronExpr, jobName)
			prev.EventType = NotifyEventExpiryRemind
			prev.Title, prev.Body, prev.ActionHint = title, body, hint
			if state == ExpiryStateNone {
				prev.Note = "尚未配置到期；以下为进入临期时的文案样例（auto/manual 分支已按当前轮转配置）。"
			} else {
				prev.Note = "尚未进入临期窗口；以下为进入临期时的文案样例。"
			}
		}
	}
	if !lc.Notify.Enabled {
		if prev.Note != "" {
			prev.Note += " "
		}
		prev.Note += "notify.enabled=false：扫描临期/预告不会投递（轮转失败对 L3+ 仍可能强制通知）。"
	}
	if lc.Notify.NotifyRefConsumers {
		if prev.Note != "" {
			prev.Note += " "
		}
		prev.Note += "已开启「通知引用方」：目标临期/逾期时会向引用空间责任人发摘要。"
	}
	return prev
}

// ShouldNotifyRotationUpcoming 是否发送自动轮转预告。
func ShouldNotifyRotationUpcoming(sec *Secret) bool {
	if sec == nil || !HasAutomaticRotation(sec) {
		return false
	}
	lc := sec.LifecyclePolicy
	lc.Normalize()
	if !lc.Notify.Enabled {
		return false
	}
	if lc.Notify.NotifyRotationUpcoming == nil {
		return true
	}
	return *lc.Notify.NotifyRotationUpcoming
}

// EffectivePendingStaleDays pending 告警阈值；≤0 表示关闭。
func EffectivePendingStaleDays(sec *Secret) int {
	if sec == nil {
		return DefaultPendingStaleDays
	}
	n := sec.LifecyclePolicy.Notify.PendingStaleDays
	if n > 0 {
		return n
	}
	return 0
}

// BuildEscalationMessage 逾期升级给空间负责人的文案。
func BuildEscalationMessage(sec *Secret, overdueCount, threshold int) (title, body string) {
	name := ""
	ns := ""
	if sec != nil {
		name = sec.SecretName
		ns = sec.Namespace
	}
	title = fmt.Sprintf("【升级】密钥「%s」逾期未处理", name)
	body = fmt.Sprintf(
		"密钥「%s」（空间 %s）已连续投递逾期提醒 %d 次（阈值 %d）。\n负责人/维护人仍未完成轮转或更新。请空间负责人督促处理或「立即轮转」。",
		name, nz(ns, "—"), overdueCount, threshold,
	)
	return title, body
}

// EffectiveEscalateAfterOverdueCount 升级阈值；≤0 表示关闭（新建默认写入 3）。
func EffectiveEscalateAfterOverdueCount(sec *Secret) int {
	if sec != nil && sec.LifecyclePolicy.Notify.EscalateAfterOverdueCount > 0 {
		return sec.LifecyclePolicy.Notify.EscalateAfterOverdueCount
	}
	return 0
}

// InUpcomingLeadWindow now ∈ [nextRun-lead, nextRun)。
func InUpcomingLeadWindow(now time.Time, nextRun *time.Time, leadHours int) bool {
	if nextRun == nil {
		return false
	}
	if leadHours <= 0 {
		leadHours = DefaultUpcomingLeadHours
	}
	now = now.UTC()
	next := nextRun.UTC()
	if !now.Before(next) {
		return false
	}
	leadStart := next.Add(-time.Duration(leadHours) * time.Hour)
	return !now.Before(leadStart)
}

func nz(s, def string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return def
	}
	return s
}

// ResolveNotifyRecipients 解析去重后的用户名列表。
func ResolveNotifyRecipients(sec *Secret) []string {
	if sec == nil {
		return nil
	}
	lc := sec.LifecyclePolicy
	lc.Normalize()
	r := lc.Notify.Recipients
	out := make([]string, 0, 8)
	seen := map[string]struct{}{}
	add := func(u string) {
		u = strings.TrimSpace(u)
		if u == "" {
			return
		}
		key := strings.ToLower(u)
		if _, ok := seen[key]; ok {
			return
		}
		seen[key] = struct{}{}
		out = append(out, u)
	}
	if r.IncludeOwner {
		add(sec.OwnerUser)
	}
	if r.IncludeMaintainers {
		for _, m := range sec.MaintainerUsers {
			add(m)
		}
	}
	if r.IncludeCreateBy {
		add(sec.CreateBy)
	}
	for _, u := range r.ExtraUsers {
		add(u)
	}
	// 兜底：至少通知负责人或创建人
	if len(out) == 0 {
		add(sec.OwnerUser)
		add(sec.CreateBy)
	}
	return out
}

// ShouldNotifyRotationFailure 失败/空转通知：任何等级均不可关闭（设计 §5.2）。
func ShouldNotifyRotationFailure(sec *Secret) bool {
	return true
}

// ShouldNotifyRotationSuccess 是否通知成功。
func ShouldNotifyRotationSuccess(sec *Secret) bool {
	if sec == nil {
		return true
	}
	lc := sec.LifecyclePolicy
	lc.Normalize()
	if !lc.Notify.Enabled {
		// 关闭总开关时，成功可静默；失败仍走 ShouldNotifyRotationFailure
		return false
	}
	if lc.Notify.NotifyOnRotationSuccess == nil {
		return true
	}
	return *lc.Notify.NotifyOnRotationSuccess
}

// NormalizeOwnerUserList 清洗维护人列表。
func NormalizeOwnerUserList(users []string) []string {
	return uniqueTrimmed(users)
}
