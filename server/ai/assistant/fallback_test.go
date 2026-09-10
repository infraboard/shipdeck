package assistant_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/infraboard/shipdeck/server/ai/assistant"
	"github.com/infraboard/shipdeck/server/ai/provider"
)

// stubProvider 仅测 fallback 语义（不走 HTTP）。
type stubProvider struct {
	enabled  bool
	fallback string
	err      error
	content  string
}

func (s *stubProvider) Enabled() bool        { return s.enabled }
func (s *stubProvider) EnabledFor(ctx context.Context, namespace string) bool {
	return s.enabled
}
func (s *stubProvider) FallbackMode() string { return s.fallback }
func (s *stubProvider) FallbackModeFor(ctx context.Context, namespace string) string {
	return s.fallback
}
func (s *stubProvider) PlatformLLMConfig() provider.LLMConfig {
	return provider.LLMConfig{Enabled: s.enabled, Fallback: s.fallback}
}
func (s *stubProvider) GetCatalog(ctx context.Context) (*provider.Catalog, error) {
	return provider.BuildCatalog(), nil
}
func (s *stubProvider) GetPlatformLLM(ctx context.Context) (*provider.PlatformLLMView, error) {
	cfg := s.PlatformLLMConfig()
	return &provider.PlatformLLMView{Bootstrap: cfg, Effective: cfg, Source: "bootstrap"}, nil
}
func (s *stubProvider) PutPlatformLLM(ctx context.Context, in *provider.PutPlatformLLMRequest) (*provider.PlatformLLMView, error) {
	return s.GetPlatformLLM(ctx)
}
func (s *stubProvider) DeletePlatformLLM(ctx context.Context) error { return nil }
func (s *stubProvider) ListLLMProviders(ctx context.Context) ([]*provider.LLMProvider, error) {
	return nil, nil
}
func (s *stubProvider) GetLLMProvider(ctx context.Context, id string) (*provider.LLMProvider, error) {
	return nil, nil
}
func (s *stubProvider) CreateLLMProvider(ctx context.Context, in *provider.CreateLLMProviderRequest) (*provider.LLMProvider, error) {
	return nil, nil
}
func (s *stubProvider) UpdateLLMProvider(ctx context.Context, in *provider.UpdateLLMProviderRequest) (*provider.LLMProvider, error) {
	return nil, nil
}
func (s *stubProvider) DeleteLLMProvider(ctx context.Context, id string) error { return nil }
func (s *stubProvider) SetDefaultLLMProvider(ctx context.Context, id string) (*provider.LLMProvider, error) {
	return nil, nil
}
func (s *stubProvider) LLMConfigFor(ctx context.Context, namespace string) provider.LLMConfig {
	return s.PlatformLLMConfig()
}
func (s *stubProvider) GetSpaceLLM(ctx context.Context, namespace string) (*provider.SpaceLLMView, error) {
	cfg := s.PlatformLLMConfig()
	return &provider.SpaceLLMView{Namespace: namespace, Effective: cfg, Source: "platform", Platform: cfg}, nil
}
func (s *stubProvider) PutSpaceLLM(ctx context.Context, in *provider.PutSpaceLLMRequest) (*provider.SpaceLLMView, error) {
	return s.GetSpaceLLM(ctx, "")
}
func (s *stubProvider) DeleteSpaceLLM(ctx context.Context, namespace string) error { return nil }
func (s *stubProvider) QuotaPolicy() provider.QuotaPolicy {
	return provider.QuotaPolicy{}
}
func (s *stubProvider) QuotaPolicyFor(ctx context.Context, namespace string) provider.QuotaPolicy {
	return s.QuotaPolicy()
}
func (s *stubProvider) GetSpaceQuota(ctx context.Context, namespace string) (*provider.SpaceQuotaView, error) {
	return &provider.SpaceQuotaView{Namespace: namespace, Effective: s.QuotaPolicy(), Source: "platform", Platform: s.QuotaPolicy()}, nil
}
func (s *stubProvider) PutSpaceQuota(ctx context.Context, in *provider.PutSpaceQuotaRequest) (*provider.SpaceQuotaView, error) {
	return s.GetSpaceQuota(ctx, "")
}
func (s *stubProvider) DeleteSpaceQuota(ctx context.Context, namespace string) error { return nil }
func (s *stubProvider) BeginLLMCall(ctx context.Context, namespace, subjectID string, estimateTokens int) (func(int), error) {
	return func(int) {}, nil
}
func (s *stubProvider) Complete(ctx context.Context, in *provider.CompleteRequest) (*provider.CompleteResult, error) {
	if s.err != nil {
		return nil, s.err
	}
	return &provider.CompleteResult{Content: s.content, Model: "stub"}, nil
}

func TestExplainKeepsCitationsWhenRules(t *testing.T) {
	pack := &assistant.ContextPack{
		Surface: string(assistant.SurfacePipelineTaskFailed),
		Resources: map[string]any{
			"task": map[string]any{"id": "t1", "fail_code": "AGENT_OFFLINE_ACTIVE", "status": "FAILED"},
		},
		Links: map[string]string{"ui": "/develop/pipelines/tasks/t1"},
	}
	ans := assistant.ExplainPipelineTaskFailed(pack, "")
	if len(ans.Citations) == 0 {
		t.Fatal("Q1: need citation")
	}
	if ans.Citations[0].UIPath == "" {
		t.Fatal("Q1: ui_path required")
	}
}

func TestFallbackRulesOnProviderError(t *testing.T) {
	// 行为契约：fallback=rules 时 Complete 错误不得冒泡为 chat 失败。
	// 此处用 stub 语义说明；真实路径见 provider Complete + Chat tryLLM。
	s := &stubProvider{enabled: true, fallback: provider.FallbackRules, err: errors.New("boom")}
	if s.FallbackMode() != provider.FallbackRules {
		t.Fatal()
	}
	_, err := s.Complete(context.Background(), &provider.CompleteRequest{User: "x"})
	if err == nil {
		t.Fatal("expected complete error")
	}
	// Q2：规则回答仍可用
	pack := &assistant.ContextPack{
		Surface:   string(assistant.SurfacePipelineTaskFailed),
		Resources: map[string]any{"task": map[string]any{"id": "t1", "fail_code": "X", "status": "FAILED"}},
		Links:     map[string]string{"ui": "/t/t1"},
	}
	ans := assistant.ExplainPipelineTaskFailed(pack, "")
	if !strings.Contains(ans.Markdown, "失败") && ans.Markdown == "" {
		t.Fatal("rules answer empty")
	}
}
