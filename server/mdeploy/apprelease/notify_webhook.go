package apprelease

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/infraboard/mcube/v2/ioc/config/log"
)

// ExtraKeyNotifyWebhookURL 兼容旧 extras。
const ExtraKeyNotifyWebhookURL = "apprelease.notify_webhook_url"

// EnvNotifyWebhookURL 平台默认出站地址；空间策略优先。
const EnvNotifyWebhookURL = "APPRELEASE_NOTIFY_WEBHOOK_URL"

// NotifyWebhookURLFromExtras 读取空间通知 URL（兼容）。
func NotifyWebhookURLFromExtras(extras map[string]string) string {
	if extras == nil {
		return ""
	}
	return strings.TrimSpace(extras[ExtraKeyNotifyWebhookURL])
}

// ResolveNotifyWebhookURL 空间 URL → 平台 env；仅返回 http(s)。
func ResolveNotifyWebhookURL(spaceURL, envURL string) string {
	for _, raw := range []string{spaceURL, envURL} {
		u := strings.TrimSpace(raw)
		if u == "" {
			continue
		}
		if strings.HasPrefix(u, "https://") || strings.HasPrefix(u, "http://") {
			return u
		}
	}
	return ""
}

// LookupNotifyWebhookURL 加载空间策略并解析最终 URL。
func LookupNotifyWebhookURL(ctx context.Context, nsCode string) string {
	p := loadSpaceReleasePolicy(ctx, nsCode)
	spaceURL := strings.TrimSpace(p.NotifyWebhookURL)
	return ResolveNotifyWebhookURL(spaceURL, os.Getenv(EnvNotifyWebhookURL))
}

// NotifyReleaseWebhookAsync 异步推送；失败仅日志，不回传错误。
func NotifyReleaseWebhookAsync(rel *ApplicationRelease, typ, message, operator string, extra map[string]string) {
	if rel == nil || strings.TrimSpace(typ) == "" {
		return
	}
	// 拷贝字段，避免调用方后续改写 rel
	ns := strings.TrimSpace(rel.Namespace)
	id := strings.TrimSpace(rel.Id)
	name := firstNonEmptyLabel(rel.Name, rel.Id)
	status := string(rel.Status)
	stage := strings.TrimSpace(rel.CurrentStageKey)
	labels := map[string]string{}
	for k, v := range extra {
		if strings.TrimSpace(k) != "" && strings.TrimSpace(v) != "" {
			labels[k] = v
		}
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
		defer cancel()
		url := LookupNotifyWebhookURL(ctx, ns)
		if url == "" {
			return
		}
		postReleaseNotifyWebhook(ctx, url, releaseNotifyPayload{
			Event:                typ,
			ApplicationReleaseID: id,
			Name:                 name,
			Namespace:            ns,
			Status:               status,
			CurrentStageKey:      stage,
			Operator:             strings.TrimSpace(operator),
			Message:              strings.TrimSpace(message),
			Labels:               labels,
		})
	}()
}

type releaseNotifyPayload struct {
	Event                string
	ApplicationReleaseID string
	Name                 string
	Namespace            string
	Status               string
	CurrentStageKey      string
	Operator             string
	Message              string
	Labels               map[string]string
}

func postReleaseNotifyWebhook(ctx context.Context, url string, p releaseNotifyPayload) {
	text := p.Message
	if text == "" {
		text = p.Event
	}
	if p.ApplicationReleaseID != "" {
		label := p.Name
		if label == "" || label == p.ApplicationReleaseID {
			text = text + "\n发版单: " + p.ApplicationReleaseID
		} else {
			text = text + "\n发版单: " + label + " (" + p.ApplicationReleaseID + ")"
		}
	}
	if p.Namespace != "" {
		text = text + "\n空间: " + p.Namespace
	}
	if p.Status != "" {
		text = text + "\n状态: " + p.Status
	}
	if p.CurrentStageKey != "" {
		text = text + "\n阶段: " + p.CurrentStageKey
	}
	if p.Operator != "" {
		text = text + "\n操作人: " + p.Operator
	}

	body := map[string]any{
		"msg_type":               "text",
		"content":                map[string]string{"text": text},
		"event":                  p.Event,
		"application_release_id": p.ApplicationReleaseID,
		"name":                   p.Name,
		"namespace":              p.Namespace,
		"status":                 p.Status,
		"current_stage_key":      p.CurrentStageKey,
		"operator":               p.Operator,
		"message":                p.Message,
		"labels":                 p.Labels,
	}
	raw, err := json.Marshal(body)
	if err != nil {
		return
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(raw))
	if err != nil {
		return
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		log.L().Warn().Err(err).Str("url", MaskWebhookURL(url)).Msg("apprelease notify webhook failed")
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		log.L().Warn().Int("status", resp.StatusCode).Str("url", MaskWebhookURL(url)).Msg("apprelease notify webhook non-2xx")
	}
}

// MaskWebhookURL 日志脱敏：保留 scheme+host+前缀，隐藏 hook token。
func MaskWebhookURL(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	idx := strings.LastIndex(raw, "/")
	if idx < 0 || idx+1 >= len(raw) {
		return raw
	}
	tail := raw[idx+1:]
	if len(tail) <= 6 {
		return raw[:idx+1] + "****"
	}
	return raw[:idx+1] + tail[:4] + "****"
}
