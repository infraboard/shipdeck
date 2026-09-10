package provider_test

import (
	"testing"

	"github.com/infraboard/shipdeck/server/ai/provider"
)

func TestVendorPresetsIncludeDeepSeekV4(t *testing.T) {
	c := provider.BuildCatalog()
	var ds *provider.VendorPreset
	for i := range c.VendorPresets {
		if c.VendorPresets[i].ID == "deepseek" {
			ds = &c.VendorPresets[i]
			break
		}
	}
	if ds == nil {
		t.Fatal("missing deepseek preset")
	}
	if ds.DefaultModel != "deepseek-v4-flash" {
		t.Fatalf("default=%s", ds.DefaultModel)
	}
	if ds.DocsURL == "" {
		t.Fatal("docs_url required")
	}
	found := false
	for _, m := range ds.Models {
		if m != nil && m.Value == "deepseek-v4-flash" {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("expected deepseek-v4-flash in models")
	}
}
