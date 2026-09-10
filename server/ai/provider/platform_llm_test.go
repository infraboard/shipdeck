package provider_test

import (
	"testing"

	"github.com/infraboard/shipdeck/server/ai/provider"
)

func TestLLMProviderToLLMConfig(t *testing.T) {
	p := &provider.LLMProvider{
		Enabled:  true,
		BaseURL:  "https://api.deepseek.com",
		Model:    "deepseek-chat",
		Fallback: "rules",
	}
	cfg := p.ToLLMConfig()
	if !cfg.Enabled || cfg.Model != "deepseek-chat" {
		t.Fatalf("%+v", cfg)
	}
}

func TestSpaceLLMResolvedMode(t *testing.T) {
	if (&provider.SpaceLLM{}).ResolvedMode() != provider.SpaceLLMModePlatformDefault {
		t.Fatal("empty")
	}
	on := true
	if (&provider.SpaceLLM{Enabled: &on}).ResolvedMode() != provider.SpaceLLMModeCustom {
		t.Fatal("legacy custom")
	}
	if (&provider.SpaceLLM{Mode: provider.SpaceLLMModeProviderRef, ProviderID: "prv_x"}).ResolvedMode() != provider.SpaceLLMModeProviderRef {
		t.Fatal("ref")
	}
}

func TestNormalizeSpaceLLMMode(t *testing.T) {
	if provider.NormalizeSpaceLLMMode("CUSTOM") != provider.SpaceLLMModeCustom {
		t.Fatal()
	}
	if provider.NormalizeSpaceLLMMode("nope") != "" {
		t.Fatal()
	}
}
