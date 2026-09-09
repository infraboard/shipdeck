package provider

import "testing"

func TestMergeLLMConfig(t *testing.T) {
	plat := LLMConfig{Enabled: false, BaseURL: "https://plat/v1", Model: "gpt-4o-mini", Fallback: FallbackRules}
	en := true
	url := "https://space.internal/v1"
	model := "qwen-plus"
	ov := &SpaceLLM{Enabled: &en, BaseURL: &url, Model: &model}
	got := MergeLLMConfig(plat, ov)
	if !got.Enabled || got.BaseURL != url || got.Model != model || got.Fallback != FallbackRules {
		t.Fatalf("%+v", got)
	}
	off := false
	ov2 := &SpaceLLM{Enabled: &off}
	got2 := MergeLLMConfig(plat, ov2)
	if got2.Enabled || got2.BaseURL != plat.BaseURL {
		t.Fatalf("enabled-only override: %+v", got2)
	}
}
