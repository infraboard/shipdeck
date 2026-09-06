package trigger

import (
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"net/http"
	"strings"

	"github.com/infraboard/shipdeck/server/flow/pipeline"

	"github.com/infraboard/mcube/v2/exception"
)

// Webhook 鉴权请求头（共享密钥明文比对；任一匹配即可）。
var webhookSecretHeaderKeys = []string{
	"X-Gitlab-Token",
	"X-Trigger-Webhook-Secret",
	"X-Webhook-Secret",
}

// VerifyWebhookSecret 校验 Webhook 共享密钥。
// - expected 为空且 allowInsecure：放行（本地联调）
// - expected 非空：明文 Token 头 或 GitHub X-Hub-Signature-256（HMAC-SHA256(body)）任一通过
func VerifyWebhookSecret(expected string, headers http.Header, body []byte, allowInsecure bool) error {
	expected = strings.TrimSpace(expected)
	if expected == "" {
		if allowInsecure {
			return nil
		}
		return exception.NewUnauthorized("webhook secret not configured (set FLOW_TRIGGER_WEBHOOK_SECRET)")
	}
	if matchWebhookSecret(expected, webhookSecretFromHeaders(headers)) {
		return nil
	}
	if matchGitHubSignature(expected, headers.Get("X-Hub-Signature-256"), body) {
		return nil
	}
	return exception.NewUnauthorized("invalid webhook secret")
}

func webhookSecretFromHeaders(headers http.Header) string {
	if headers == nil {
		return ""
	}
	for _, key := range webhookSecretHeaderKeys {
		if v := strings.TrimSpace(headers.Get(key)); v != "" {
			return v
		}
	}
	return ""
}

func matchWebhookSecret(expected, got string) bool {
	expected = strings.TrimSpace(expected)
	got = strings.TrimSpace(got)
	if expected == "" || got == "" {
		return false
	}
	if len(expected) != len(got) {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(expected), []byte(got)) == 1
}

// matchGitHubSignature 校验 X-Hub-Signature-256: sha256=<hex>
func matchGitHubSignature(secret, header string, body []byte) bool {
	header = strings.TrimSpace(header)
	if secret == "" || header == "" {
		return false
	}
	const prefix = "sha256="
	if !strings.HasPrefix(strings.ToLower(header), prefix) {
		return false
	}
	gotHex := strings.TrimSpace(header[len(prefix):])
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write(body)
	want := hex.EncodeToString(mac.Sum(nil))
	if len(want) != len(gotHex) {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(strings.ToLower(want)), []byte(strings.ToLower(gotHex))) == 1
}

// PipelineTriggerSource 由 TriggerRecord.TriggerType 映射到流水线 TriggerSource。
func PipelineTriggerSource(triggerType TRIGGER_TYPE) pipeline.TRIGGER_SOURCE {
	switch triggerType {
	case TRIGGER_TYPE_MANUAL:
		return pipeline.TRIGGER_SOURCE_MANUAL
	case TRIGGER_TYPE_CRON:
		return pipeline.TRIGGER_SOURCE_CRON
	default:
		return pipeline.TRIGGER_SOURCE_WEBHOOK
	}
}
