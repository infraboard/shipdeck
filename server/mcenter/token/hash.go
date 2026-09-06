package token

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"time"
)

const (
	accessTokenHashedPrefix = "hashed:"
	// PrevAccessTokenGrace 轮换后旧 Key 宽限期。
	PrevAccessTokenGrace = 24 * time.Hour
)

// HashAccessToken 对明文 Access Token 做 SHA-256 hex。
func HashAccessToken(plain string) string {
	sum := sha256.Sum256([]byte(strings.TrimSpace(plain)))
	return hex.EncodeToString(sum[:])
}

// IsHashedAccessTokenPlaceholder 判断 access_token 列是否为哈希占位。
func IsHashedAccessTokenPlaceholder(v string) bool {
	return strings.HasPrefix(strings.TrimSpace(v), accessTokenHashedPrefix)
}

// SealAccessTokenForStorage 将当前明文 AccessToken 转为哈希存储；返回明文供一次回显。
// 会话 Token 勿调用。
func (t *Token) SealAccessTokenForStorage() string {
	if t == nil {
		return ""
	}
	plain := strings.TrimSpace(t.AccessToken)
	if plain == "" || IsHashedAccessTokenPlaceholder(plain) {
		return ""
	}
	h := HashAccessToken(plain)
	t.AccessTokenHash = h
	// 占位保证 uniqueIndex，不可作为 Bearer 使用
	prefix := h
	if len(prefix) > 16 {
		prefix = prefix[:16]
	}
	t.AccessToken = accessTokenHashedPrefix + prefix
	return plain
}

// MatchAccessToken 校验入站明文是否匹配主哈希、旧哈希（宽限期内）或遗留明文列。
func (t *Token) MatchAccessToken(plain string) bool {
	if t == nil {
		return false
	}
	plain = strings.TrimSpace(plain)
	if plain == "" {
		return false
	}
	h := HashAccessToken(plain)
	if strings.TrimSpace(t.AccessTokenHash) != "" && t.AccessTokenHash == h {
		return true
	}
	if strings.TrimSpace(t.PrevAccessTokenHash) != "" && t.PrevAccessTokenHash == h {
		if t.PrevAccessTokenValidUntil != nil && time.Now().Before(*t.PrevAccessTokenValidUntil) {
			return true
		}
	}
	if !IsHashedAccessTokenPlaceholder(t.AccessToken) && t.AccessToken == plain {
		return true
	}
	return false
}
