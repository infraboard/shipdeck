package deployunit

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
)

const validationTokenTTL = 15 * time.Minute

type validationEntry struct {
	UnitID    string
	Hash      string
	ExpiresAt time.Time
}

var (
	validationMu    sync.Mutex
	validationStore = map[string]validationEntry{}
)

func hashWorkloadPayload(unitID, mode string, docs []WorkloadManifestDoc) string {
	h := sha256.New()
	h.Write([]byte(strings.TrimSpace(unitID)))
	h.Write([]byte("|"))
	h.Write([]byte(strings.ToLower(strings.TrimSpace(mode))))
	for _, d := range docs {
		h.Write([]byte("|"))
		h.Write([]byte(strings.TrimSpace(d.Kind)))
		h.Write([]byte(":"))
		h.Write([]byte(strings.TrimSpace(d.YAML)))
	}
	return hex.EncodeToString(h.Sum(nil))
}

func IssueValidationToken(unitID, hash string) (string, time.Time) {
	return issueValidationToken(unitID, hash)
}

func issueValidationToken(unitID, hash string) (string, time.Time) {
	validationMu.Lock()
	defer validationMu.Unlock()
	purgeExpiredLocked()
	token := uuid.NewString()
	exp := time.Now().Add(validationTokenTTL)
	validationStore[token] = validationEntry{
		UnitID:    unitID,
		Hash:      hash,
		ExpiresAt: exp,
	}
	return token, exp
}

func ConsumeValidationToken(unitID, token, hash string) error {
	return consumeValidationToken(unitID, token, hash)
}

func HashWorkloadPayload(unitID, mode string, docs []WorkloadManifestDoc) string {
	return hashWorkloadPayload(unitID, mode, docs)
}

func consumeValidationToken(unitID, token, hash string) error {
	validationMu.Lock()
	defer validationMu.Unlock()
	purgeExpiredLocked()
	entry, ok := validationStore[token]
	if !ok {
		return fmt.Errorf("validation_token 无效或已过期，请重新校验")
	}
	delete(validationStore, token)
	if entry.UnitID != unitID {
		return fmt.Errorf("validation_token 与部署单元不匹配")
	}
	if entry.Hash != hash {
		return fmt.Errorf("配置已变更，请重新校验后再保存")
	}
	if time.Now().After(entry.ExpiresAt) {
		return fmt.Errorf("validation_token 已过期，请重新校验")
	}
	return nil
}

func purgeExpiredLocked() {
	now := time.Now()
	for k, v := range validationStore {
		if now.After(v.ExpiresAt) {
			delete(validationStore, k)
		}
	}
}
