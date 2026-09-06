package token

import (
	"context"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"golang.org/x/sync/singleflight"
)

const defaultValidateCacheTTL = 5 * time.Second

type validateCacheEntry struct {
	tk      *Token
	expires time.Time
}

var (
	validateCache    sync.Map // key: sha256(access_token) -> *validateCacheEntry
	validateFlight   singleflight.Group
	validateVersion  atomic.Uint64
	validateCacheTTL = defaultValidateCacheTTL
)

// CachedValidate 进程内短 TTL + singleflight，合并前端并发请求的重复 Token 校验。
// 写路径（登出 / 吊销 / 切空间 / 轮换）必须调用 InvalidateValidateCache*。
func CachedValidate(ctx context.Context, accessToken string, load func(context.Context) (*Token, error)) (*Token, error) {
	accessToken = strings.TrimSpace(accessToken)
	if accessToken == "" || load == nil {
		if load == nil {
			return nil, nil
		}
		return load(ctx)
	}
	key := HashAccessToken(accessToken)
	if tk, ok := lookupValidateCache(key); ok {
		return tk, nil
	}

	v, err, _ := validateFlight.Do(key, func() (any, error) {
		if tk, ok := lookupValidateCache(key); ok {
			return tk, nil
		}
		// 首个请求取消不应连坐同 key 的并发等待者
		ver := validateVersion.Load()
		tk, err := load(context.WithoutCancel(ctx))
		if err != nil {
			return nil, err
		}
		// 加载期间若已登出/吊销，禁止把旧快照写回缓存
		if validateVersion.Load() == ver {
			storeValidateCache(key, tk)
		}
		return tk, nil
	})
	if err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return v.(*Token).Clone(), nil
}

func lookupValidateCache(key string) (*Token, bool) {
	raw, ok := validateCache.Load(key)
	if !ok {
		return nil, false
	}
	ent := raw.(*validateCacheEntry)
	if time.Now().Before(ent.expires) {
		return ent.tk.Clone(), true
	}
	validateCache.Delete(key)
	return nil, false
}

func storeValidateCache(key string, tk *Token) {
	if tk == nil {
		return
	}
	now := time.Now()
	exp := now.Add(validateCacheTTL)
	if tk.AccessTokenExpiredAt != nil && tk.AccessTokenExpiredAt.Before(exp) {
		exp = *tk.AccessTokenExpiredAt
	}
	if !exp.After(now) {
		return
	}
	validateCache.Store(key, &validateCacheEntry{
		tk:      tk.Clone(),
		expires: exp,
	})
}

// InvalidateValidateCache 按明文 Access Token 失效（登出、切空间）。
func InvalidateValidateCache(accessToken string) {
	accessToken = strings.TrimSpace(accessToken)
	if accessToken == "" {
		return
	}
	InvalidateValidateCacheByHash(HashAccessToken(accessToken))
}

// InvalidateValidateCacheByHash 按已存储哈希失效（凭证吊销 / 轮换）。
func InvalidateValidateCacheByHash(hashes ...string) {
	deleted := false
	for _, h := range hashes {
		h = strings.TrimSpace(h)
		if h == "" {
			continue
		}
		validateCache.Delete(h)
		deleted = true
	}
	if deleted {
		validateVersion.Add(1)
	}
}

// InvalidateValidateCacheForToken 按 Token 上的明文或哈希一并失效。
func InvalidateValidateCacheForToken(tk *Token) {
	if tk == nil {
		return
	}
	hashes := []string{tk.AccessTokenHash, tk.PrevAccessTokenHash}
	if tk.AccessToken != "" && !IsHashedAccessTokenPlaceholder(tk.AccessToken) {
		hashes = append(hashes, HashAccessToken(tk.AccessToken))
	}
	InvalidateValidateCacheByHash(hashes...)
}
