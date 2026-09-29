package dye

import (
	"strings"

	"github.com/infraboard/mcube/v2/exception"
)

const (
	PluginNameShipdeckDye = "shipdeck-dye"
	ModeNone              = "none"
	ModeAll               = "all"
	ModeMatch             = "match"
	CombineAny            = "any"
	CombineAll            = "all"
	IdentityBearerJWT     = "bearer_jwt"
	IdentityHeader        = "header"
	RuleUserID            = "user_id"
	// legacyUserWhitelist 是 user_id 落地前的规则类型，读入时迁到 user_id。
	legacyUserWhitelist = "user_whitelist"
	DefaultClaim        = "sub"
	DefaultUIDHeader    = "X-Gray-Uid"
	MaxWhitelist        = 200
	MaxRules            = 3
)

// Policy 是一次全链路入口的染色计划。mode 决定要不要盖 x-release-tag；未选择（空 mode）不等于全量盖标。
type Policy struct {
	Mode      string   `json:"mode,omitempty"`
	Combine   string   `json:"combine,omitempty"`
	Identity  Identity `json:"identity,omitempty"`
	Rules     []Rule   `json:"rules,omitempty"`
	TagHeader string   `json:"tag_header,omitempty"`
	TagValue  string   `json:"tag_value,omitempty"`
}

// Identity 只负责「这个请求是谁」。
// JWTSecret 只在保存和下发网关时使用，接口返回前要抹掉，并改用 JWTSecretSet 表示已配置。
type Identity struct {
	From         string `json:"from"`
	Claim        string `json:"claim,omitempty"`
	Header       string `json:"header,omitempty"`
	JWTSecret    string `json:"jwt_secret,omitempty"`
	JWTSecretSet bool   `json:"jwt_secret_set,omitempty"`
}

// Rule 是一条准入插件配置。type 决定走哪个注册实现。
type Rule struct {
	Type   string         `json:"type"`
	Config map[string]any `json:"config,omitempty"`
}

// ResolvedMode 看这份计划选了哪种模式。旧数据只有用户白名单、没有 mode 时，视为 match。
func (p *Policy) ResolvedMode() string {
	if p == nil {
		return ""
	}
	mode := strings.ToLower(strings.TrimSpace(p.Mode))
	if mode == "" && len(p.Rules) > 0 {
		return ModeMatch
	}
	return mode
}

func (p *Policy) Normalize() {
	if p == nil {
		return
	}
	if len(p.Rules) > 0 {
		cloned := make([]Rule, len(p.Rules))
		copy(cloned, p.Rules)
		p.Rules = cloned
	}
	p.Mode = p.ResolvedMode()
	p.Combine = strings.ToLower(strings.TrimSpace(p.Combine))
	if p.Combine == "" {
		p.Combine = CombineAny
	}
	p.TagHeader = strings.TrimSpace(p.TagHeader)
	p.TagValue = strings.TrimSpace(p.TagValue)
	for i := range p.Rules {
		p.Rules[i].Type = strings.TrimSpace(p.Rules[i].Type)
		if p.Rules[i].Type == legacyUserWhitelist {
			p.Rules[i].Type = RuleUserID
		}
	}
	if p.Mode == ModeNone || p.Mode == ModeAll || !p.NeedsIdentity() {
		p.Identity = Identity{}
		if p.Mode == ModeNone || p.Mode == ModeAll {
			p.Rules = nil
		}
		return
	}
	p.Identity.From = strings.ToLower(strings.TrimSpace(p.Identity.From))
	if p.Identity.From == "" {
		p.Identity.From = IdentityBearerJWT
	}
	p.Identity.Claim = strings.TrimSpace(p.Identity.Claim)
	p.Identity.Header = strings.TrimSpace(p.Identity.Header)
	p.Identity.JWTSecret = strings.TrimSpace(p.Identity.JWTSecret)
	switch p.Identity.From {
	case IdentityBearerJWT:
		if p.Identity.Claim == "" {
			p.Identity.Claim = DefaultClaim
		}
		p.Identity.Header = ""
		if p.Identity.JWTSecret != "" {
			p.Identity.JWTSecretSet = true
		}
	case IdentityHeader:
		if p.Identity.Header == "" {
			p.Identity.Header = DefaultUIDHeader
		}
		p.Identity.Claim = ""
		p.Identity.JWTSecret = ""
		p.Identity.JWTSecretSet = false
	}
}

// NeedsIdentity 为真时才解析用户。IP、User-Agent、普通请求头不需要。
func (p *Policy) NeedsIdentity() bool {
	if p == nil || p.ResolvedMode() != ModeMatch {
		return false
	}
	for _, rule := range p.Rules {
		switch strings.TrimSpace(rule.Type) {
		case RuleUserID, legacyUserWhitelist, "account", "percent":
			return true
		}
	}
	return false
}

func (p *Policy) ValidateAdmit() error {
	if p == nil {
		return exception.NewBadRequest("还没有选择染色策略")
	}
	switch p.Mode {
	case ModeNone, ModeAll:
		return nil
	case ModeMatch:
	default:
		return exception.NewBadRequest("还没有选择染色策略")
	}
	if p.Combine != CombineAny && p.Combine != CombineAll {
		return exception.NewBadRequest("条件组合只能是任一满足或全部满足")
	}
	if len(p.Rules) == 0 {
		return exception.NewBadRequest("至少要有一条染色条件")
	}
	if len(p.Rules) > MaxRules {
		return exception.NewBadRequest("染色条件最多 3 条")
	}
	if p.NeedsIdentity() {
		switch p.Identity.From {
		case IdentityBearerJWT:
			if p.Identity.Claim == "" {
				return exception.NewBadRequest("请填写 JWT claim")
			}
		case IdentityHeader:
			if p.Identity.Header == "" {
				return exception.NewBadRequest("请填写请求头名")
			}
		default:
			return exception.NewBadRequest("身份来源只能是登录 token 或请求头")
		}
	}
	for i, rule := range p.Rules {
		if err := validateRule(rule); err != nil {
			return exception.NewBadRequest("规则 %d：%s", i+1, err.Error())
		}
	}
	return nil
}

func (p *Policy) Validate() error {
	if err := p.ValidateAdmit(); err != nil {
		return err
	}
	if p.Mode != ModeMatch {
		return exception.NewBadRequest("只有按条件匹配才下发染色插件")
	}
	if strings.TrimSpace(p.TagValue) == "" {
		return exception.NewBadRequest("tag value is required")
	}
	return nil
}

// Executable 是下发前的检查。token 模式没有验签密钥时拒绝下发，避免退回成给所有请求盖标。
func (p *Policy) Executable() error {
	if p == nil {
		return exception.NewBadRequest("还没有选择染色策略")
	}
	switch p.Mode {
	case ModeNone, ModeAll:
		return nil
	case ModeMatch:
		if err := p.Validate(); err != nil {
			return err
		}
		if p.NeedsIdentity() && p.Identity.From == IdentityBearerJWT && p.Identity.JWTSecret == "" {
			return exception.NewBadRequest("用户 Id 按 token 校验，还没有验签密钥")
		}
		return nil
	default:
		return exception.NewBadRequest("还没有选择染色策略")
	}
}

// Redacted 给接口返回用，不带验签密钥。
func (p *Policy) Redacted() *Policy {
	if p == nil {
		return nil
	}
	cp := *p
	cp.Identity.JWTSecret = ""
	if strings.TrimSpace(p.Identity.JWTSecret) != "" {
		cp.Identity.JWTSecretSet = true
	}
	return &cp
}

// RetainJWTSecret 更新策略时，请求没带新密钥就沿用原来的。
func RetainJWTSecret(prev, next *Policy) {
	if prev == nil || next == nil {
		return
	}
	if strings.TrimSpace(next.Identity.JWTSecret) != "" {
		return
	}
	next.Identity.JWTSecret = prev.Identity.JWTSecret
	if next.Identity.JWTSecret != "" {
		next.Identity.JWTSecretSet = true
	}
}
