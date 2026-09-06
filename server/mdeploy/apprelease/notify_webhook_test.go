package apprelease

import (
	"strings"
	"testing"
)

func TestNotifyWebhookURLFromExtras(t *testing.T) {
	if got := NotifyWebhookURLFromExtras(nil); got != "" {
		t.Fatalf("nil extras: %q", got)
	}
	got := NotifyWebhookURLFromExtras(map[string]string{
		ExtraKeyNotifyWebhookURL: " https://hook.example/bot ",
	})
	if got != "https://hook.example/bot" {
		t.Fatalf("got %q", got)
	}
}

func TestResolveNotifyWebhookURL(t *testing.T) {
	if got := ResolveNotifyWebhookURL("https://space.example/h", "https://env.example/h"); got != "https://space.example/h" {
		t.Fatalf("space should win: %s", got)
	}
	if got := ResolveNotifyWebhookURL("", "https://env.example/h"); got != "https://env.example/h" {
		t.Fatalf("env fallback: %s", got)
	}
	if got := ResolveNotifyWebhookURL("ftp://bad", "https://env.example/h"); got != "https://env.example/h" {
		t.Fatalf("reject non-http space: %s", got)
	}
	if got := ResolveNotifyWebhookURL("not-a-url", "also-bad"); got != "" {
		t.Fatalf("both invalid: %q", got)
	}
	if got := ResolveNotifyWebhookURL("http://plain.example/h", ""); got != "http://plain.example/h" {
		t.Fatalf("http allowed: %s", got)
	}
}

func TestMaskWebhookURL(t *testing.T) {
	got := MaskWebhookURL("https://open.feishu.cn/open-apis/bot/v2/hook/abcdefghijk")
	if !strings.Contains(got, "abcd") || !strings.Contains(got, "****") {
		t.Fatalf("mask=%s", got)
	}
	if MaskWebhookURL("") != "" {
		t.Fatal("empty")
	}
}
