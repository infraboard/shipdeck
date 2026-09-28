package deploystats

import (
	"context"
	"strings"

	"github.com/infraboard/mcube/v2/ioc"
)

const APP_NAME = "deploy_stats"

func GetService() Service {
	return ioc.Controller().Get(APP_NAME).(Service)
}

type Service interface {
	Catalog() *Catalog
	EnvSummary(context.Context, *EnvQuery) (*EnvStats, error)
	EnvSpaces(context.Context, *EnvQuery) (*SpaceRanking, error)
	SpaceSummary(context.Context, *SpaceQuery) (*SpaceStats, error)
	EnvCompareTrend(context.Context, *CompareQuery) (*CompareTrend, error)
	SpaceCompareTrend(context.Context, *CompareQuery) (*CompareTrend, error)
	SealDay(context.Context, string) error
	PurgeDaily(context.Context) error
	// Invalidate 清掉该环境 / 空间今天的热缓存（部署终态后调用；没有 Redis 则空操作）。
	Invalidate(ctx context.Context, environmentId, namespace string)
}

type EnvQuery struct {
	EnvironmentId string `json:"environment_id"`
	Namespace     string `json:"namespace"`
	Window        WINDOW `json:"window"`
	Sort          SORT   `json:"sort"`
}

func (r *EnvQuery) Normalize() {
	if r == nil {
		return
	}
	r.EnvironmentId = strings.TrimSpace(r.EnvironmentId)
	r.Namespace = strings.TrimSpace(r.Namespace)
	r.Window = ParseWindow(string(r.Window))
	r.Sort = ParseSort(string(r.Sort))
}

type SpaceQuery struct {
	Namespace     string `json:"namespace"`
	EnvironmentId string `json:"environment_id"`
	Window        WINDOW `json:"window"`
}

func (r *SpaceQuery) Normalize() {
	if r == nil {
		return
	}
	r.Namespace = strings.TrimSpace(r.Namespace)
	r.EnvironmentId = strings.TrimSpace(r.EnvironmentId)
	r.Window = ParseWindow(string(r.Window))
}

// COMPARE_SCOPE 对比趋势主体：环境页比空间，空间页比应用。
type COMPARE_SCOPE string

const (
	COMPARE_SPACES COMPARE_SCOPE = "spaces"
	COMPARE_APPS   COMPARE_SCOPE = "apps"
)

type CompareQuery struct {
	Scope         COMPARE_SCOPE `json:"scope"`
	EnvironmentId string        `json:"environment_id"`
	Namespace     string        `json:"namespace"`
	Window        WINDOW        `json:"window"`
	Keys          []string      `json:"keys"`
}

func (r *CompareQuery) Normalize(limit int) {
	if r == nil {
		return
	}
	r.EnvironmentId = strings.TrimSpace(r.EnvironmentId)
	r.Namespace = strings.TrimSpace(r.Namespace)
	r.Window = ParseWindow(string(r.Window))
	r.Keys = NormalizeCompareKeys(r.Keys, limit)
}

// NormalizeCompareKeys 去空、去重、截断上限（保序）。
func NormalizeCompareKeys(keys []string, limit int) []string {
	if limit <= 0 {
		limit = 5
	}
	seen := map[string]struct{}{}
	out := make([]string, 0, len(keys))
	for _, raw := range keys {
		k := strings.TrimSpace(raw)
		if k == "" {
			continue
		}
		if _, ok := seen[k]; ok {
			continue
		}
		seen[k] = struct{}{}
		out = append(out, k)
		if len(out) >= limit {
			break
		}
	}
	return out
}

// ParseCompareKeysCSV 解析 keys=a,b,c。
func ParseCompareKeysCSV(raw string) []string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil
	}
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		out = append(out, p)
	}
	return out
}
