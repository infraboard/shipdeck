package encryption

import (
	"crypto/rand"
	"crypto/rsa"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/go-jose/go-jose/v4"
	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc"
)

func init() {
	ioc.Config().Registry(&PlatformKey{
		Kid:             "pk_platform_v1",
		AutoPersistFile: "data/mle_platform_private.pem",
	})
}

// PlatformKey 请求加密（客户端→服务端）平台加密钥：服务端持有私钥，对外只公布公钥 JWK。
// 与 API Key 响应加密公钥正交；私钥可用 PrivateKeyFile 固定，或首次启动自动生成并落盘。
type PlatformKey struct {
	ioc.ObjectImpl

	// PrivateKeyFile 可选：已有 RSA 私钥 PEM；优先于 AutoPersistFile
	PrivateKeyFile string `json:"private_key_file" yaml:"private_key_file" toml:"private_key_file" env:"MLE_PLATFORM_PRIVATE_KEY_FILE"`
	// AutoPersistFile 无 PrivateKeyFile 时自动生成并写入的路径（空则仅内存，进程重启会变）
	AutoPersistFile string `json:"auto_persist_file" yaml:"auto_persist_file" toml:"auto_persist_file" env:"MLE_PLATFORM_AUTO_PERSIST_FILE"`
	// Kid 平台请求加密 kid
	Kid string `json:"kid" yaml:"kid" toml:"kid" env:"MLE_PLATFORM_KID"`

	mu     sync.RWMutex
	priv   *rsa.PrivateKey
	pubJWK string
}

func (p *PlatformKey) Name() string { return "mle_platform" }

func (p *PlatformKey) Init() error {
	if strings.TrimSpace(p.Kid) == "" {
		p.Kid = "pk_platform_v1"
	}
	return p.ensureLoaded()
}

// GetPlatformKey 返回平台请求加密配置对象。
func GetPlatformKey() *PlatformKey {
	return ioc.Config().Get("mle_platform").(*PlatformKey)
}

// PlatformEncView 对外公布的平台加密公钥（亦用于校验响应加密 JWS）。
type PlatformEncView struct {
	Kid       string `json:"kid" description:"平台 kid"`
	Alg       string `json:"alg" description:"JWE 密钥封装 alg"`
	Enc       string `json:"enc" description:"JWE 内容加密 enc"`
	SigAlg    string `json:"sig_alg" description:"可选 JWS 签名算法（校验 value_jws）"`
	PublicJWK string `json:"public_jwk" description:"RSA 公钥 JWK JSON"`
	Enabled   bool   `json:"enabled" description:"是否可用"`
}

func (p *PlatformKey) ensureLoaded() error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.priv != nil && p.pubJWK != "" {
		return nil
	}

	path := strings.TrimSpace(p.PrivateKeyFile)
	if path == "" {
		path = strings.TrimSpace(p.AutoPersistFile)
	}

	if path != "" {
		if raw, err := os.ReadFile(path); err == nil {
			priv, err := ParseRSAPrivateKeyPEM(raw)
			if err != nil {
				return fmt.Errorf("mle_platform: load private key: %w", err)
			}
			return p.setPrivLocked(priv)
		} else if !os.IsNotExist(err) {
			return fmt.Errorf("mle_platform: read private key: %w", err)
		}
	}

	priv, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		return fmt.Errorf("mle_platform: generate: %w", err)
	}
	if err := p.setPrivLocked(priv); err != nil {
		return err
	}

	if path != "" {
		dir := filepath.Dir(path)
		if dir != "" && dir != "." {
			if err := os.MkdirAll(dir, 0o700); err != nil {
				return fmt.Errorf("mle_platform: mkdir: %w", err)
			}
		}
		pemBytes, err := MarshalRSAPrivateKeyPEM(priv)
		if err != nil {
			return err
		}
		if err := os.WriteFile(path, pemBytes, 0o600); err != nil {
			return fmt.Errorf("mle_platform: persist private key: %w", err)
		}
	}
	return nil
}

func (p *PlatformKey) setPrivLocked(priv *rsa.PrivateKey) error {
	jwk := jose.JSONWebKey{
		Key:       &priv.PublicKey,
		KeyID:     p.Kid,
		Algorithm: AlgRSAOAEP256,
		Use:       "enc",
	}
	b, err := jwk.MarshalJSON()
	if err != nil {
		return err
	}
	p.priv = priv
	p.pubJWK = string(b)
	return nil
}

// View 返回可下发的平台公钥视图。
func (p *PlatformKey) View() (*PlatformEncView, error) {
	if err := p.ensureLoaded(); err != nil {
		return nil, exception.NewInternalServerError("platform_encryption_unavailable: %s", err.Error())
	}
	p.mu.RLock()
	defer p.mu.RUnlock()
	return &PlatformEncView{
		Kid:       p.Kid,
		Alg:       AlgRSAOAEP256,
		Enc:       EncA256GCM,
		SigAlg:    AlgRS256,
		PublicJWK: p.pubJWK,
		Enabled:   true,
	}, nil
}

// UnsealRequest 解密客户端用平台公钥密封的 JWE（请求加密）。
func (p *PlatformKey) UnsealRequest(jwe string) (string, error) {
	if err := p.ensureLoaded(); err != nil {
		return "", exception.NewInternalServerError("platform_encryption_unavailable: %s", err.Error())
	}
	p.mu.RLock()
	priv := p.priv
	p.mu.RUnlock()
	plain, err := UnsealString(jwe, priv)
	if err != nil {
		return "", exception.NewBadRequest("request_unseal_failed: 无法用平台私钥解密（请确认使用当前 platform public_jwk 密封）")
	}
	return plain, nil
}

// UnsealRequestJWE 便捷入口。
func UnsealRequestJWE(jwe string) (string, error) {
	return GetPlatformKey().UnsealRequest(jwe)
}

// PlatformPublicView 便捷入口。
func PlatformPublicView() (*PlatformEncView, error) {
	return GetPlatformKey().View()
}

// SetPlatformPrivateKeyForTest 仅测试：注入内存私钥（清空落盘路径避免副作用）。
func SetPlatformPrivateKeyForTest(priv *rsa.PrivateKey, kid string) error {
	p := GetPlatformKey()
	p.mu.Lock()
	defer p.mu.Unlock()
	p.PrivateKeyFile = ""
	p.AutoPersistFile = ""
	if kid != "" {
		p.Kid = kid
	}
	return p.setPrivLocked(priv)
}
