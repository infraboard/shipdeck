package trigger

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"testing"
)

func TestVerifyWebhookSecret_Configured(t *testing.T) {
	h := http.Header{}
	h.Set("X-Gitlab-Token", "s3cret")
	if err := VerifyWebhookSecret("s3cret", h, nil, false); err != nil {
		t.Fatal(err)
	}
	h.Set("X-Gitlab-Token", "wrong")
	if err := VerifyWebhookSecret("s3cret", h, nil, false); err == nil {
		t.Fatal("expected unauthorized")
	}
}

func TestVerifyWebhookSecret_CustomHeader(t *testing.T) {
	h := http.Header{}
	h.Set("X-Trigger-Webhook-Secret", "tok")
	if err := VerifyWebhookSecret("tok", h, nil, false); err != nil {
		t.Fatal(err)
	}
}

func TestVerifyWebhookSecret_Empty(t *testing.T) {
	if err := VerifyWebhookSecret("", nil, nil, true); err != nil {
		t.Fatal(err)
	}
	if err := VerifyWebhookSecret("", nil, nil, false); err == nil {
		t.Fatal("expected unauthorized")
	}
}

func TestVerifyWebhookSecret_GitHubHMAC(t *testing.T) {
	body := []byte(`{"zen":"octocat"}`)
	secret := "github-secret"
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write(body)
	sig := "sha256=" + hex.EncodeToString(mac.Sum(nil))
	h := http.Header{}
	h.Set("X-Hub-Signature-256", sig)
	if err := VerifyWebhookSecret(secret, h, body, false); err != nil {
		t.Fatal(err)
	}
	h.Set("X-Hub-Signature-256", "sha256=deadbeef")
	if err := VerifyWebhookSecret(secret, h, body, false); err == nil {
		t.Fatal("expected unauthorized")
	}
}
