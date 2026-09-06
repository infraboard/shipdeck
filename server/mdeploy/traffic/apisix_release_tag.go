package traffic

import (
	"strings"

	"github.com/infraboard/shipdeck/server/pkg/apisix"
)

const proxyRewritePlugin = "proxy-rewrite"

// ReleaseTagHeaderName APISIX proxy-rewrite 注入的 HTTP 染色头，与 discovery.HeaderReleaseTag 一致。
const ReleaseTagHeaderName = "x-release-tag"

func mergeReleaseTagHeaderPlugins(existing map[string]any, tag string) map[string]any {
	tag = strings.TrimSpace(tag)
	header := ReleaseTagHeaderName
	out := clonePluginsMap(existing)
	pr := asStringAnyMap(out[proxyRewritePlugin])
	headers := asStringAnyMap(pr["headers"])
	set := asStringAnyMap(headers["set"])
	if tag == "" {
		delete(set, header)
	} else {
		set[header] = tag
	}
	if len(set) == 0 {
		delete(headers, "set")
	} else {
		headers["set"] = set
	}
	if len(headers) == 0 {
		delete(pr, "headers")
	} else {
		pr["headers"] = headers
	}
	if len(pr) == 0 {
		delete(out, proxyRewritePlugin)
	} else {
		out[proxyRewritePlugin] = pr
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func releaseTagFromRoutePlugins(plugins map[string]any) string {
	pr := asStringAnyMap(plugins[proxyRewritePlugin])
	headers := asStringAnyMap(pr["headers"])
	set := asStringAnyMap(headers["set"])
	v, _ := set[ReleaseTagHeaderName].(string)
	return strings.TrimSpace(v)
}

func clonePluginsMap(in map[string]any) map[string]any {
	if len(in) == 0 {
		return map[string]any{}
	}
	out := make(map[string]any, len(in))
	for k, v := range in {
		out[k] = v
	}
	return out
}

func asStringAnyMap(v any) map[string]any {
	if m, ok := v.(map[string]any); ok && m != nil {
		return m
	}
	return map[string]any{}
}

func patchRouteReleaseTag(existing *apisix.Route, tag string) map[string]any {
	plugins := mergeReleaseTagHeaderPlugins(nil, tag)
	if existing != nil {
		plugins = mergeReleaseTagHeaderPlugins(existing.Plugins, tag)
	}
	if plugins == nil {
		// APISIX Admin PATCH：用 plugins.proxy-rewrite=null 删除插件；勿把 null 放在顶层。
		return map[string]any{
			"plugins": map[string]any{
				proxyRewritePlugin: nil,
			},
		}
	}
	return map[string]any{"plugins": plugins}
}
