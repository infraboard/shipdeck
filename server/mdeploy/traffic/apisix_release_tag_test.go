package traffic

import (
	"testing"

	"github.com/infraboard/shipdeck/server/pkg/apisix"
)

func TestMergeReleaseTagHeaderPlugins(t *testing.T) {
	existing := map[string]any{
		"proxy-rewrite": map[string]any{
			"headers": map[string]any{
				"set": map[string]any{
					"x-trace-id": "abc",
				},
			},
		},
	}
	out := mergeReleaseTagHeaderPlugins(existing, "rs-test-1")
	pr := asStringAnyMap(out["proxy-rewrite"])
	headers := asStringAnyMap(pr["headers"])
	set := asStringAnyMap(headers["set"])
	if set["x-trace-id"] != "abc" {
		t.Fatalf("existing header lost: %v", set)
	}
	if set["x-release-tag"] != "rs-test-1" {
		t.Fatalf("release tag=%v", set["x-release-tag"])
	}

	cleared := mergeReleaseTagHeaderPlugins(out, "")
	if cleared == nil {
		return
	}
	pr2 := asStringAnyMap(cleared["proxy-rewrite"])
	set2 := asStringAnyMap(asStringAnyMap(pr2["headers"])["set"])
	if _, ok := set2["x-release-tag"]; ok {
		t.Fatalf("release tag should be removed: %v", set2)
	}
	if set2["x-trace-id"] != "abc" {
		t.Fatalf("other header should remain: %v", set2)
	}
}

func TestPatchRouteReleaseTagClearPlugin(t *testing.T) {
	patch := patchRouteReleaseTag(&apisix.Route{Plugins: map[string]any{
		"proxy-rewrite": map[string]any{
			"headers": map[string]any{
				"set": map[string]any{"x-release-tag": "old"},
			},
		},
	}}, "")
	plugins, ok := patch["plugins"].(map[string]any)
	if !ok {
		t.Fatalf("expected plugins wrap, got %v", patch)
	}
	if plugins["proxy-rewrite"] != nil {
		t.Fatalf("expected proxy-rewrite cleared, got %v", plugins)
	}
}
