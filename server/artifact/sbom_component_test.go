package artifact

import "testing"

func TestSBOMComponentsFromPluginMetrics(t *testing.T) {
	metrics := map[string]any{
		"component_count": float64(1),
		"components":      []any{map[string]any{"name": "openssl", "version": "3.0", "purl": "pkg:generic/openssl@3.0"}},
	}
	got, ok := SBOMComponentsFromPluginMetrics(metrics)
	if !ok || len(got) != 1 || got[0].Name != "openssl" || got[0].Version != "3.0" {
		t.Fatalf("unexpected plugin components: ok=%v got=%+v", ok, got)
	}
	if _, ok := SBOMComponentsFromPluginMetrics(map[string]any{"component_count": 0}); ok {
		t.Fatal("missing components key must be rejected")
	}
}
