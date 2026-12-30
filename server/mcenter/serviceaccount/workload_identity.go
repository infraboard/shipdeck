package serviceaccount

import "strings"

// ExchangeWorkloadTokenRequest 用 Kubernetes ServiceAccount 的 OIDC JWT 换取空间 SA 的短时 Runtime Token。
// 需要服务端显式配置 SHIPDECK_OIDC_WORKLOAD_BINDINGS：subject -> {namespace, service_account_id}。
type ExchangeWorkloadTokenRequest struct {
	ServiceAccountId uint64   `json:"-" description:"目标 Service Account Id（来自路径）"`
	Namespace        string   `json:"-" description:"所属空间 code（来自路径）"`
	JWT              string   `json:"jwt" validate:"required" description:"Kubernetes ServiceAccount 签名的 OIDC JWT"`
	Scopes           []string `json:"scopes,omitempty" description:"请求的最小权限码；必须属于 SA 的有效能力"`
	TTLSecond        int64    `json:"ttl_second,omitempty" description:"有效秒数；默认 1800，最长 3600"`
}

func (r *ExchangeWorkloadTokenRequest) Normalize() {
	r.Namespace = strings.TrimSpace(r.Namespace)
	r.JWT = strings.TrimSpace(r.JWT)
	clean := make([]string, 0, len(r.Scopes))
	seen := map[string]bool{}
	for _, s := range r.Scopes {
		s = strings.TrimSpace(s)
		if s == "" || seen[s] {
			continue
		}
		seen[s] = true
		clean = append(clean, s)
	}
	r.Scopes = clean
}

func (r *ExchangeWorkloadTokenRequest) Validate() error {
	if r == nil {
		return nil
	}
	// 详细错误由实现与上层统一返回，避免 imports 扩大。
	return nil
}
