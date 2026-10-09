package traffic

import (
	"strings"

	"github.com/infraboard/shipdeck/server/mdeploy/traffic/dye"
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
	return patchRouteReleaseTagWithDye(existing, tag, nil)
}

// patchRouteReleaseTagWithDye 在 dyeInner 非空时改由 shipdeck-dye 盖标，并清掉无条件的 proxy-rewrite 盖标。
// dyeInner 为空时恢复无条件盖标，并删掉已经下发的 shipdeck-dye。
func patchRouteReleaseTagWithDye(existing *apisix.Route, tag string, dyeInner map[string]any) map[string]any {
	var base map[string]any
	hadRewrite := false
	hadDye := false
	if existing != nil {
		base = existing.Plugins
		if existing.Plugins != nil {
			_, hadRewrite = existing.Plugins[proxyRewritePlugin]
			_, hadDye = existing.Plugins[dye.PluginNameShipdeckDye]
		}
	}
	if dyeInner != nil {
		plugins := mergeReleaseTagHeaderPlugins(base, "")
		if plugins == nil {
			plugins = map[string]any{}
		}
		if hadRewrite {
			if _, ok := plugins[proxyRewritePlugin]; !ok {
				plugins[proxyRewritePlugin] = nil
			}
		}
		plugins[dye.PluginNameShipdeckDye] = dyeInner
		return map[string]any{"plugins": plugins}
	}
	plugins := mergeReleaseTagHeaderPlugins(base, tag)
	if hadDye {
		if plugins == nil {
			plugins = map[string]any{}
		}
		plugins[dye.PluginNameShipdeckDye] = nil
	}
	if plugins == nil {
		if !hadRewrite && !hadDye {
			// 本来就没有任何插件 ⇒ **不该发 plugins patch** ✗。
			// 真实踩到（`APISIX_K8S_MIGRATION.md` §4.10 / A40 收敛 `devops-server-prod-validate` ✗）：
			// 对一条**没有** proxy-rewrite 的路由 PATCH `plugins.proxy-rewrite=null`，
			// APISIX 直接 400 `invalid plugin conf "userdata: NULL" for plugin [proxy-rewrite]` ✗
			// ⇒ 预发路由整条更新失败（上游已改、路由没改 ⇒ 账本与数据面**半对齐** ✗）。
			return map[string]any{}
		}
		// APISIX Admin PATCH：用 plugins.proxy-rewrite=null 删除已存在的插件；勿把 null 放在顶层。
		return map[string]any{
			"plugins": map[string]any{
				proxyRewritePlugin: nil,
			},
		}
	}
	return map[string]any{"plugins": plugins}
}
