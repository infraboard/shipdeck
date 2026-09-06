package authz

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"github.com/infraboard/shipdeck/server/mcenter/token"

	"golang.org/x/sync/singleflight"
)

const defaultEffectiveAuthzTTL = 30 * time.Second

type effectiveCacheEntry struct {
	value   *EffectiveAuthz
	expires time.Time
	version uint64
}

type effectiveAuthzLoader func(context.Context, *token.Token, string) (*EffectiveAuthz, error)

var (
	effectiveCache   sync.Map // key: "uid:ns" -> *effectiveCacheEntry
	effectiveFlight  singleflight.Group
	effectiveVersion atomic.Uint64
	effectiveTTL     = defaultEffectiveAuthzTTL
)

// InvalidateEffectiveAuthzCache 写路径（Policy / 角色能力 / 角色启用态变更）后 bump，使缓存立即失效。
func InvalidateEffectiveAuthzCache() {
	effectiveVersion.Add(1)
}

// ResolveEffectiveAuthzCached 带进程内 TTL 的有效授权解析；miss 时 singleflight 合并并发加载。
func ResolveEffectiveAuthzCached(ctx context.Context, tk *token.Token, ns string) (*EffectiveAuthz, error) {
	return cachedEffectiveAuthz(ctx, tk, ns, ResolveEffectiveAuthz)
}

func cachedEffectiveAuthz(ctx context.Context, tk *token.Token, ns string, load effectiveAuthzLoader) (*EffectiveAuthz, error) {
	if tk == nil {
		return load(ctx, tk, ns)
	}
	if ns == "" {
		ns = tk.CurrentNamespace()
	}
	key := fmt.Sprintf("%d:%s", tk.UserId, ns)
	ver := effectiveVersion.Load()
	if out, ok := lookupEffective(key, ver); ok {
		return out, nil
	}

	v, err, _ := effectiveFlight.Do(key, func() (any, error) {
		if out, ok := lookupEffective(key, ver); ok {
			return out, nil
		}
		out, err := load(context.WithoutCancel(ctx), tk, ns)
		if err != nil {
			return nil, err
		}
		effectiveCache.Store(key, &effectiveCacheEntry{
			value:   cloneEffective(out),
			expires: time.Now().Add(effectiveTTL),
			version: ver,
		})
		return out, nil
	})
	if err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return cloneEffective(v.(*EffectiveAuthz)), nil
}

func lookupEffective(key string, ver uint64) (*EffectiveAuthz, bool) {
	raw, ok := effectiveCache.Load(key)
	if !ok {
		return nil, false
	}
	ent := raw.(*effectiveCacheEntry)
	if ent.version == ver && time.Now().Before(ent.expires) {
		return cloneEffective(ent.value), true
	}
	return nil, false
}

func cloneEffective(in *EffectiveAuthz) *EffectiveAuthz {
	if in == nil {
		return &EffectiveAuthz{}
	}
	out := *in
	out.Roles = append([]string{}, in.Roles...)
	out.RoleIds = append([]uint64{}, in.RoleIds...)
	out.Permissions = append([]string{}, in.Permissions...)
	if in.RoleDetails != nil {
		out.RoleDetails = make([]RoleBrief, len(in.RoleDetails))
		for i, d := range in.RoleDetails {
			out.RoleDetails[i] = d
			if d.ExpiredAt != nil {
				t := *d.ExpiredAt
				out.RoleDetails[i].ExpiredAt = &t
			}
		}
	}
	if in.UIActions != nil {
		out.UIActions = make(map[string]bool, len(in.UIActions))
		for k, v := range in.UIActions {
			out.UIActions[k] = v
		}
	}
	if in.MenuTree != nil {
		out.MenuTree = append([]*MenuSystem{}, in.MenuTree...)
	}
	return &out
}
