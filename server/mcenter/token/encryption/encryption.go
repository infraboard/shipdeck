package encryption

import (
	"crypto"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/go-jose/go-jose/v4"
	"github.com/infraboard/mcube/v2/exception"
)

const (
	AlgRSAOAEP256   = "RSA-OAEP-256"
	AlgECDHESA256KW = "ECDH-ES+A256KW"
	EncA256GCM      = "A256GCM"

	StatusNone    = "none"
	StatusActive  = "active"
	StatusRevoked = "revoked"

	HeaderAcceptSealed  = "Accept-Sealed"
	HeaderAcceptSigned  = "Accept-Signed"
	HeaderContentSealed = "Content-Sealed"
	HeaderContentSigned = "Content-Signed"
	HeaderEncKid        = "X-DevOps-Enc-Kid"

	AcceptJWE = "jwe"
	AcceptJWS = "jws"

	AlgRS256 = "RS256" // 平台对 JWE 的可选完整性签名
)

// SealedValue 字段级密封结果。
type SealedValue struct {
	Kid string `json:"kid" description:"加密密钥 Id"`
	JWE string `json:"jwe" description:"JWE Compact"`
}

// SealMeta 响应中的算法元信息。
type SealMeta struct {
	Alg string `json:"alg" description:"密钥封装算法"`
	Enc string `json:"enc" description:"内容加密算法"`
}

// Profile 从 Token extras 解析出的加密配置（仅公钥）。
type Profile struct {
	Enabled      bool
	Kid          string
	Alg          string
	Enc          string
	PublicJWK    string // raw JSON
	Fingerprint  string
	RegisteredAt string
	RotatedAt    string
	Status       string
	ForceSealed  bool
	// PublicKey *rsa.PublicKey 或 *ecdsa.PublicKey
	PublicKey any
}

// View 对外展示（不含公钥全文时可只带 fingerprint）。
type View struct {
	Enabled      bool   `json:"enabled" description:"是否启用"`
	Kid          string `json:"kid,omitempty" description:"当前 kid"`
	Alg          string `json:"alg,omitempty" description:"alg"`
	Enc          string `json:"enc,omitempty" description:"enc"`
	Fingerprint  string `json:"fingerprint,omitempty" description:"公钥指纹"`
	RegisteredAt string `json:"registered_at,omitempty" description:"注册时间"`
	RotatedAt    string `json:"rotated_at,omitempty" description:"最近轮换时间"`
	Status       string `json:"status" description:"none|active|revoked"`
	ForcedSeal   bool   `json:"forced_seal" description:"是否强制密封敏感读"`
	PublicJWK    string `json:"public_jwk,omitempty" description:"公钥 JWK JSON（详情用）"`
}

// SealPayload 封装进 JWE 的明文 JSON 结构。
type SealPayload struct {
	V    int    `json:"v"`
	Type string `json:"type"`
	Data string `json:"data"`
	Iat  int64  `json:"iat"`
}

// ValidateAndNormalizePublicJWK 校验上传的公钥 JWK（RSA≥2048 或 EC P-256）。
func ValidateAndNormalizePublicJWK(raw string) (normalized string, key any, err error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", nil, exception.NewBadRequest("encryption_public_jwk is required")
	}
	var jwk jose.JSONWebKey
	if err := jwk.UnmarshalJSON([]byte(raw)); err != nil {
		return "", nil, exception.NewBadRequest("invalid public_jwk: %s", err.Error())
	}
	if jwk.Key == nil {
		return "", nil, exception.NewBadRequest("public_jwk.key is empty")
	}
	if _, isPriv := jwk.Key.(*rsa.PrivateKey); isPriv {
		return "", nil, exception.NewBadRequest("private key material is not allowed")
	}
	if _, isPriv := jwk.Key.(*ecdsa.PrivateKey); isPriv {
		return "", nil, exception.NewBadRequest("private key material is not allowed")
	}
	if jwk.Use != "" && !strings.EqualFold(jwk.Use, "enc") {
		return "", nil, exception.NewBadRequest("public_jwk.use must be enc")
	}
	jwk.Use = "enc"

	switch pub := jwk.Key.(type) {
	case *rsa.PublicKey:
		if pub.N.BitLen() < 2048 {
			return "", nil, exception.NewBadRequest("RSA modulus must be at least 2048 bits")
		}
		if jwk.Algorithm != "" && jwk.Algorithm != AlgRSAOAEP256 && jwk.Algorithm != string(jose.RSA_OAEP_256) {
			return "", nil, exception.NewBadRequest("RSA public_jwk.alg must be RSA-OAEP-256")
		}
		jwk.Algorithm = AlgRSAOAEP256
		key = pub
	case *ecdsa.PublicKey:
		if pub.Curve != elliptic.P256() {
			return "", nil, exception.NewBadRequest("only P-256 EC keys are supported for ECDH-ES")
		}
		if jwk.Algorithm != "" && jwk.Algorithm != AlgECDHESA256KW && jwk.Algorithm != string(jose.ECDH_ES_A256KW) {
			return "", nil, exception.NewBadRequest("EC public_jwk.alg must be ECDH-ES+A256KW")
		}
		jwk.Algorithm = AlgECDHESA256KW
		key = pub
	default:
		return "", nil, exception.NewBadRequest("public_jwk must be RSA or EC P-256")
	}

	b, err := jwk.MarshalJSON()
	if err != nil {
		return "", nil, exception.NewBadRequest("failed to normalize public_jwk")
	}
	return string(b), key, nil
}

// FingerprintKey 返回 JWK thumbprint（SHA-256，base64url）。
func FingerprintKey(key any) string {
	if key == nil {
		return ""
	}
	jwk := jose.JSONWebKey{Key: key}
	tp, err := jwk.Thumbprint(crypto.SHA256)
	if err != nil || len(tp) == 0 {
		sum := sha256.Sum256([]byte(fmt.Sprintf("%T", key)))
		return base64.RawURLEncoding.EncodeToString(sum[:])
	}
	return base64.RawURLEncoding.EncodeToString(tp)
}

// FingerprintSPKI 兼容旧名（RSA）。
func FingerprintSPKI(pub *rsa.PublicKey) string {
	return FingerprintKey(pub)
}

// NewKid 生成与 token 绑定的 kid。
func NewKid(tokenID uint64, version int) string {
	if version <= 0 {
		version = 1
	}
	return fmt.Sprintf("ek_%d_v%d", tokenID, version)
}

// SealString 用公钥密封字符串（JSON envelope）；支持 *rsa.PublicKey / *ecdsa.PublicKey。
func SealString(plaintext, payloadType, kid string, key any) (*SealedValue, *SealMeta, error) {
	if key == nil {
		return nil, nil, exception.NewBadRequest("encryption_key_required")
	}
	if strings.TrimSpace(kid) == "" {
		return nil, nil, exception.NewBadRequest("encryption_kid_unknown")
	}
	var (
		keyAlg jose.KeyAlgorithm
		algMeta string
	)
	switch key.(type) {
	case *rsa.PublicKey:
		keyAlg = jose.RSA_OAEP_256
		algMeta = AlgRSAOAEP256
	case *ecdsa.PublicKey:
		keyAlg = jose.ECDH_ES_A256KW
		algMeta = AlgECDHESA256KW
	default:
		return nil, nil, exception.NewBadRequest("encryption_key_required: unsupported key type")
	}
	body, err := json.Marshal(SealPayload{
		V:    1,
		Type: payloadType,
		Data: plaintext,
		Iat:  time.Now().Unix(),
	})
	if err != nil {
		return nil, nil, exception.NewInternalServerError("seal_failed: marshal: %s", err.Error())
	}
	opts := (&jose.EncrypterOptions{}).WithType("JWE").WithContentType("application/json")
	encrypter, err := jose.NewEncrypter(
		jose.A256GCM,
		jose.Recipient{Algorithm: keyAlg, Key: key, KeyID: kid},
		opts,
	)
	if err != nil {
		return nil, nil, exception.NewInternalServerError("seal_failed: %s", err.Error())
	}
	obj, err := encrypter.Encrypt(body)
	if err != nil {
		return nil, nil, exception.NewInternalServerError("seal_failed: %s", err.Error())
	}
	compact, err := obj.CompactSerialize()
	if err != nil {
		return nil, nil, exception.NewInternalServerError("seal_failed: %s", err.Error())
	}
	return &SealedValue{Kid: kid, JWE: compact}, &SealMeta{Alg: algMeta, Enc: EncA256GCM}, nil
}

// SealWithPublicJWK 用公钥 JWK JSON 密封（机器客户端请求加密常用）。
func SealWithPublicJWK(plaintext, payloadType, publicJWKJSON string) (*SealedValue, *SealMeta, error) {
	_, key, err := ValidateAndNormalizePublicJWK(publicJWKJSON)
	if err != nil {
		return nil, nil, err
	}
	var jwk jose.JSONWebKey
	if err := jwk.UnmarshalJSON([]byte(strings.TrimSpace(publicJWKJSON))); err != nil {
		return nil, nil, exception.NewBadRequest("invalid public_jwk: %s", err.Error())
	}
	kid := strings.TrimSpace(jwk.KeyID)
	if kid == "" {
		kid = "unknown"
	}
	return SealString(plaintext, payloadType, kid, key)
}

// DecryptCompact 使用私钥解密 JWE Compact（RSA 或 EC）。
func DecryptCompact(jwe string, priv any) ([]byte, error) {
	obj, err := jose.ParseEncrypted(
		jwe,
		[]jose.KeyAlgorithm{jose.RSA_OAEP_256, jose.ECDH_ES_A256KW},
		[]jose.ContentEncryption{jose.A256GCM},
	)
	if err != nil {
		return nil, err
	}
	return obj.Decrypt(priv)
}

// DecryptCompactForTest 兼容旧名。
func DecryptCompactForTest(jwe string, priv any) ([]byte, error) {
	return DecryptCompact(jwe, priv)
}

// RandomPing 生成测试明文。
func RandomPing() string {
	var b [8]byte
	_, _ = rand.Read(b[:])
	return "ping-" + hexEncode(b[:])
}

func hexEncode(b []byte) string {
	const hexdigits = "0123456789abcdef"
	out := make([]byte, len(b)*2)
	for i, v := range b {
		out[i*2] = hexdigits[v>>4]
		out[i*2+1] = hexdigits[v&0x0f]
	}
	return string(out)
}

// AlgForKey 根据公钥类型返回 JWE alg。
func AlgForKey(key any) string {
	switch key.(type) {
	case *ecdsa.PublicKey:
		return AlgECDHESA256KW
	default:
		return AlgRSAOAEP256
	}
}
