package encryption

import (
	"context"
	"strings"

	"github.com/infraboard/shipdeck/server/mcenter/token"

	"github.com/infraboard/mcube/v2/exception"
)

// SealDecision 密封决策结果。
type SealDecision struct {
	DoSeal  bool
	Profile *Profile
}

// DecideSeal 根据请求头与 Token 策略决定是否密封。
// - wantsSealed + 无公钥 → error
// - forceSealed + 未声明 Accept-Sealed → error
// - 未声明且未强制 → 明文
func DecideSeal(ctx context.Context, acceptSealedHeader string) (*SealDecision, error) {
	wants := WantsSealed(acceptSealedHeader)
	p := ProfileFromCtx(ctx)
	if p == nil {
		if tk := token.GetTokenFromCtx(ctx); tk != nil {
			var err error
			p, err = ProfileFromToken(tk)
			if err != nil {
				return nil, err
			}
		}
	}
	if p == nil {
		p = &Profile{Status: StatusNone}
	}

	if p.ForceSealed && !wants {
		return nil, ErrSealedRequired()
	}
	if !wants {
		return &SealDecision{DoSeal: false, Profile: p}, nil
	}
	if !p.Enabled || p.PublicKey == nil || strings.TrimSpace(p.Kid) == "" {
		return nil, ErrEncryptionKeyRequired()
	}
	return &SealDecision{DoSeal: true, Profile: p}, nil
}

// SealIfRequested 若需要密封则返回 sealed；否则返回 plaintext 供调用方写入明文字段。
// 失败不得降级明文。
func SealIfRequested(ctx context.Context, acceptSealedHeader, plaintext, payloadType string) (plainOut string, sealed *SealedValue, meta *SealMeta, err error) {
	dec, err := DecideSeal(ctx, acceptSealedHeader)
	if err != nil {
		return "", nil, nil, err
	}
	if !dec.DoSeal {
		return plaintext, nil, nil, nil
	}
	sealed, meta, err = SealString(plaintext, payloadType, dec.Profile.Kid, dec.Profile.PublicKey)
	if err != nil {
		return "", nil, nil, exception.NewInternalServerError("seal_failed")
	}
	return "", sealed, meta, nil
}
