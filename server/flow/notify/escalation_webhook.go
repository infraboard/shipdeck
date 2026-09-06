package notify

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/infraboard/shipdeck/server/flow/pipeline"

	"github.com/infraboard/mcube/v2/ioc/config/log"
)

// FLOW_ESCALATION_WEBHOOK_URL 平台默认；流水线 NotifyWebhookURL 优先。
const envEscalationWebhook = "FLOW_ESCALATION_WEBHOOK_URL"

func init() {
	pipeline.AfterParkedEscalation = postEscalationWebhook
}

func resolveEscalationWebhookURL(ev pipeline.ParkedEscalationEvent) string {
	if u := strings.TrimSpace(ev.NotifyWebhookURL); u != "" {
		return u
	}
	return strings.TrimSpace(os.Getenv(envEscalationWebhook))
}

func postEscalationWebhook(ctx context.Context, ev pipeline.ParkedEscalationEvent) {
	url := resolveEscalationWebhookURL(ev)
	if url == "" {
		return
	}
	text := ev.Message
	if text == "" {
		text = "pipeline parked escalation"
	}
	if ev.PipelineTaskID != "" {
		text = text + "\n流水线: " + ev.PipelineTaskID
	}
	if ev.TaskName != "" || ev.TaskID != "" {
		text = text + "\n步骤: " + ev.TaskName + " (" + ev.TaskID + ")"
	}
	if ev.Progress != "" {
		text = text + "\n进度: " + ev.Progress
	}

	body := map[string]any{
		"msg_type":         "text",
		"content":          map[string]string{"text": text},
		"event":            "parked_escalation",
		"kind":             ev.Kind,
		"pipeline_task_id": ev.PipelineTaskID,
		"task_id":          ev.TaskID,
		"task_name":        ev.TaskName,
		"namespace":        ev.Namespace,
		"elapsed_sec":      ev.ElapsedSec,
		"limit_sec":        ev.LimitSec,
		"remaining_sec":    ev.RemainingSec,
		"progress":         ev.Progress,
		"message":          ev.Message,
	}
	raw, err := json.Marshal(body)
	if err != nil {
		return
	}
	reqCtx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(reqCtx, http.MethodPost, url, bytes.NewReader(raw))
	if err != nil {
		return
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		log.L().Warn().Err(err).Str("url", maskWebhookURL(url)).Msg("escalation webhook failed")
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		log.L().Warn().Int("status", resp.StatusCode).Str("url", maskWebhookURL(url)).Msg("escalation webhook non-2xx")
	}
}

// maskWebhookURL 日志脱敏：保留 scheme+host+前缀，隐藏 hook token。
func maskWebhookURL(raw string) string {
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
