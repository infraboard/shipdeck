package storage

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"net/http"
	"net/url"
	"os"
	"path"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/infraboard/mcube/v2/exception"
	"resty.dev/v3"
)

// VaultKV2Backend HashiCorp Vault KV v2。
type VaultKV2Backend struct {
	cfg VaultConfig

	mu           sync.Mutex
	cachedToken  string
	cachedExpire time.Time
	cli          *resty.Client

	lastPingOK  bool
	lastPingAt  time.Time
	lastPingErr string
}

// HealthSnapshot Vault 最近一次探测结果。
type HealthSnapshot struct {
	OK        bool      `json:"ok"`
	CheckedAt time.Time `json:"checked_at,omitempty"`
	Error     string    `json:"error,omitempty"`
	Address   string    `json:"address,omitempty"` // 仅 host[:port]，无 scheme/凭证
}

func NewVaultKV2Backend(cfg VaultConfig) (*VaultKV2Backend, error) {
	if !cfg.Ready() {
		return nil, exception.NewBadRequest("vault 未正确配置（需要 enabled + address + token/AppRole）")
	}
	if strings.TrimSpace(cfg.KVMount) == "" {
		cfg.KVMount = "secret"
	}
	if strings.TrimSpace(cfg.PathPrefix) == "" {
		cfg.PathPrefix = "github.com/infraboard/shipdeck/mflow"
	}
	if strings.TrimSpace(cfg.AppRoleMount) == "" {
		cfg.AppRoleMount = "approle"
	}
	if cfg.TimeoutSec <= 0 {
		cfg.TimeoutSec = 10
	}

	cli := resty.New()
	cli.SetTimeout(time.Duration(cfg.TimeoutSec) * time.Second)

	tlsCfg := &tls.Config{MinVersion: tls.VersionTLS12}
	if cfg.TLSSkipVerify {
		tlsCfg.InsecureSkipVerify = true //nolint:gosec // 显式运维开关
	}
	if caFile := strings.TrimSpace(cfg.CACertFile); caFile != "" {
		pem, err := os.ReadFile(caFile)
		if err != nil {
			cli.Close()
			return nil, exception.NewBadRequest("读取 vault ca_cert_file 失败: %s", err)
		}
		pool := x509.NewCertPool()
		if !pool.AppendCertsFromPEM(pem) {
			cli.Close()
			return nil, exception.NewBadRequest("vault ca_cert_file 不是有效 PEM CA")
		}
		tlsCfg.RootCAs = pool
	}
	if cfg.TLSSkipVerify || strings.TrimSpace(cfg.CACertFile) != "" {
		cli.SetTLSClientConfig(tlsCfg)
	} else if tlsCfg.MinVersion != 0 {
		cli.SetTLSClientConfig(tlsCfg)
	}

	return &VaultKV2Backend{cfg: cfg, cli: cli}, nil
}

func (b *VaultKV2Backend) Engine() string { return EngineVault }

// Ping 探测 Vault 可达性（/v1/sys/health）；不校验业务 path 权限。
func (b *VaultKV2Backend) Ping(ctx context.Context) error {
	u := b.base() + "/v1/sys/health?standbyok=true&perfstandbyok=true"
	req := b.client().R().SetContext(ctx)
	if ns := strings.TrimSpace(b.cfg.Namespace); ns != "" {
		req.SetHeader("X-Vault-Namespace", ns)
	}
	resp, err := req.Get(u)
	if err != nil {
		err = exception.NewInternalServerError("vault 不可达: %s", err)
		b.recordPing(err)
		return err
	}
	// 200 sealed=false; 429 standby; 472/473 DR/perf standby — 均视为可达
	code := resp.StatusCode()
	switch code {
	case http.StatusOK, http.StatusTooManyRequests, 472, 473:
		b.recordPing(nil)
		return nil
	case http.StatusServiceUnavailable: // 503 sealed
		err = exception.NewInternalServerError("vault 已密封(sealed)")
		b.recordPing(err)
		return err
	default:
		err = exception.NewInternalServerError("vault health http %d: %s", code, truncate(vaultErrBody(resp), 240))
		b.recordPing(err)
		return err
	}
}

func (b *VaultKV2Backend) recordPing(err error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.lastPingAt = time.Now()
	b.lastPingOK = err == nil
	if err != nil {
		b.lastPingErr = err.Error()
	} else {
		b.lastPingErr = ""
	}
}

// Health 返回最近一次 Ping 快照（不含凭证）。
func (b *VaultKV2Backend) Health() HealthSnapshot {
	b.mu.Lock()
	defer b.mu.Unlock()
	return HealthSnapshot{
		OK:        b.lastPingOK,
		CheckedAt: b.lastPingAt,
		Error:     b.lastPingErr,
		Address:   PublicVaultAddress(b.cfg.Address),
	}
}

// PublicVaultAddress 仅暴露 host[:port]，去掉 scheme 与路径。
func PublicVaultAddress(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	if !strings.Contains(raw, "://") {
		raw = "https://" + raw
	}
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return ""
	}
	return u.Host
}

func (b *VaultKV2Backend) EnsureRef(in RefInput) (string, error) {
	if ref := strings.TrimSpace(in.EngineRef); ref != "" {
		return strings.Trim(ref, "/"), nil
	}
	ns := strings.TrimSpace(in.Namespace)
	if ns == "" {
		ns = "default"
	}
	id := strings.TrimSpace(in.SecretID)
	if id == "" {
		return "", exception.NewBadRequest("vault engine_ref 需要 secret id")
	}
	prefix := strings.Trim(b.cfg.PathPrefix, "/")
	return path.Join(prefix, ns, id), nil
}

func (b *VaultKV2Backend) Put(ctx context.Context, ref string, plaintext []byte, opt PutOptions) (*PutResult, error) {
	ref = strings.Trim(ref, "/")
	if ref == "" {
		return nil, exception.NewBadRequest("vault ref 不能为空")
	}
	meta := opt.Meta
	if meta == nil {
		meta = map[string]string{}
	}
	body := map[string]any{
		"data": map[string]any{
			"value": string(plaintext),
			"meta":  meta,
		},
	}
	var out struct {
		Data struct {
			Version int `json:"version"`
		} `json:"data"`
	}
	if err := b.doJSON(ctx, "POST", b.dataURL(ref), body, &out); err != nil {
		return nil, err
	}
	if opt.MaxVersions > 0 {
		if err := b.ConfigureRetention(ctx, ref, opt.MaxVersions); err != nil {
			// 保留策略同步失败不回滚写入；调用方仍可按平台 max_versions prune
			_ = err
		}
	}
	return &PutResult{
		BackendVersion: out.Data.Version,
		Ref:            ref,
	}, nil
}

func (b *VaultKV2Backend) Get(ctx context.Context, ref string, _ string, opt GetOptions) ([]byte, error) {
	ref = strings.Trim(ref, "/")
	if ref == "" {
		return nil, exception.NewBadRequest("vault ref 不能为空")
	}
	u := b.dataURL(ref)
	if opt.Version > 0 {
		u += "?version=" + strconv.Itoa(opt.Version)
	}
	var out struct {
		Data struct {
			Data struct {
				Value string `json:"value"`
			} `json:"data"`
		} `json:"data"`
	}
	if err := b.doJSON(ctx, "GET", u, nil, &out); err != nil {
		return nil, err
	}
	return []byte(out.Data.Data.Value), nil
}

func (b *VaultKV2Backend) Delete(ctx context.Context, ref string) error {
	ref = strings.Trim(ref, "/")
	if ref == "" {
		return nil
	}
	return b.doJSON(ctx, "DELETE", b.metadataURL(ref), nil, nil)
}

func (b *VaultKV2Backend) DestroyVersions(ctx context.Context, ref string, keepRecent int) error {
	ref = strings.Trim(ref, "/")
	if ref == "" {
		return nil
	}
	var meta struct {
		Data struct {
			Versions map[string]struct {
				Destroyed bool `json:"destroyed"`
			} `json:"versions"`
		} `json:"data"`
	}
	if err := b.doJSON(ctx, "GET", b.metadataURL(ref), nil, &meta); err != nil {
		return err
	}
	vers := make([]int, 0, len(meta.Data.Versions))
	for k, info := range meta.Data.Versions {
		if info.Destroyed {
			continue
		}
		n, err := strconv.Atoi(k)
		if err != nil {
			continue
		}
		vers = append(vers, n)
	}
	sort.Sort(sort.Reverse(sort.IntSlice(vers)))
	if keepRecent <= 0 {
		keepRecent = 1
	}
	if len(vers) <= keepRecent {
		return nil
	}
	body := map[string]any{"versions": vers[keepRecent:]}
	return b.doJSON(ctx, "POST", b.destroyURL(ref), body, nil)
}

// DestroySpecificVersions 销毁指定 KV v2 版本（不可恢复）。
func (b *VaultKV2Backend) DestroySpecificVersions(ctx context.Context, ref string, versions []int) error {
	ref = strings.Trim(ref, "/")
	if ref == "" || len(versions) == 0 {
		return nil
	}
	uniq := make([]int, 0, len(versions))
	seen := map[int]struct{}{}
	for _, v := range versions {
		if v <= 0 {
			continue
		}
		if _, ok := seen[v]; ok {
			continue
		}
		seen[v] = struct{}{}
		uniq = append(uniq, v)
	}
	if len(uniq) == 0 {
		return nil
	}
	return b.doJSON(ctx, "POST", b.destroyURL(ref), map[string]any{"versions": uniq}, nil)
}

// ConfigureRetention 将 KV v2 path 的 max_versions 与平台策略对齐。
func (b *VaultKV2Backend) ConfigureRetention(ctx context.Context, ref string, maxVersions int) error {
	ref = strings.Trim(ref, "/")
	if ref == "" || maxVersions <= 0 {
		return nil
	}
	body := map[string]any{"max_versions": maxVersions}
	return b.doJSON(ctx, "POST", b.metadataURL(ref), body, nil)
}

func (b *VaultKV2Backend) dataURL(ref string) string {
	return b.base() + "/v1/" + escapePath(strings.Trim(b.cfg.KVMount, "/")) + "/data/" + escapePath(ref)
}

func (b *VaultKV2Backend) metadataURL(ref string) string {
	return b.base() + "/v1/" + escapePath(strings.Trim(b.cfg.KVMount, "/")) + "/metadata/" + escapePath(ref)
}

func (b *VaultKV2Backend) destroyURL(ref string) string {
	return b.base() + "/v1/" + escapePath(strings.Trim(b.cfg.KVMount, "/")) + "/destroy/" + escapePath(ref)
}

func (b *VaultKV2Backend) base() string {
	return strings.TrimRight(strings.TrimSpace(b.cfg.Address), "/")
}

func (b *VaultKV2Backend) client() *resty.Client {
	if b.cli != nil {
		return b.cli
	}
	// 测试或异常路径兜底
	cli := resty.New()
	cli.SetTimeout(time.Duration(b.cfg.TimeoutSec) * time.Second)
	return cli
}

func escapePath(ref string) string {
	parts := strings.Split(strings.Trim(ref, "/"), "/")
	for i, p := range parts {
		parts[i] = url.PathEscape(p)
	}
	return strings.Join(parts, "/")
}

func (b *VaultKV2Backend) token(ctx context.Context) (string, error) {
	if t := strings.TrimSpace(b.cfg.Token); t != "" {
		return t, nil
	}
	if file := strings.TrimSpace(b.cfg.TokenFile); file != "" {
		raw, err := os.ReadFile(file)
		if err != nil {
			return "", exception.NewInternalServerError("读取 vault token_file 失败: %s", err)
		}
		t := strings.TrimSpace(string(raw))
		if t == "" {
			return "", exception.NewBadRequest("vault token_file 为空")
		}
		return t, nil
	}
	return b.appRoleToken(ctx)
}

func (b *VaultKV2Backend) clearTokenCache() {
	b.mu.Lock()
	b.cachedToken = ""
	b.cachedExpire = time.Time{}
	b.mu.Unlock()
}

func (b *VaultKV2Backend) appRoleToken(ctx context.Context) (string, error) {
	if !b.cfg.hasAppRole() {
		return "", exception.NewBadRequest("vault token 未配置")
	}
	b.mu.Lock()
	if b.cachedToken != "" && time.Now().Before(b.cachedExpire) {
		tok := b.cachedToken
		b.mu.Unlock()
		return tok, nil
	}
	b.mu.Unlock()

	secretID, err := b.readSecretID()
	if err != nil {
		return "", err
	}
	mount := strings.Trim(b.cfg.AppRoleMount, "/")
	loginURL := b.base() + "/v1/auth/" + url.PathEscape(mount) + "/login"
	body := map[string]any{
		"role_id":   strings.TrimSpace(b.cfg.RoleID),
		"secret_id": secretID,
	}
	var out struct {
		Auth struct {
			ClientToken   string `json:"client_token"`
			LeaseDuration int    `json:"lease_duration"`
		} `json:"auth"`
	}
	if err := b.doJSONRaw(ctx, "POST", loginURL, "", body, &out, false); err != nil {
		return "", err
	}
	tok := strings.TrimSpace(out.Auth.ClientToken)
	if tok == "" {
		return "", exception.NewInternalServerError("vault AppRole login 未返回 client_token")
	}
	ttl := out.Auth.LeaseDuration
	if ttl <= 0 {
		ttl = 3600
	}
	skew := 60
	if ttl <= skew {
		skew = ttl / 2
	}
	b.mu.Lock()
	b.cachedToken = tok
	b.cachedExpire = time.Now().Add(time.Duration(ttl-skew) * time.Second)
	b.mu.Unlock()
	return tok, nil
}

func (b *VaultKV2Backend) readSecretID() (string, error) {
	if s := strings.TrimSpace(b.cfg.SecretID); s != "" {
		return s, nil
	}
	file := strings.TrimSpace(b.cfg.SecretIDFile)
	if file == "" {
		return "", exception.NewBadRequest("vault AppRole secret_id 未配置")
	}
	raw, err := os.ReadFile(file)
	if err != nil {
		return "", exception.NewInternalServerError("读取 vault secret_id_file 失败: %s", err)
	}
	s := strings.TrimSpace(string(raw))
	if s == "" {
		return "", exception.NewBadRequest("vault secret_id_file 为空")
	}
	return s, nil
}

func (b *VaultKV2Backend) doJSON(ctx context.Context, method, rawURL string, body any, out any) error {
	tok, err := b.token(ctx)
	if err != nil {
		return err
	}
	err = b.doJSONRaw(ctx, method, rawURL, tok, body, out, true)
	if err == nil {
		return nil
	}
	// AppRole：鉴权失败清缓存后重登再试一次
	if isVaultAuthErr(err) && b.cfg.hasAppRole() && !b.cfg.hasStaticToken() {
		b.clearTokenCache()
		tok2, err2 := b.token(ctx)
		if err2 != nil {
			return err
		}
		return b.doJSONRaw(ctx, method, rawURL, tok2, body, out, false)
	}
	return err
}

func (b *VaultKV2Backend) doJSONRaw(ctx context.Context, method, rawURL, vaultToken string, body any, out any, clearCacheOnAuthFail bool) error {
	req := b.client().R().SetContext(ctx)
	if vaultToken != "" {
		req.SetHeader("X-Vault-Token", vaultToken)
	}
	if ns := strings.TrimSpace(b.cfg.Namespace); ns != "" {
		req.SetHeader("X-Vault-Namespace", ns)
	}
	if body != nil {
		req.SetBody(body)
	}
	var resp *resty.Response
	var err error
	switch strings.ToUpper(method) {
	case "GET":
		resp, err = req.Get(rawURL)
	case "POST", "PUT":
		resp, err = req.Post(rawURL)
	case "DELETE":
		resp, err = req.Delete(rawURL)
	default:
		return exception.NewInternalServerError("unsupported vault method %s", method)
	}
	if err != nil {
		return exception.NewInternalServerError("vault 请求失败: %s", err)
	}
	if resp.IsError() {
		msg := vaultErrBody(resp)
		code := resp.StatusCode()
		switch code {
		case 404:
			return exception.NewNotFound("vault 路径不存在: %s", truncate(msg, 240))
		case 401, 403:
			if clearCacheOnAuthFail {
				b.clearTokenCache()
			}
			return exception.NewPermissionDeny("vault 鉴权失败: %s", truncate(msg, 240))
		default:
			return exception.NewInternalServerError("vault http %d: %s", code, truncate(msg, 240))
		}
	}
	if out == nil || len(resp.Bytes()) == 0 {
		return nil
	}
	if err := json.Unmarshal(resp.Bytes(), out); err != nil {
		return exception.NewInternalServerError("解析 vault 响应失败: %s", err)
	}
	return nil
}

func vaultErrBody(resp *resty.Response) string {
	if resp == nil {
		return ""
	}
	raw := strings.TrimSpace(resp.String())
	if raw == "" {
		return resp.Status()
	}
	var envelope struct {
		Errors []string `json:"errors"`
	}
	if json.Unmarshal([]byte(raw), &envelope) == nil && len(envelope.Errors) > 0 {
		return strings.Join(envelope.Errors, "; ")
	}
	return raw
}

func isVaultAuthErr(err error) bool {
	if err == nil {
		return false
	}
	if e, ok := err.(*exception.ApiException); ok {
		code := e.ErrorCode()
		return code == exception.CODE_FORBIDDEN || code == exception.CODE_UNAUTHORIZED
	}
	s := err.Error()
	return strings.Contains(s, "鉴权失败") || strings.Contains(s, "permission denied")
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "…"
}

var _ Backend = (*VaultKV2Backend)(nil)
