package releasesession

import (
	"encoding/json"
	"fmt"
	"strings"
)

// ObservedRoutes 从**网关实际下发**的路由里解析出灰度自检所需的观测（纯函数）。
//
// 为什么要这一步：自检（`EvaluateGrayLink`）判的是"**现实**里路由/插件/标记长什么样"，
// 不是"平台以为自己下发了什么"。真实案例里两者不一致 ——
// 平台界面上白名单"已生效"，而 api 服务的入口路由上根本没有 admit 插件。
//
// 只取判定必需的字段，且用 map 解析而不是绑定 APISIX 客户端类型：
// 网关版本升级不该把自检一起弄坏。
func ObservedRoutes(rawRoutes []json.RawMessage) ([]GrayRoute, error) {
	out := make([]GrayRoute, 0, len(rawRoutes))
	for _, raw := range rawRoutes {
		var v map[string]any
		if err := json.Unmarshal(raw, &v); err != nil {
			return nil, fmt.Errorf("解析路由失败: %w", err)
		}
		// admin API 的响应有的包一层 value / node.value
		if inner, ok := v["value"].(map[string]any); ok {
			v = inner
		} else if node, ok := v["node"].(map[string]any); ok {
			if inner, ok := node["value"].(map[string]any); ok {
				v = inner
			}
		}

		id := strings.TrimSpace(str(v["id"]))
		if id == "" {
			id = strings.TrimSpace(str(v["key"]))
		}
		plugins, _ := v["plugins"].(map[string]any)
		_, hasAdmit := plugins[AdmitPluginName]
		tag := grayMatchTag(v["vars"])

		out = append(out, GrayRoute{
			Id:       id,
			Service:  routeService(v, id),
			HasAdmit: hasAdmit,
			IsGray:   tag != "" || strings.HasSuffix(id, "--gray"),
			MatchTag: tag,
		})
	}
	return out, nil
}

// AdmitPluginName 准入（白名单）插件名 —— 灰度分流的求值入口。
const AdmitPluginName = "shipdeck-admit"

// grayMatchTag 从路由的 vars 里取"按 release tag 匹配"的条件值。
//
// 平台的灰度路由形如：vars = [["http_x_release_tag","==","rs-…"]]。
// 取不到就返回空（表示这条路由不做标记分流）。
func grayMatchTag(vars any) string {
	list, ok := vars.([]any)
	if !ok {
		return ""
	}
	for _, item := range list {
		pair, ok := item.([]any)
		if !ok || len(pair) < 3 {
			continue
		}
		header := strings.ToLower(strings.TrimSpace(str(pair[0])))
		if header != "http_x_release_tag" {
			continue
		}
		return strings.TrimSpace(str(pair[2]))
	}
	return ""
}

// routeService 这条路由属于哪个服务。
//
// 平台的下发约定：路由 id 里带服务名（如 demo-shop-api-prod-serving / …-gray）。
// 取不到 id 时退化为按 host 推断，仍取不到就留空（自检会把它当作"无服务归属"而不误判）。
func routeService(v map[string]any, id string) string {
	if svc := strings.TrimSpace(str(v["service_name"])); svc != "" {
		return svc
	}
	base := strings.TrimSuffix(id, "--gray")
	base = strings.TrimSuffix(base, "-serving")
	base = strings.TrimSuffix(base, "-validate")
	return base
}

func str(v any) string {
	if s, ok := v.(string); ok {
		return s
	}
	return ""
}
