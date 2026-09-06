package storage

import (
	"context"
	"strings"

	"github.com/infraboard/mcube/v2/ioc/config/application"
)

// ApplicationBackend 平台 encrypt_key 加密后由 Service 写入 MySQL。
type ApplicationBackend struct{}

func NewApplicationBackend() *ApplicationBackend { return &ApplicationBackend{} }

func (b *ApplicationBackend) Engine() string { return EngineApplication }

func (b *ApplicationBackend) EnsureRef(in RefInput) (string, error) {
	return strings.TrimSpace(in.EngineRef), nil
}

func (b *ApplicationBackend) Put(_ context.Context, ref string, plaintext []byte, _ PutOptions) (*PutResult, error) {
	plain := string(plaintext)
	if plain == "" {
		return &PutResult{Ref: ref, Ciphertext: "", BackendVersion: 0}, nil
	}
	cipher, err := application.Get().EncryptString(plain)
	if err != nil {
		return nil, err
	}
	return &PutResult{Ref: ref, Ciphertext: cipher, BackendVersion: 0}, nil
}

func (b *ApplicationBackend) Get(_ context.Context, _ string, ciphertext string, _ GetOptions) ([]byte, error) {
	ciphertext = strings.TrimSpace(ciphertext)
	if ciphertext == "" {
		return []byte{}, nil
	}
	plain, err := application.Get().DecryptString(ciphertext)
	if err != nil {
		return nil, err
	}
	return []byte(plain), nil
}

func (b *ApplicationBackend) Delete(context.Context, string) error { return nil }

func (b *ApplicationBackend) DestroyVersions(context.Context, string, int) error { return nil }

func (b *ApplicationBackend) DestroySpecificVersions(context.Context, string, []int) error {
	return nil
}

func (b *ApplicationBackend) ConfigureRetention(context.Context, string, int) error { return nil }

func EncodeApplication(plain string) (string, error) {
	if plain == "" {
		return "", nil
	}
	return application.Get().EncryptString(plain)
}

func DecodeApplication(cipher string) (string, error) {
	if strings.TrimSpace(cipher) == "" {
		return "", nil
	}
	return application.Get().DecryptString(cipher)
}

var _ Backend = (*ApplicationBackend)(nil)
