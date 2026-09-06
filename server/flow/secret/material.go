package secret

import (
	"context"
	"strings"

	"github.com/infraboard/shipdeck/server/flow/secret/storage"

	"github.com/infraboard/mcube/v2/exception"
)

// MaterialStore 由 Service 注入的存储注册表抽象。
type MaterialStore interface {
	DefaultEngine() string
	Enabled(engine string) bool
	Get(engine string) (storage.Backend, error)
}

// WriteMaterial 将明文写入声明引擎，并更新 sec 行内敏感字段。
func WriteMaterial(ctx context.Context, store MaterialStore, sec *Secret, plaintext string) error {
	if sec == nil {
		return exception.NewBadRequest("secret is required")
	}
	if IsReferenceKind(sec.SecretKind) {
		sec.SecretValue = ""
		if sec.EncryptType == "" {
			sec.EncryptType = EncryptTypeApp
		}
		return nil
	}

	sec.StoragePolicy.Normalize()
	engine := NormalizeStorageEngine(sec.StoragePolicy.Engine)
	if engine == "" {
		engine = STORAGE_APPLICATION
		sec.StoragePolicy.Engine = STORAGE_APPLICATION
	}

	plain := plaintext
	if strings.TrimSpace(plain) == "" {
		if NormalizeStatus(sec.SecretStatus.Status) == STATUS_PENDING {
			sec.SecretValue = ""
			if sec.EncryptType == "" {
				sec.EncryptType = encryptTypeFor(engine)
			}
			return nil
		}
		return exception.NewBadRequest("secret_value is required")
	}

	be, err := resolveBackend(store, string(engine))
	if err != nil {
		return err
	}

	ref, err := be.EnsureRef(storage.RefInput{
		Namespace: sec.Namespace,
		SecretID:  sec.Id,
		EngineRef: sec.StoragePolicy.EngineRef,
	})
	if err != nil {
		return err
	}
	sec.StoragePolicy.EngineRef = ref

	res, err := be.Put(ctx, ref, []byte(plain), storage.PutOptions{
		Meta: map[string]string{
			"secret_id": sec.Id,
			"namespace": sec.Namespace,
			"domain":    string(NormalizeDomain(sec.Domain)),
		},
		MaxVersions: sec.StoragePolicy.MaxVersions,
	})
	if err != nil {
		return err
	}
	sec.LastBackendVersion = 0
	if res != nil {
		sec.LastBackendVersion = res.BackendVersion
	}
	switch engine {
	case STORAGE_APPLICATION:
		sec.SecretValue = res.Ciphertext
		sec.EncryptType = EncryptTypeApp
	case STORAGE_VAULT:
		sec.SecretValue = ""
		sec.EncryptType = string(STORAGE_VAULT)
		if res != nil && res.Ref != "" {
			sec.StoragePolicy.EngineRef = res.Ref
		}
	default:
		return exception.NewBadRequest("存储引擎 %s 尚未对接", engine)
	}
	return nil
}

// ReadMaterial 按引擎取出明文，写入 sec.SecretValue。
func ReadMaterial(ctx context.Context, store MaterialStore, sec *Secret) error {
	if sec == nil {
		return nil
	}
	sec.StoragePolicy.Normalize()
	engine := NormalizeStorageEngine(sec.StoragePolicy.Engine)
	if engine == "" {
		engine = STORAGE_APPLICATION
	}

	be, err := resolveBackend(store, string(engine))
	if err != nil {
		return err
	}
	plain, err := be.Get(ctx, sec.StoragePolicy.EngineRef, sec.SecretValue, storage.GetOptions{})
	if err != nil {
		return err
	}
	sec.SecretValue = string(plain)
	return nil
}

func resolveBackend(store MaterialStore, engine string) (storage.Backend, error) {
	if store != nil {
		return store.Get(engine)
	}
	if NormalizeStorageEngine(STORAGE_ENGINE(engine)) == STORAGE_APPLICATION || strings.TrimSpace(engine) == "" {
		return storage.NewApplicationBackend(), nil
	}
	return nil, exception.NewBadRequest("存储引擎 %s 尚未对接", engine)
}

func encryptTypeFor(engine STORAGE_ENGINE) string {
	switch NormalizeStorageEngine(engine) {
	case STORAGE_VAULT:
		return string(STORAGE_VAULT)
	default:
		return EncryptTypeApp
	}
}

// HasMaterial 判断是否已有可启用的敏感值（不解密）。
func HasMaterial(sec *Secret) bool {
	if sec == nil || IsReferenceKind(sec.SecretKind) {
		return false
	}
	engine := NormalizeStorageEngine(sec.StoragePolicy.Engine)
	switch engine {
	case STORAGE_VAULT:
		// pending 可预分配 engine_ref，不能据此判定已有敏感值
		if NormalizeStatus(sec.SecretStatus.Status) == STATUS_PENDING {
			return false
		}
		return strings.TrimSpace(sec.StoragePolicy.EngineRef) != ""
	default:
		v := strings.TrimSpace(sec.SecretValue)
		return v != "" && v != MaskedValue
	}
}
