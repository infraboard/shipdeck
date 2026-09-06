package secret

import (
	"strings"
	"time"

	"github.com/google/uuid"
)

// NotifyLedger 通知去重账本。
type NotifyLedger struct {
	Id            string    `json:"id" gorm:"column:id;primaryKey;type:varchar(64)"`
	SecretId      string    `json:"secret_id" gorm:"column:secret_id;type:varchar(64);uniqueIndex:idx_secret_notify_window,priority:1;index"`
	EventType     string    `json:"event_type" gorm:"column:event_type;type:varchar(64);uniqueIndex:idx_secret_notify_window,priority:2"`
	WindowKey     string    `json:"window_key" gorm:"column:window_key;type:varchar(128);uniqueIndex:idx_secret_notify_window,priority:3"`
	Title         string    `json:"title" gorm:"column:title;type:varchar(256)"`
	Body          string    `json:"body" gorm:"column:body;type:text"`
	ActionHint    string    `json:"action_hint" gorm:"column:action_hint;type:varchar(64)"`
	ChannelStatus string    `json:"channel_status" gorm:"column:channel_status;type:text"` // JSON
	SentAt        time.Time `json:"sent_at" gorm:"column:sent_at;index"`
}

func (NotifyLedger) TableName() string { return "mflow_secret_notify_ledger" }

func NewNotifyLedger(secretID, eventType, windowKey, title, body, actionHint string) *NotifyLedger {
	return &NotifyLedger{
		Id:         uuid.NewString(),
		SecretId:   secretID,
		EventType:  eventType,
		WindowKey:  windowKey,
		Title:      title,
		Body:       body,
		ActionHint: actionHint,
		SentAt:     time.Now().UTC(),
	}
}

// NotifyInbox 站内通知最小表。
type NotifyInbox struct {
	Id        string     `json:"id" gorm:"column:id;primaryKey;type:varchar(64)"`
	UserName  string     `json:"user_name" gorm:"column:user_name;type:varchar(128);index:idx_secret_inbox_user,priority:1"`
	SecretId  string     `json:"secret_id" gorm:"column:secret_id;type:varchar(64);index"`
	Namespace string     `json:"namespace" gorm:"column:namespace;type:varchar(100)"`
	EventType string     `json:"event_type" gorm:"column:event_type;type:varchar(64)"`
	Title     string     `json:"title" gorm:"column:title;type:varchar(256)"`
	Body      string     `json:"body" gorm:"column:body;type:text"`
	DetailURL string     `json:"detail_url" gorm:"column:detail_url;type:varchar(512)"`
	ReadAt    *time.Time `json:"read_at,omitempty" gorm:"column:read_at"`
	CreateAt  time.Time  `json:"create_at" gorm:"column:create_at;index:idx_secret_inbox_user,priority:2"`
}

func (NotifyInbox) TableName() string { return "mflow_secret_notify_inbox" }

func NewNotifyInbox(user, secretID, ns, eventType, title, body, detailURL string) *NotifyInbox {
	return &NotifyInbox{
		Id:        uuid.NewString(),
		UserName:  user,
		SecretId:  secretID,
		Namespace: ns,
		EventType: eventType,
		Title:     title,
		Body:      body,
		DetailURL: detailURL,
		CreateAt:  time.Now().UTC(),
	}
}

// LifecycleSummary Describe / 列表投影（非落库）。
type LifecycleSummary struct {
	EffectiveExpiresAt *time.Time `json:"effective_expires_at,omitempty" description:"有效到期时刻"`
	ExpiryState        string     `json:"expiry_state" description:"none|ok|remind|overdue"`
	DaysRemaining      *int       `json:"days_remaining,omitempty" description:"距到期天数（负数为逾期）"`
	NextRotationAt     *time.Time `json:"next_rotation_at,omitempty" description:"下次自动轮转时间"`
	NextRotationCron   string     `json:"next_rotation_cron,omitempty" description:"Cron 表达式"`
	ActionHint         string     `json:"action_hint,omitempty" description:"auto_rotation_scheduled|manual_required|none"`
	BannerTitle        string     `json:"banner_title,omitempty" description:"详情条标题"`
	BannerDesc         string     `json:"banner_desc,omitempty" description:"详情条说明"`
	NotifyPreview      *NotifyPreview `json:"notify_preview,omitempty" description:"若现在提醒的文案预览"`
}

// BuildLifecycleSummary 生成详情/列表用摘要。
func BuildLifecycleSummary(sec *Secret, now time.Time, nextRun *time.Time, cronExpr, jobName string) *LifecycleSummary {
	if sec == nil {
		return nil
	}
	state, days, _ := ComputeExpiryState(sec, now)
	sum := &LifecycleSummary{
		EffectiveExpiresAt: EffectiveExpiresAt(sec),
		ExpiryState:        state,
		DaysRemaining:      days,
		NextRotationAt:     nextRun,
		NextRotationCron:   strings.TrimSpace(cronExpr),
		NotifyPreview:      BuildNotifyPreview(sec, now, nextRun, cronExpr, jobName),
	}
	switch state {
	case ExpiryStateNone:
		if HasAutomaticRotation(sec) {
			sum.ActionHint = ActionHintAutoScheduled
			sum.BannerTitle = "未设置凭证到期"
			sum.BannerDesc = "已启用自动轮转；建议仍配置 expires_at 或 max_age_days，便于临期提醒。"
		} else {
			sum.ActionHint = ActionHintManualRequired
			sum.BannerTitle = "未设置凭证到期"
			sum.BannerDesc = "建议配置到期或改为自动轮转，以便临期提醒与合规。"
		}
	case ExpiryStateOK:
		sum.ActionHint = ActionHintNone
		sum.BannerTitle = "凭证有效期内"
		sum.BannerDesc = "尚未进入临期提醒窗口。"
	case ExpiryStateRemind, ExpiryStateOverdue:
		title, body, hint := BuildExpiryNotifyMessage(sec, state, nextRun, cronExpr, jobName)
		sum.ActionHint = hint
		sum.BannerTitle = title
		sum.BannerDesc = body
	}
	st := strings.TrimSpace(sec.RotationPolicy.LastRotationStatus)
	if st == RotationStatusFailed || st == RotationStatusIncomplete {
		sum.BannerTitle = "最近轮转异常"
		sum.BannerDesc = "状态：" + st + "；结果：" + nz(sec.RotationPolicy.LastRotationResult, "—") +
			"。请查看任务 " + nz(sec.RotationPolicy.LastRotationTaskId, "—") + "。"
	}
	return sum
}
