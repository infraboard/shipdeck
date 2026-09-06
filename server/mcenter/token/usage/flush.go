package usage

import (
	"context"
	"encoding/json"
	"strconv"
	"time"

	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"github.com/infraboard/mcube/v2/ioc/config/log"
	"github.com/infraboard/mcube/v2/ioc/config/mcron"
	goredis "github.com/infraboard/mcube/v2/ioc/config/redis"
	"github.com/redis/go-redis/v9"
	"github.com/rs/zerolog"
)

func init() {
	ioc.Controller().Registry(&Flusher{
		Cron: "@every 1m",
	})
}

// Flusher 将 dirty Redis 用量刷入 MySQL。
type Flusher struct {
	ioc.ObjectImpl
	log  *zerolog.Logger
	Cron string `json:"cron" toml:"cron" yaml:"cron" env:"MCENTER_CRED_USAGE_FLUSH_CRON"`
}

func (f *Flusher) Name() string { return AppName }

func (f *Flusher) Init() error {
	f.log = log.Sub(f.Name())
	if f.Cron == "" {
		f.Cron = "@every 1m"
	}
	_ = GetRecorder()
	if datasource.Get().AutoMigrate {
		if err := datasource.DB().AutoMigrate(&TokenUsageStats{}); err != nil {
			return err
		}
	}
	mcron.Get().AddFunc(f.Cron, func() {
		n, err := f.FlushOnce(context.Background())
		if err != nil {
			f.log.Warn().Err(err).Msg("cred usage flush failed")
			return
		}
		if n > 0 {
			f.log.Debug().Int("flushed", n).Msg("cred usage flushed")
		}
	})
	f.log.Info().Str("cron", f.Cron).Msg("credential usage flusher registered")
	return nil
}

// FlushOnce 扫描 dirty 并 UPSERT。
func (f *Flusher) FlushOnce(ctx context.Context) (int, error) {
	client := goredis.Client()
	if client == nil {
		return 0, nil
	}
	ids := make([]uint64, 0, FlushBatch)
	var cursor uint64
	for len(ids) < FlushBatch {
		keys, next, err := client.SScan(ctx, RedisDirty, cursor, "*", int64(FlushBatch)).Result()
		if err != nil {
			return 0, err
		}
		for _, k := range keys {
			id, err := strconv.ParseUint(k, 10, 64)
			if err != nil || id == 0 {
				_ = client.SRem(ctx, RedisDirty, k).Err()
				continue
			}
			ids = append(ids, id)
			if len(ids) >= FlushBatch {
				break
			}
		}
		cursor = next
		if cursor == 0 {
			break
		}
	}
	flushed := 0
	for _, id := range ids {
		if err := f.flushOne(ctx, client, id); err != nil {
			f.log.Debug().Err(err).Uint64("token_id", id).Msg("flush one failed")
			continue
		}
		_ = client.SRem(ctx, RedisDirty, strconv.FormatUint(id, 10)).Err()
		flushed++
	}
	return flushed, nil
}

func (f *Flusher) flushOne(ctx context.Context, client redis.UniversalClient, tokenID uint64) error {
	hk := HashKey(tokenID)
	rk := RecentKey(tokenID)
	m, err := client.HGetAll(ctx, hk).Result()
	if err != nil {
		return err
	}
	if len(m) == 0 {
		return nil
	}
	lines, _ := client.LRange(ctx, rk, 0, RecentCap-1).Result()
	recent := make([]RecentCall, 0, len(lines))
	for _, line := range lines {
		c, err := ParseRecentLine(line)
		if err != nil {
			continue
		}
		recent = append(recent, c)
	}
	recentJSON, _ := json.Marshal(recent)

	row := &TokenUsageStats{
		TokenID:        tokenID,
		Namespace:      m["ns"],
		Kind:           firstNonEmpty(m["kind"], "api_token"),
		RequestCount:   parseI64(m[FieldReq]),
		SuccessCount:   parseI64(m[FieldOK]),
		ErrorCount:     parseI64(m[FieldErr]),
		DenyCount:      parseI64(m[FieldDeny]),
		LastUsedIP:     m[FieldLastIP],
		LastUsedMethod: m[FieldLastMethod],
		LastUsedPath:   m[FieldLastPath],
		LastUserAgent:  m[FieldLastUA],
		RecentJSON:     string(recentJSON),
		SyncedAt:       time.Now(),
	}
	if at := m[FieldLastAt]; at != "" {
		if t, err := time.Parse(time.RFC3339, at); err == nil {
			row.LastUsedAt = &t
		}
	}
	if at := m[FieldFirstAt]; at != "" {
		if t, err := time.Parse(time.RFC3339, at); err == nil {
			row.FirstUsedAt = &t
		}
	}

	db := datasource.DBFromCtx(ctx)
	var existing TokenUsageStats
	if err := db.Where("token_id = ?", tokenID).First(&existing).Error; err == nil {
		row.RequestCount = maxI64(row.RequestCount, existing.RequestCount)
		row.SuccessCount = maxI64(row.SuccessCount, existing.SuccessCount)
		row.ErrorCount = maxI64(row.ErrorCount, existing.ErrorCount)
		row.DenyCount = maxI64(row.DenyCount, existing.DenyCount)
		if row.Namespace == "" {
			row.Namespace = existing.Namespace
		}
		if row.LastUsedAt == nil {
			row.LastUsedAt = existing.LastUsedAt
			row.LastUsedIP = existing.LastUsedIP
			row.LastUsedMethod = existing.LastUsedMethod
			row.LastUsedPath = existing.LastUsedPath
			row.LastUserAgent = existing.LastUserAgent
		}
		// 首次使用取更早
		switch {
		case row.FirstUsedAt == nil:
			row.FirstUsedAt = existing.FirstUsedAt
		case existing.FirstUsedAt != nil && existing.FirstUsedAt.Before(*row.FirstUsedAt):
			row.FirstUsedAt = existing.FirstUsedAt
		}
		if len(recent) == 0 && existing.RecentJSON != "" {
			row.RecentJSON = existing.RecentJSON
		}
	}
	return db.Save(row).Error
}

func parseI64(s string) int64 {
	if s == "" {
		return 0
	}
	v, _ := strconv.ParseInt(s, 10, 64)
	return v
}

func firstNonEmpty(vs ...string) string {
	for _, v := range vs {
		if v != "" {
			return v
		}
	}
	return ""
}
