package secret

import "context"

// StorageBackend 已迁移至 secret/storage.Backend；保留别名以免外部引用断裂。
// Deprecated: 使用 storage.Backend。
type StorageBackend interface {
	Put(ctx context.Context, ref string, plaintext []byte) error
	Get(ctx context.Context, ref string) ([]byte, error)
	Delete(ctx context.Context, ref string) error
}
