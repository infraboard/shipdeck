package usage

import (
	"context"
	"encoding/json"
	"time"

	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"github.com/infraboard/mcube/v2/ioc/config/redis"
	goredis "github.com/redis/go-redis/v9"
)

// DescribeUsage Redis 优先，与 DB merge（计数取 max；last_* 取较新；first_* 取更早）。
func DescribeUsage(ctx context.Context, tokenID uint64) (*UsageView, error) {
	if tokenID == 0 {
		return &UsageView{UsageStatus: UsageStatusNeverUsed, Recent: []RecentCall{}}, nil
	}
	hot := readRedis(ctx, tokenID)
	cold := readDB(ctx, tokenID)
	return mergeUsage(tokenID, hot, cold), nil
}

// BatchLastUsed 批量 last_used：DB + Redis Pipeline 取较新（列表近实时）。
func BatchLastUsed(ctx context.Context, tokenIDs []uint64) map[uint64]*time.Time {
	out := map[uint64]*time.Time{}
	if len(tokenIDs) == 0 {
		return out
	}
	var rows []TokenUsageStats
	if err := datasource.DBFromCtx(ctx).
		Select("token_id", "last_used_at", "first_used_at").
		Where("token_id IN ?", tokenIDs).
		Find(&rows).Error; err == nil {
		for i := range rows {
			if rows[i].LastUsedAt != nil {
				t := rows[i].LastUsedAt.UTC()
				out[rows[i].TokenID] = &t
			}
		}
	}

	client := redis.Client()
	if client == nil {
		return out
	}
	pipe := client.Pipeline()
	cmds := make(map[uint64]*goredis.StringCmd, len(tokenIDs))
	for _, id := range tokenIDs {
		if id == 0 {
			continue
		}
		cmds[id] = pipe.HGet(ctx, HashKey(id), FieldLastAt)
	}
	_, _ = pipe.Exec(ctx)
	for id, cmd := range cmds {
		if cmd == nil {
			continue
		}
		at, err := cmd.Result()
		if err != nil || at == "" {
			continue
		}
		t, ok := ParseTimeRFC3339(at)
		if !ok {
			continue
		}
		t = t.UTC()
		if prev, exists := out[id]; !exists || prev == nil || t.After(*prev) {
			tt := t
			out[id] = &tt
		}
	}
	return out
}

// BatchFirstUsed 批量 first_used（DB + Redis，取更早）。
func BatchFirstUsed(ctx context.Context, tokenIDs []uint64) map[uint64]*time.Time {
	out := map[uint64]*time.Time{}
	if len(tokenIDs) == 0 {
		return out
	}
	var rows []TokenUsageStats
	if err := datasource.DBFromCtx(ctx).
		Select("token_id", "first_used_at").
		Where("token_id IN ?", tokenIDs).
		Find(&rows).Error; err == nil {
		for i := range rows {
			if rows[i].FirstUsedAt != nil {
				t := rows[i].FirstUsedAt.UTC()
				out[rows[i].TokenID] = &t
			}
		}
	}
	client := redis.Client()
	if client == nil {
		return out
	}
	pipe := client.Pipeline()
	cmds := make(map[uint64]*goredis.StringCmd, len(tokenIDs))
	for _, id := range tokenIDs {
		if id == 0 {
			continue
		}
		cmds[id] = pipe.HGet(ctx, HashKey(id), FieldFirstAt)
	}
	_, _ = pipe.Exec(ctx)
	for id, cmd := range cmds {
		if cmd == nil {
			continue
		}
		at, err := cmd.Result()
		if err != nil || at == "" {
			continue
		}
		t, ok := ParseTimeRFC3339(at)
		if !ok {
			continue
		}
		t = t.UTC()
		if prev, exists := out[id]; !exists || prev == nil || t.Before(*prev) {
			tt := t
			out[id] = &tt
		}
	}
	return out
}

func readRedis(ctx context.Context, tokenID uint64) *UsageView {
	client := redis.Client()
	if client == nil {
		return nil
	}
	m, err := client.HGetAll(ctx, HashKey(tokenID)).Result()
	if err != nil || len(m) == 0 {
		return nil
	}
	v := &UsageView{
		TokenID:        tokenID,
		Namespace:      m["ns"],
		Kind:           firstNonEmpty(m["kind"], "api_token"),
		RequestCount:   parseI64(m[FieldReq]),
		SuccessCount:   parseI64(m[FieldOK]),
		ErrorCount:     parseI64(m[FieldErr]),
		DenyCount:      parseI64(m[FieldDeny]),
		FirstUsedAt:    m[FieldFirstAt],
		LastUsedAt:     m[FieldLastAt],
		LastUsedIP:     m[FieldLastIP],
		LastUsedMethod: m[FieldLastMethod],
		LastUsedPath:   m[FieldLastPath],
		LastUserAgent:  m[FieldLastUA],
		Source:         "redis",
	}
	lines, _ := client.LRange(ctx, RecentKey(tokenID), 0, RecentCap-1).Result()
	for _, line := range lines {
		c, err := ParseRecentLine(line)
		if err != nil {
			continue
		}
		v.Recent = append(v.Recent, c)
	}
	return v
}

func readDB(ctx context.Context, tokenID uint64) *UsageView {
	row := &TokenUsageStats{}
	err := datasource.DBFromCtx(ctx).Where("token_id = ?", tokenID).First(row).Error
	if err != nil {
		return nil
	}
	v := &UsageView{
		TokenID:        row.TokenID,
		Namespace:      row.Namespace,
		Kind:           row.Kind,
		RequestCount:   row.RequestCount,
		SuccessCount:   row.SuccessCount,
		ErrorCount:     row.ErrorCount,
		DenyCount:      row.DenyCount,
		LastUsedIP:     row.LastUsedIP,
		LastUsedMethod: row.LastUsedMethod,
		LastUsedPath:   row.LastUsedPath,
		LastUserAgent:  row.LastUserAgent,
		Source:         "db",
		SyncedAt:       FormatTime(row.SyncedAt),
	}
	if row.FirstUsedAt != nil {
		v.FirstUsedAt = FormatTime(*row.FirstUsedAt)
	}
	if row.LastUsedAt != nil {
		v.LastUsedAt = FormatTime(*row.LastUsedAt)
	}
	if row.RecentJSON != "" && row.RecentJSON != "null" {
		_ = json.Unmarshal([]byte(row.RecentJSON), &v.Recent)
	}
	return v
}

func mergeUsage(tokenID uint64, hot, cold *UsageView) *UsageView {
	now := time.Now().UTC()
	if hot == nil && cold == nil {
		return &UsageView{
			TokenID:     tokenID,
			Source:      "empty",
			UsageStatus: UsageStatusNeverUsed,
			Recent:      []RecentCall{},
		}
	}
	if hot == nil {
		cold.UsageStatus = ClassifyUsageStatus(parsePtr(cold.LastUsedAt), now)
		return cold
	}
	if cold == nil {
		hot.UsageStatus = ClassifyUsageStatus(parsePtr(hot.LastUsedAt), now)
		return hot
	}
	out := &UsageView{
		TokenID:        tokenID,
		Namespace:      firstNonEmpty(hot.Namespace, cold.Namespace),
		Kind:           firstNonEmpty(hot.Kind, cold.Kind),
		RequestCount:   maxI64(hot.RequestCount, cold.RequestCount),
		SuccessCount:   maxI64(hot.SuccessCount, cold.SuccessCount),
		ErrorCount:     maxI64(hot.ErrorCount, cold.ErrorCount),
		DenyCount:      maxI64(hot.DenyCount, cold.DenyCount),
		FirstUsedAt:    EarlierTime(hot.FirstUsedAt, cold.FirstUsedAt),
		LastUsedIP:     cold.LastUsedIP,
		LastUsedMethod: cold.LastUsedMethod,
		LastUsedPath:   cold.LastUsedPath,
		LastUserAgent:  cold.LastUserAgent,
		LastUsedAt:     cold.LastUsedAt,
		Recent:         cold.Recent,
		SyncedAt:       cold.SyncedAt,
		Source:         "merge",
	}
	if hot.LastUsedAt != "" && (cold.LastUsedAt == "" || hot.LastUsedAt >= cold.LastUsedAt) {
		out.LastUsedAt = hot.LastUsedAt
		out.LastUsedIP = hot.LastUsedIP
		out.LastUsedMethod = hot.LastUsedMethod
		out.LastUsedPath = hot.LastUsedPath
		out.LastUserAgent = hot.LastUserAgent
	}
	if len(hot.Recent) > 0 {
		out.Recent = hot.Recent
	}
	out.UsageStatus = ClassifyUsageStatus(parsePtr(out.LastUsedAt), now)
	return out
}

func parsePtr(s string) *time.Time {
	t, ok := ParseTimeRFC3339(s)
	if !ok {
		return nil
	}
	t = t.UTC()
	return &t
}

func maxI64(a, b int64) int64 {
	if a > b {
		return a
	}
	return b
}
