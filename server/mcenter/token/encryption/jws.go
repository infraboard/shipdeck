package encryption

import (
	"crypto/rsa"
	"strings"

	"github.com/go-jose/go-jose/v4"
	"github.com/infraboard/mcube/v2/exception"
)

// WantsSigned 检查 Accept-Signed: jws。
func WantsSigned(acceptHeader string) bool {
	for _, part := range strings.Split(acceptHeader, ",") {
		if strings.EqualFold(strings.TrimSpace(part), AcceptJWS) {
			return true
		}
	}
	return false
}

// SignJWSCompact 用 RSA 私钥对 payload 做 JWS Compact（RS256）。
func SignJWSCompact(payload []byte, kid string, priv *rsa.PrivateKey) (string, error) {
	if priv == nil {
		return "", exception.NewInternalServerError("platform_encryption_unavailable: signing key missing")
	}
	opts := (&jose.SignerOptions{}).WithType("JWS").WithHeader("kid", kid)
	signer, err := jose.NewSigner(jose.SigningKey{Algorithm: jose.RS256, Key: priv}, opts)
	if err != nil {
		return "", exception.NewInternalServerError("sign_failed: %s", err.Error())
	}
	obj, err := signer.Sign(payload)
	if err != nil {
		return "", exception.NewInternalServerError("sign_failed: %s", err.Error())
	}
	compact, err := obj.CompactSerialize()
	if err != nil {
		return "", exception.NewInternalServerError("sign_failed: %s", err.Error())
	}
	return compact, nil
}

// VerifyJWSCompact 用 RSA 公钥校验 JWS，返回 payload。
func VerifyJWSCompact(jws string, pub *rsa.PublicKey) ([]byte, error) {
	if pub == nil {
		return nil, exception.NewBadRequest("verify_failed: public key required")
	}
	obj, err := jose.ParseSigned(strings.TrimSpace(jws), []jose.SignatureAlgorithm{jose.RS256})
	if err != nil {
		return nil, exception.NewBadRequest("verify_failed: invalid jws")
	}
	return obj.Verify(pub)
}

// VerifyJWSWithPublicJWK 用公钥 JWK JSON 校验。
func VerifyJWSWithPublicJWK(jws, publicJWKJSON string) ([]byte, error) {
	_, pub, err := ValidateAndNormalizePublicJWK(publicJWKJSON)
	if err != nil {
		return nil, err
	}
	rsaPub, ok := pub.(*rsa.PublicKey)
	if !ok {
		return nil, exception.NewBadRequest("verify_failed: platform JWS requires RSA public key")
	}
	return VerifyJWSCompact(jws, rsaPub)
}

// SignSealedJWE 平台私钥对 JWE Compact 签名（嵌套完整性：先 JWE 再 JWS）。
func (p *PlatformKey) SignSealedJWE(jwe string) (string, error) {
	if err := p.ensureLoaded(); err != nil {
		return "", exception.NewInternalServerError("platform_encryption_unavailable: %s", err.Error())
	}
	p.mu.RLock()
	priv := p.priv
	kid := p.Kid
	p.mu.RUnlock()
	return SignJWSCompact([]byte(strings.TrimSpace(jwe)), kid, priv)
}

// SignSealedJWE 便捷入口。
func SignSealedJWE(jwe string) (string, error) {
	return GetPlatformKey().SignSealedJWE(jwe)
}
