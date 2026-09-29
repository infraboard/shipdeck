package dye

// tagHeaderName 与 traffic.ReleaseTagHeaderName 一致。不从 traffic 引用，避免适配器回调本包时成环。
const tagHeaderName = "x-release-tag"

// RenderRoutePlugin 编译成入口路由上的 shipdeck-dye 配置。
// 不包含验签密钥。有这份配置时，不能再无条件 proxy-rewrite 盖同一个标记。
func RenderRoutePlugin(p Policy) (map[string]any, error) {
	p.Normalize()
	if p.TagHeader == "" {
		p.TagHeader = tagHeaderName
	}
	if err := p.Validate(); err != nil {
		return nil, err
	}
	rules := make([]any, 0, len(p.Rules))
	for _, rule := range p.Rules {
		rendered, err := renderRule(rule)
		if err != nil {
			return nil, err
		}
		rules = append(rules, rendered)
	}
	identity := map[string]any{"from": p.Identity.From}
	switch p.Identity.From {
	case IdentityBearerJWT:
		identity["claim"] = p.Identity.Claim
		if p.Identity.JWTSecret != "" {
			identity["jwt_secret"] = p.Identity.JWTSecret
		}
	case IdentityHeader:
		identity["header"] = p.Identity.Header
	}
	return map[string]any{
		PluginNameShipdeckDye: map[string]any{
			"tag_header": p.TagHeader,
			"tag_value":  p.TagValue,
			"combine":    p.Combine,
			"identity":   identity,
			"rules":      rules,
		},
	}, nil
}
