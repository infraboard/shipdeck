package notify

import (
	"strings"
	"testing"

	"github.com/infraboard/shipdeck/server/flow/pipeline"
)

func TestMaskWebhookURL(t *testing.T) {
	got := maskWebhookURL("https://open.feishu.cn/open-apis/bot/v2/hook/abcdefghijk")
	if !strings.Contains(got, "abcd") || !strings.Contains(got, "****") {
		t.Fatalf("mask=%s", got)
	}
}

func TestResolveEscalationWebhookURL(t *testing.T) {
	t.Setenv(envEscalationWebhook, "https://env.example/hook")
	got := resolveEscalationWebhookURL(pipeline.ParkedEscalationEvent{
		NotifyWebhookURL: "https://pipe.example/hook",
	})
	if got != "https://pipe.example/hook" {
		t.Fatalf("pipeline should win: %s", got)
	}
	got = resolveEscalationWebhookURL(pipeline.ParkedEscalationEvent{})
	if got != "https://env.example/hook" {
		t.Fatalf("env fallback: %s", got)
	}
}
