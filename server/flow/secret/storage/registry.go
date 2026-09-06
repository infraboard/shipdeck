package storage

import (
	"context"
	"strings"

	"github.com/infraboard/mcube/v2/exception"
)

const (
	EngineApplication = "application"
	EngineVault       = "vault"
	EngineKMS         = "kms"
)

// PutOptions 写入可选项。
type PutOptions struct {
	Meta        map[string]string
	MaxVersions int // >0 时 Vault 同步 path max_versions
}

// PutResult 写入结果。
type PutResult struct {
	BackendVersion int
	Ref            string
	// Ciphertext 仅 application：落库密文；vault 为空。
	Ciphertext string
}

// GetOptions 读取可选项；Version=0 表示最新。
type GetOptions struct {
	Version int
}

// RefInput EnsureRef 入参（避免依赖 secret 包造成循环引用）。
type RefInput struct {
	Namespace string
	SecretID  string
	EngineRef string
}

// Backend 敏感值存放引擎。
type Backend interface {
	Engine() string
	EnsureRef(in RefInput) (string, error)
	Put(ctx context.Context, ref string, plaintext []byte, opt PutOptions) (*PutResult, error)
	Get(ctx context.Context, ref string, ciphertext string, opt GetOptions) ([]byte, error)
	Delete(ctx context.Context, ref string) error
	DestroyVersions(ctx context.Context, ref string, keepRecent int) error
	// DestroySpecificVersions 销毁指定后端版本号（Vault KV v2 destroy）；application no-op。
	DestroySpecificVersions(ctx context.Context, ref string, versions []int) error
	// ConfigureRetention 对齐后端保留策略；application 可 no-op。
	ConfigureRetention(ctx context.Context, ref string, maxVersions int) error
}

// Config 进程级存储配置（IOC 注入到 SecretServiceImpl）。
type Config struct {
	DefaultEngine string      `json:"default_engine" toml:"default_engine" yaml:"default_engine" env:"SECRET_STORAGE_DEFAULT_ENGINE"`
	Vault         VaultConfig `json:"vault" toml:"vault" yaml:"vault"`
}

// VaultConfig HashiCorp Vault KV v2。
type VaultConfig struct {
	Enabled       bool   `json:"enabled" toml:"enabled" yaml:"enabled" env:"SECRET_VAULT_ENABLED"`
	Address       string `json:"address" toml:"address" yaml:"address" env:"VAULT_ADDR"`
	Token         string `json:"token" toml:"token" yaml:"token" env:"VAULT_TOKEN"`
	TokenFile     string `json:"token_file" toml:"token_file" yaml:"token_file" env:"VAULT_TOKEN_FILE"`
	// AppRole（与 Token 二选一；二者都配时优先 Token）
	RoleID       string `json:"role_id" toml:"role_id" yaml:"role_id" env:"VAULT_ROLE_ID"`
	SecretID     string `json:"secret_id" toml:"secret_id" yaml:"secret_id" env:"VAULT_SECRET_ID"`
	SecretIDFile string `json:"secret_id_file" toml:"secret_id_file" yaml:"secret_id_file" env:"VAULT_SECRET_ID_FILE"`
	AppRoleMount string `json:"approle_mount" toml:"approle_mount" yaml:"approle_mount" env:"VAULT_APPROLE_MOUNT"`
	Namespace    string `json:"namespace" toml:"namespace" yaml:"namespace" env:"VAULT_NAMESPACE"`
	KVMount      string `json:"kv_mount" toml:"kv_mount" yaml:"kv_mount" env:"SECRET_VAULT_KV_MOUNT"`
	PathPrefix   string `json:"path_prefix" toml:"path_prefix" yaml:"path_prefix" env:"SECRET_VAULT_PATH_PREFIX"`
	CACertFile    string `json:"ca_cert_file" toml:"ca_cert_file" yaml:"ca_cert_file" env:"VAULT_CACERT"`
	TLSSkipVerify bool   `json:"tls_skip_verify" toml:"tls_skip_verify" yaml:"tls_skip_verify"`
	TimeoutSec    int    `json:"timeout_seconds" toml:"timeout_seconds" yaml:"timeout_seconds"`
}

// Ready Vault 是否已配置到可启用。
func (c VaultConfig) Ready() bool {
	if !c.Enabled {
		return false
	}
	if strings.TrimSpace(c.Address) == "" {
		return false
	}
	if c.hasStaticToken() || c.hasAppRole() {
		return true
	}
	return false
}

func (c VaultConfig) hasStaticToken() bool {
	return strings.TrimSpace(c.Token) != "" || strings.TrimSpace(c.TokenFile) != ""
}

func (c VaultConfig) hasAppRole() bool {
	if strings.TrimSpace(c.RoleID) == "" {
		return false
	}
	return strings.TrimSpace(c.SecretID) != "" || strings.TrimSpace(c.SecretIDFile) != ""
}

func normalizeEngine(e string) string {
	v := strings.ToLower(strings.TrimSpace(e))
	if v == "" {
		return EngineApplication
	}
	return v
}

// ResolveDefaultEngine 解析新建 Secret 默认引擎。
func (c *Config) ResolveDefaultEngine() string {
	if c == nil {
		return EngineApplication
	}
	explicit := strings.TrimSpace(c.DefaultEngine)
	switch {
	case explicit != "":
		e := normalizeEngine(explicit)
		if e == EngineVault && !c.Vault.Ready() {
			return EngineApplication
		}
		if e == EngineKMS {
			return EngineApplication
		}
		if e == EngineVault || e == EngineApplication {
			return e
		}
		return EngineApplication
	case c.Vault.Ready():
		return EngineVault
	default:
		return EngineApplication
	}
}

// Registry 引擎注册表。
type Registry struct {
	cfg      Config
	backends map[string]Backend
}

func NewRegistry(cfg Config, backends ...Backend) *Registry {
	r := &Registry{
		cfg:      cfg,
		backends: map[string]Backend{},
	}
	for _, b := range backends {
		if b == nil {
			continue
		}
		r.backends[b.Engine()] = b
	}
	if _, ok := r.backends[EngineApplication]; !ok {
		r.backends[EngineApplication] = NewApplicationBackend()
	}
	return r
}

func (r *Registry) Config() Config {
	if r == nil {
		return Config{}
	}
	return r.cfg
}

func (r *Registry) DefaultEngine() string {
	if r == nil {
		return EngineApplication
	}
	return r.cfg.ResolveDefaultEngine()
}

func (r *Registry) Enabled(engine string) bool {
	engine = normalizeEngine(engine)
	if r == nil {
		return engine == EngineApplication
	}
	_, ok := r.backends[engine]
	return ok
}

func (r *Registry) Get(engine string) (Backend, error) {
	engine = normalizeEngine(engine)
	if r == nil {
		if engine == EngineApplication {
			return NewApplicationBackend(), nil
		}
		return nil, exception.NewBadRequest("存储引擎 %s 不可用", engine)
	}
	b, ok := r.backends[engine]
	if !ok || b == nil {
		return nil, exception.NewBadRequest("存储引擎 %s 尚未对接或未启用", engine)
	}
	return b, nil
}

func (r *Registry) AllowedEngines() []string {
	if r == nil {
		return []string{EngineApplication}
	}
	out := make([]string, 0, len(r.backends))
	for e := range r.backends {
		out = append(out, e)
	}
	return out
}
