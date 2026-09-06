package encryption

import "github.com/infraboard/shipdeck/server/pkg/catalog"

// Catalog MLE 字典（算法 / 状态 / 错误码说明）。
type Catalog struct {
	Algs     []*catalog.Option `json:"algs" description:"密钥封装算法"`
	Encs     []*catalog.Option `json:"encs" description:"内容加密算法"`
	Statuses []*catalog.Option `json:"statuses" description:"加密配置状态"`
	Errors   []*catalog.Option `json:"errors" description:"相关错误码"`
}

// DefaultCatalog 返回内置字典。
func DefaultCatalog() *Catalog {
	return &Catalog{
		Algs: []*catalog.Option{
			catalog.Opt(AlgRSAOAEP256, "RSA-OAEP-256",
				catalog.Desc("默认 JWE 密钥封装；RSA ≥2048。")),
			catalog.Opt(AlgECDHESA256KW, "ECDH-ES+A256KW",
				catalog.Desc("可选：EC P-256 密钥封装（性能更好）；与 RSA 按 Key 公钥类型自动选择。")),
			catalog.Opt(AlgRS256, "RS256",
				catalog.Desc("可选：平台对 JWE Compact 的 JWS 签名（Accept-Signed: jws）。")),
		},
		Encs: []*catalog.Option{
			catalog.Opt(EncA256GCM, "A256GCM",
				catalog.Desc("AES-256-GCM 内容加密（AEAD）。")),
		},
		Statuses: []*catalog.Option{
			catalog.Opt(StatusNone, "未配置", catalog.Color("gray")),
			catalog.Opt(StatusActive, "已启用", catalog.Color("green")),
			catalog.Opt(StatusRevoked, "已吊销", catalog.Color("red")),
		},
		Errors: []*catalog.Option{
			catalog.Opt("encryption_key_required", "未注册加密公钥",
				catalog.Desc("请求 Accept-Sealed: jwe 但 API Key 尚未注册公钥。")),
			catalog.Opt("encryption_kid_unknown", "未知或已吊销的 kid",
				catalog.Desc("X-DevOps-Enc-Kid 无效。")),
			catalog.Opt("sealed_required", "强制密封",
				catalog.Desc("Key 级 force_sealed 或 Namespace extras.force_sealed_sensitive 已开启，敏感读必须带 Accept-Sealed: jwe。")),
			catalog.Opt("seal_failed", "服务端密封失败",
				catalog.Desc("不会回落明文；请重试或检查公钥。")),
			catalog.Opt("sign_failed", "平台 JWS 签名失败",
				catalog.Desc("Accept-Signed: jws 时平台私钥签名失败。")),
			catalog.Opt("verify_failed", "JWS 校验失败",
				catalog.Desc("value_jws 与平台公钥不匹配或已篡改。")),
			catalog.Opt("api_key_mask_required", "API Key 禁止明文预览",
				catalog.Desc("preview-effective 不允许明文 mask_secret=false；可带 Accept-Sealed: jwe 取 env_sealed，或经 POST /secret/{id}/resolve。")),
			catalog.Opt("request_unseal_failed", "请求加密解密失败",
				catalog.Desc("secret_value_sealed 无法用当前平台私钥解开；请重新 GET /secret/platform_encryption 后密封。")),
			catalog.Opt("platform_encryption_unavailable", "平台加密钥不可用",
				catalog.Desc("服务端请求加密/签名私钥未就绪。")),
		},
	}
}
