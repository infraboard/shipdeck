package encryption

import (
	"context"
	"encoding/json"
	"strconv"
	"strings"

	"github.com/infraboard/shipdeck/server/mcenter/token"

	"github.com/go-jose/go-jose/v4"
	"github.com/infraboard/mcube/v2/exception"
)

// Token extras keys（存于 tokens.extras map[string]string）。
const (
	EXTRA_ENC_ENABLED       = "enc_enabled"
	EXTRA_ENC_KID           = "enc_kid"
	EXTRA_ENC_ALG           = "enc_alg"
	EXTRA_ENC_ENC           = "enc_enc"
	EXTRA_ENC_PUBLIC_JWK    = "enc_public_jwk"
	EXTRA_ENC_FINGERPRINT   = "enc_fingerprint"
	EXTRA_ENC_REGISTERED_AT = "enc_registered_at"
	EXTRA_ENC_ROTATED_AT    = "enc_rotated_at"
	EXTRA_ENC_STATUS        = "enc_status"
	EXTRA_ENC_FORCE_SEALED  = "enc_force_sealed"
	EXTRA_ENC_VERSION       = "enc_version"
)

type ctxKey struct{}

// WithProfile 将加密配置注入请求上下文。
func WithProfile(ctx context.Context, p *Profile) context.Context {
	if p == nil {
		return ctx
	}
	return context.WithValue(ctx, ctxKey{}, p)
}

// ProfileFromCtx 读取上下文中的加密配置。
func ProfileFromCtx(ctx context.Context) *Profile {
	if ctx == nil {
		return nil
	}
	p, _ := ctx.Value(ctxKey{}).(*Profile)
	return p
}

// ProfileFromToken 从 Token extras 解析 Profile；未配置返回 enabled=false。
func ProfileFromToken(tk *token.Token) (*Profile, error) {
	p := &Profile{Status: StatusNone}
	if tk == nil || tk.Extras == nil {
		return p, nil
	}
	ex := tk.Extras
	p.Status = strings.TrimSpace(ex[EXTRA_ENC_STATUS])
	if p.Status == "" {
		p.Status = StatusNone
	}
	p.Enabled = ex[EXTRA_ENC_ENABLED] == "true" && p.Status == StatusActive
	p.Kid = strings.TrimSpace(ex[EXTRA_ENC_KID])
	p.Alg = firstNonEmpty(ex[EXTRA_ENC_ALG], AlgRSAOAEP256)
	p.Enc = firstNonEmpty(ex[EXTRA_ENC_ENC], EncA256GCM)
	p.PublicJWK = strings.TrimSpace(ex[EXTRA_ENC_PUBLIC_JWK])
	p.Fingerprint = strings.TrimSpace(ex[EXTRA_ENC_FINGERPRINT])
	p.RegisteredAt = strings.TrimSpace(ex[EXTRA_ENC_REGISTERED_AT])
	p.RotatedAt = strings.TrimSpace(ex[EXTRA_ENC_ROTATED_AT])
	p.ForceSealed = ex[EXTRA_ENC_FORCE_SEALED] == "true"
	if p.PublicJWK == "" || !p.Enabled {
		return p, nil
	}
	_, pub, err := ValidateAndNormalizePublicJWK(p.PublicJWK)
	if err != nil {
		return nil, err
	}
	p.PublicKey = pub
	if p.Alg == "" || p.Alg == AlgRSAOAEP256 {
		p.Alg = AlgForKey(pub)
	}
	return p, nil
}

// ToView 转为 API 视图。
func (p *Profile) ToView(includeJWK bool) *View {
	if p == nil {
		return &View{Status: StatusNone}
	}
	v := &View{
		Enabled:      p.Enabled,
		Kid:          p.Kid,
		Alg:          p.Alg,
		Enc:          p.Enc,
		Fingerprint:  p.Fingerprint,
		RegisteredAt: p.RegisteredAt,
		RotatedAt:    p.RotatedAt,
		Status:       p.Status,
		ForcedSeal:   p.ForceSealed,
	}
	if includeJWK && p.PublicJWK != "" {
		v.PublicJWK = p.PublicJWK
	}
	return v
}

// WantsSealed 检查 Accept-Sealed: jwe（大小写不敏感，允许逗号列表）。
func WantsSealed(acceptHeader string) bool {
	for _, part := range strings.Split(acceptHeader, ",") {
		if strings.EqualFold(strings.TrimSpace(part), AcceptJWE) {
			return true
		}
	}
	return false
}

// ErrEncryptionKeyRequired 要求密封但未配置公钥。
func ErrEncryptionKeyRequired() error {
	return exception.NewBadRequest("encryption_key_required: 请先为 API Key 注册加密公钥")
}

// ErrSealedRequired 强制密封策略。
func ErrSealedRequired() error {
	return exception.NewPermissionDeny("sealed_required: 该 API Key 要求敏感读使用 Accept-Sealed: jwe")
}

// ErrEncryptionKidUnknown kid 无效。
func ErrEncryptionKidUnknown() error {
	return exception.NewBadRequest("encryption_kid_unknown")
}

// ApplyExtras 将 Profile 写回 extras map（就地修改）。
func ApplyExtras(ex map[string]string, p *Profile) {
	if ex == nil || p == nil {
		return
	}
	if p.Enabled {
		ex[EXTRA_ENC_ENABLED] = "true"
	} else {
		ex[EXTRA_ENC_ENABLED] = "false"
	}
	ex[EXTRA_ENC_KID] = p.Kid
	ex[EXTRA_ENC_ALG] = firstNonEmpty(p.Alg, AlgRSAOAEP256)
	ex[EXTRA_ENC_ENC] = firstNonEmpty(p.Enc, EncA256GCM)
	ex[EXTRA_ENC_PUBLIC_JWK] = p.PublicJWK
	ex[EXTRA_ENC_FINGERPRINT] = p.Fingerprint
	ex[EXTRA_ENC_REGISTERED_AT] = p.RegisteredAt
	ex[EXTRA_ENC_ROTATED_AT] = p.RotatedAt
	ex[EXTRA_ENC_STATUS] = p.Status
	if p.ForceSealed {
		ex[EXTRA_ENC_FORCE_SEALED] = "true"
	} else {
		ex[EXTRA_ENC_FORCE_SEALED] = "false"
	}
}

// ClearExtras 清除加密相关 extras。
func ClearExtras(ex map[string]string) {
	if ex == nil {
		return
	}
	keys := []string{
		EXTRA_ENC_ENABLED, EXTRA_ENC_KID, EXTRA_ENC_ALG, EXTRA_ENC_ENC,
		EXTRA_ENC_PUBLIC_JWK, EXTRA_ENC_FINGERPRINT, EXTRA_ENC_REGISTERED_AT,
		EXTRA_ENC_ROTATED_AT, EXTRA_ENC_STATUS, EXTRA_ENC_FORCE_SEALED, EXTRA_ENC_VERSION,
	}
	for _, k := range keys {
		delete(ex, k)
	}
}

// NextVersion 读取并递增 enc_version。
func NextVersion(ex map[string]string) int {
	v := 1
	if ex != nil {
		if raw := strings.TrimSpace(ex[EXTRA_ENC_VERSION]); raw != "" {
			if n, err := strconv.Atoi(raw); err == nil && n > 0 {
				v = n + 1
			}
		}
	}
	return v
}

// SetVersion 写入版本号。
func SetVersion(ex map[string]string, v int) {
	if ex == nil {
		return
	}
	ex[EXTRA_ENC_VERSION] = strconv.Itoa(v)
}

// ParsePublicJWKRaw 仅解析，不做完整校验（内部用）。
func ParsePublicJWKRaw(raw string) (*jose.JSONWebKey, error) {
	var jwk jose.JSONWebKey
	if err := json.Unmarshal([]byte(raw), &jwk); err != nil {
		return nil, err
	}
	return &jwk, nil
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	return ""
}
