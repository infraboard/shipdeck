package pipeline

import (
	"context"
	"strings"
)

// ParkedEscalationEvent 等待中 / 待审核接近超时时的告警事件（供飞书等通道注册）。
type ParkedEscalationEvent struct {
	PipelineTaskID   string
	TaskID           string
	TaskName         string
	Namespace        string
	Kind             string // waiting | audit | pipeline
	ElapsedSec       int
	LimitSec         int
	RemainingSec     int
	Progress         string
	Message          string
	NotifyWebhookURL string // 流水线快照优先；空则由 notify 包回退 env
}

// AfterParkedEscalation 超时前告警钩子；未注册时仅写任务日志 + extras（平台内可见）。
var AfterParkedEscalation func(ctx context.Context, ev ParkedEscalationEvent)

// EffectiveNotifyWebhookURL 驻留告警推送地址：NotifyWebhookURL → 兼容 LarkNotifyGroupId(http) → 空。
func (p *PipelineTask) EffectiveNotifyWebhookURL() string {
	if p == nil {
		return ""
	}
	if u := strings.TrimSpace(p.NotifyWebhookURL); u != "" {
		return u
	}
	legacy := strings.TrimSpace(p.LarkNotifyGroupId)
	if strings.HasPrefix(legacy, "https://") || strings.HasPrefix(legacy, "http://") {
		return legacy
	}
	return ""
}
