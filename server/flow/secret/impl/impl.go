package impl

import (
	"context"
	"github.com/infraboard/shipdeck/server/flow/secret"
	"github.com/infraboard/shipdeck/server/flow/secret/storage"
	"os"
	"strings"
	"time"

	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"github.com/infraboard/mcube/v2/ioc/config/log"
	"github.com/rs/zerolog"
)

func init() {
	ioc.Controller().Registry(&SecretServiceImpl{})
}

var _ secret.Service = (*SecretServiceImpl)(nil)

type SecretServiceImpl struct {
	ioc.ObjectImpl
	log *zerolog.Logger

	// RotationAPIBase 注入给轮转 Job 的 API 前缀，禁止用户覆盖。
	RotationAPIBase string `json:"rotation_api_base" toml:"rotation_api_base" yaml:"rotation_api_base" env:"SECRET_ROTATION_API_BASE" description:"RotationAPIBase 注入给轮转 Job 的 API 前缀，禁止用户覆盖"`

	// LifecycleScanInterval 生命周期扫描周期；空则读 env SECRET_LIFECYCLE_SCAN_INTERVAL，默认 15m；0/off 关闭。
	LifecycleScanInterval string `json:"lifecycle_scan_interval" toml:"lifecycle_scan_interval" yaml:"lifecycle_scan_interval" env:"SECRET_LIFECYCLE_SCAN_INTERVAL" description:"生命周期通知扫描周期，如 15m；0 关闭"`

	// Storage 多后端配置（application 内置；vault 见 [secret.storage.vault]）。
	Storage storage.Config `json:"storage" toml:"storage" yaml:"storage"`

	store *storage.Registry
}

func (i *SecretServiceImpl) Name() string {
	return secret.AppName
}

func (i *SecretServiceImpl) Init() error {
	i.log = log.Sub(i.Name())
	if strings.TrimSpace(i.RotationAPIBase) == "" {
		i.RotationAPIBase = "/api/devops-server/v1"
	}
	backends := []storage.Backend{storage.NewApplicationBackend()}
	if i.Storage.Vault.Ready() {
		vb, err := storage.NewVaultKV2Backend(i.Storage.Vault)
		if err != nil {
			return err
		}
		if err := vb.Ping(context.Background()); err != nil {
			i.log.Warn().Err(err).Str("address", i.Storage.Vault.Address).
				Msg("vault registered but health check failed; vault secrets may fail until reachable")
		} else {
			i.log.Info().
				Str("address", i.Storage.Vault.Address).
				Str("default_engine", i.Storage.ResolveDefaultEngine()).
				Msg("vault storage backend registered")
		}
		backends = append(backends, vb)
	}
	i.store = storage.NewRegistry(i.Storage, backends...)
	if datasource.Get().AutoMigrate {
		if err := datasource.DB().AutoMigrate(
			&secret.Secret{},
			&secret.SecretVersion{},
			&secret.RotationToken{},
			&secret.NotifyLedger{},
			&secret.NotifyInbox{},
		); err != nil {
			i.log.Error().Msgf("auto migrate error, %s", err)
			return err
		}
		// 历史行空 domain → delivery（兼容研发交付入口）
		if err := datasource.DB().Model(&secret.Secret{}).
			Where("domain = '' OR domain IS NULL").
			Update("domain", secret.DOMAIN_DELIVERY).Error; err != nil {
			i.log.Error().Msgf("backfill secret domain error, %s", err)
			return err
		}
	}
	i.startLifecycleScanner()
	i.startIntegrityCheck()
	return nil
}

func (i *SecretServiceImpl) startLifecycleScanner() {
	raw := strings.TrimSpace(i.LifecycleScanInterval)
	if raw == "" {
		raw = strings.TrimSpace(os.Getenv("SECRET_LIFECYCLE_SCAN_INTERVAL"))
	}
	if raw == "" {
		raw = "15m"
	}
	if raw == "0" || strings.EqualFold(raw, "off") || strings.EqualFold(raw, "false") {
		i.log.Info().Msg("secret lifecycle scanner disabled")
		return
	}
	d, err := time.ParseDuration(raw)
	if err != nil || d <= 0 {
		i.log.Warn().Str("interval", raw).Msg("invalid SECRET_LIFECYCLE_SCAN_INTERVAL; scanner disabled")
		return
	}
	i.log.Info().Dur("interval", d).Msg("secret lifecycle scanner started")
	go func() {
		// 启动后稍延迟，避免与 AutoMigrate / 其它 Init 抢资源
		time.Sleep(20 * time.Second)
		ticker := time.NewTicker(d)
		defer ticker.Stop()
		for {
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
			res, err := i.ScanLifecycleNotifications(ctx)
			cancel()
			if err != nil {
				i.log.Warn().Err(err).Msg("lifecycle scan failed")
			} else if res != nil && res.Sent > 0 {
				i.log.Info().
					Int("scanned", res.Scanned).
					Int("sent", res.Sent).
					Int("skipped", res.Skipped).
					Msg("lifecycle scan done")
			}
			<-ticker.C
		}
	}()
}

func (i *SecretServiceImpl) materialStore() secret.MaterialStore {
	if i == nil || i.store == nil {
		return storage.NewRegistry(storage.Config{}, storage.NewApplicationBackend())
	}
	return i.store
}

func (i *SecretServiceImpl) allowedEngines() []secret.STORAGE_ENGINE {
	if i == nil || i.store == nil {
		return []secret.STORAGE_ENGINE{secret.STORAGE_APPLICATION}
	}
	raw := i.store.AllowedEngines()
	out := make([]secret.STORAGE_ENGINE, 0, len(raw))
	for _, e := range raw {
		out = append(out, secret.STORAGE_ENGINE(e))
	}
	return out
}

// compensateVaultWrite DB 提交失败时清理刚写入的 Vault 数据，避免「有密文无元数据」孤儿。
// newPath=true：整 path Delete（创建场景）；否则仅 Destroy 指定 backend_version（更新场景）。
func (i *SecretServiceImpl) compensateVaultWrite(ctx context.Context, eng secret.STORAGE_ENGINE, ref string, backendVersion int, newPath bool) {
	if secret.NormalizeStorageEngine(eng) != secret.STORAGE_VAULT {
		return
	}
	ref = strings.TrimSpace(ref)
	if ref == "" {
		return
	}
	be, err := i.materialStore().Get(string(secret.STORAGE_VAULT))
	if err != nil {
		return
	}
	var compErr error
	if newPath {
		compErr = be.Delete(ctx, ref)
	} else if backendVersion > 0 {
		compErr = be.DestroySpecificVersions(ctx, ref, []int{backendVersion})
	}
	if compErr != nil {
		i.log.Warn().Err(compErr).
			Str("engine_ref", ref).
			Int("backend_version", backendVersion).
			Bool("new_path", newPath).
			Msg("vault write compensation failed; orphan may remain")
		return
	}
	i.log.Info().
		Str("engine_ref", ref).
		Int("backend_version", backendVersion).
		Bool("new_path", newPath).
		Msg("vault write compensated after DB failure")
}

func (i *SecretServiceImpl) applyDefaultStorageEngine(sp *secret.StoragePolicy) {
	if sp == nil {
		return
	}
	if strings.TrimSpace(string(sp.Engine)) == "" {
		sp.Engine = secret.STORAGE_ENGINE(i.materialStore().DefaultEngine())
	}
}

func (i *SecretServiceImpl) SecretCatalog() *secret.SecretCatalog {
	st := i.StorageStatus(context.Background(), false)
	return secret.DefaultSecretCatalog(secret.CatalogOptions{
		DefaultEngine:   secret.STORAGE_ENGINE(st.DefaultEngine),
		VaultConfigured: st.VaultConfigured,
		VaultEnabled:    st.VaultEnabled,
		VaultHealthy:    st.VaultHealthy,
		VaultAddress:    st.VaultAddress,
	})
}

func (i *SecretServiceImpl) StorageStatus(ctx context.Context, refresh bool) *secret.StorageStatus {
	cfg := i.Storage
	engines := []string{storage.EngineApplication}
	if i.store != nil {
		cfg = i.store.Config()
		engines = i.store.AllowedEngines()
	}
	out := &secret.StorageStatus{
		DefaultEngine:   i.materialStore().DefaultEngine(),
		Engines:         engines,
		VaultConfigured: cfg.Vault.Ready(),
		VaultEnabled:    i.materialStore().Enabled(storage.EngineVault),
		VaultAddress:    storage.PublicVaultAddress(cfg.Vault.Address),
	}
	if !out.VaultEnabled {
		return out
	}
	be, err := i.materialStore().Get(storage.EngineVault)
	if err != nil {
		out.VaultMessage = err.Error()
		return out
	}
	vb, ok := be.(*storage.VaultKV2Backend)
	if !ok {
		out.VaultHealthy = true
		return out
	}
	if refresh {
		_ = vb.Ping(ctx)
	}
	h := vb.Health()
	out.VaultHealthy = h.OK
	out.VaultMessage = h.Error
	if !h.CheckedAt.IsZero() {
		t := h.CheckedAt
		out.VaultCheckedAt = &t
	}
	if h.Address != "" {
		out.VaultAddress = h.Address
	}
	return out
}
