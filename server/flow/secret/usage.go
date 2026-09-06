package secret

import (
	"fmt"
	"strings"
)

// SecretUsageView 凭证引用/授权态势（不含明文）。
type SecretUsageView struct {
	SecretId              string       `json:"secret_id" description:"Secret Id"`
	SecretName            string       `json:"secret_name" description:"Secret 名称"`
	Domain                DOMAIN       `json:"domain" description:"产品域"`
	OwnerServiceAccountId uint64       `json:"owner_service_account_id,omitempty" description:"归属 Service Account Id"`
	AccessMode            ACCESS_MODE  `json:"access_mode" description:"访问模式"`
	Rules                 []AccessRule `json:"rules" description:"访问白名单规则"`
	AuthorizedSummary     []string     `json:"authorized_summary" description:"授权对象摘要"`
	Hint                  string       `json:"hint" description:"使用提示"`
}

// BuildSecretUsageView 从 Secret 元数据构造态势视图。
func BuildSecretUsageView(sec *Secret) *SecretUsageView {
	if sec == nil {
		return nil
	}
	pol := sec.AccessPolicy
	pol.Normalize()
	view := &SecretUsageView{
		SecretId:              sec.Id,
		SecretName:            sec.SecretName,
		Domain:                NormalizeDomain(sec.Domain),
		OwnerServiceAccountId: sec.OwnerServiceAccountId,
		AccessMode:            pol.Mode,
		Rules:                 pol.Rules,
		AuthorizedSummary:     []string{},
	}
	if sec.OwnerServiceAccountId != 0 {
		view.AuthorizedSummary = append(view.AuthorizedSummary,
			fmt.Sprintf("owner service_account/%d", sec.OwnerServiceAccountId))
	}
	for _, rule := range pol.Rules {
		kind := string(NormalizeResourceKind(rule.ResourceKind))
		if len(rule.ResourceIds) == 0 && len(rule.ResourceNames) == 0 {
			view.AuthorizedSummary = append(view.AuthorizedSummary, kind+"（全部）")
			continue
		}
		for _, id := range rule.ResourceIds {
			view.AuthorizedSummary = append(view.AuthorizedSummary, kind+"/"+strings.TrimSpace(id))
		}
		for _, name := range rule.ResourceNames {
			view.AuthorizedSummary = append(view.AuthorizedSummary, kind+":"+strings.TrimSpace(name))
		}
	}
	switch view.Domain {
	case DOMAIN_OPS:
		view.Hint = "运维域密钥：仅可用于设施 / 配置 / 部署模板注入；不可被 Job 默认取用。"
	default:
		view.Hint = "交付域密钥：仅可用于 Job / 流水线参数注入；不可被部署配置默认取用。"
	}
	if pol.Mode == ACCESS_ALLOWLIST && len(pol.Rules) == 0 && sec.OwnerServiceAccountId == 0 {
		view.Hint += " 当前白名单为空：除 Owner 外任何资源均无法取明文，请到「访问策略」添加规则。"
	}
	return view
}
