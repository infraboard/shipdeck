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

// 真实踩到（A40 收敛 `devops-server-prod-validate` ✗）：对一条**没有** proxy-rewrite 的路由
// PATCH `plugins.proxy-rewrite=null` 会被 APISIX 400 拒（invalid plugin conf "userdata: NULL" ✗）
// ⇒ 无插件可清时**不该发 plugins patch** ✓。
func TestPatchRouteReleaseTagNoPluginsNoPatch(t *testing.T) {
	if patch := patchRouteReleaseTag(&apisix.Route{}, ""); len(patch) != 0 {
		t.Fatalf("expected empty patch, got %v", patch)
	}
	if patch := patchRouteReleaseTag(nil, ""); len(patch) != 0 {
		t.Fatalf("expected empty patch for nil route, got %v", patch)
	}
}

func TestPatchRouteReleaseTagUsesDyeInsteadOfRewrite(t *testing.T) {
	existing := &apisix.Route{Plugins: map[string]any{
		"proxy-rewrite": map[string]any{
			"headers": map[string]any{
				"set": map[string]any{
					"x-release-tag": "old",
					"x-trace-id":    "abc",
				},
			},
		},
	}}
	patch := patchRouteReleaseTagWithDye(existing, "rs-new", map[string]any{
		"tag_header": "x-release-tag",
		"tag_value":  "rs-new",
	})
	plugins, _ := patch["plugins"].(map[string]any)
	pr := asStringAnyMap(plugins["proxy-rewrite"])
	set := asStringAnyMap(asStringAnyMap(pr["headers"])["set"])
	if _, ok := set["x-release-tag"]; ok {
		t.Fatalf("unconditional stamp should be removed: %v", set)
	}
	if set["x-trace-id"] != "abc" {
		t.Fatalf("other header lost: %v", set)
	}
	dyePlugin := asStringAnyMap(plugins["shipdeck-dye"])
	if dyePlugin["tag_value"] != "rs-new" {
		t.Fatalf("dye plugin %#v", plugins["shipdeck-dye"])
	}

	cleared := patchRouteReleaseTagWithDye(&apisix.Route{Plugins: plugins}, "", nil)
	clearedPlugins, _ := cleared["plugins"].(map[string]any)
	if _, ok := clearedPlugins["shipdeck-dye"]; !ok || clearedPlugins["shipdeck-dye"] != nil {
		t.Fatalf("dye plugin should be cleared: %#v", clearedPlugins["shipdeck-dye"])
	}
}
