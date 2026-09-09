package impl

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/infraboard/shipdeck/server/ai/provider"
)

func TestComplete_OpenAICompatible(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/chat/completions" {
			t.Fatalf("path=%s", r.URL.Path)
		}
		auth := r.Header.Get("Authorization")
		if !strings.HasPrefix(auth, "Bearer test-key") {
			t.Fatalf("auth=%q", auth)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"model": "gpt-test",
			"choices": []map[string]any{
				{"message": map[string]string{"content": "## 解释\n- ok"}},
			},
		})
	}))
	defer srv.Close()

	p := &ProviderServiceImpl{
		EnableLLM:   true,
		BaseURL:     srv.URL,
		APIKey:      "test-key",
		Model:       "gpt-test",
		TimeoutSec:  5,
		MaxTokens:   256,
		Temperature: 0.2,
		Fallback:    provider.FallbackRules,
	}
	if err := p.Init(); err != nil {
		t.Fatal(err)
	}
	out, err := p.Complete(context.Background(), &provider.CompleteRequest{
		System: "sys",
		User:   "explain",
	})
	if err != nil {
		t.Fatal(err)
	}
	if out.Content == "" || out.Model != "gpt-test" {
		t.Fatalf("%+v", out)
	}
}

func TestComplete_HTTPError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadGateway)
		_, _ = io.WriteString(w, `{"error":"upstream"}`)
	}))
	defer srv.Close()

	p := &ProviderServiceImpl{
		EnableLLM:  true,
		BaseURL:    srv.URL + "/v1",
		APIKey:     "k",
		TimeoutSec: 5,
		Fallback:   provider.FallbackRules,
	}
	_ = p.Init()
	_, err := p.Complete(context.Background(), &provider.CompleteRequest{User: "x"})
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestFallbackMode(t *testing.T) {
	p := &ProviderServiceImpl{Fallback: "error"}
	if p.FallbackMode() != provider.FallbackError {
		t.Fatal(p.FallbackMode())
	}
	p.Fallback = ""
	if p.FallbackMode() != provider.FallbackRules {
		t.Fatal(p.FallbackMode())
	}
}

func TestDisabled(t *testing.T) {
	p := &ProviderServiceImpl{EnableLLM: false}
	_ = p.Init()
	_, err := p.Complete(context.Background(), &provider.CompleteRequest{User: "x"})
	if err != provider.ErrDisabled {
		t.Fatalf("%v", err)
	}
}
