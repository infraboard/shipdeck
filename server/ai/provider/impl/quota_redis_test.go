package impl

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/infraboard/shipdeck/server/ai/provider"
	"github.com/redis/go-redis/v9"
)

func testRedisQuota(t *testing.T, pol provider.QuotaPolicy) *redisQuota {
	t.Helper()
	mr := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	t.Cleanup(func() { _ = rdb.Close() })
	return newRedisQuota(rdb, pol)
}

func TestRedisQuotaRPM(t *testing.T) {
	q := testRedisQuota(t, provider.QuotaPolicy{})
	ctx := context.Background()
	pol := provider.QuotaPolicy{SpaceRPM: 2}
	r1, err := q.begin(ctx, "ns1", "u1", 100, pol)
	if err != nil {
		t.Fatal(err)
	}
	r1(50)
	r2, err := q.begin(ctx, "ns1", "u1", 100, pol)
	if err != nil {
		t.Fatal(err)
	}
	r2(50)
	_, err = q.begin(ctx, "ns1", "u1", 100, pol)
	if !errors.Is(err, provider.ErrQuotaExceeded) {
		t.Fatalf("want ErrQuotaExceeded, got %v", err)
	}
	r3, err := q.begin(ctx, "ns2", "u1", 100, pol)
	if err != nil {
		t.Fatal(err)
	}
	r3(-1)
}

func TestRedisQuotaInflightAndDaily(t *testing.T) {
	q := testRedisQuota(t, provider.QuotaPolicy{})
	ctx := context.Background()
	pol := provider.QuotaPolicy{
		MaxInflightPerSpace: 1,
		SpaceDailyTokens:    10000,
	}
	r1, err := q.begin(ctx, "ns", "u", 100, pol)
	if err != nil {
		t.Fatal(err)
	}
	_, err = q.begin(ctx, "ns", "u", 100, pol)
	if !errors.Is(err, provider.ErrQuotaExceeded) {
		t.Fatalf("want inflight exceed, got %v", err)
	}
	r1(-1)
	r2, err := q.begin(ctx, "ns", "u", 100, pol)
	if err != nil {
		t.Fatal(err)
	}
	r2(0)
	dayKey := time.Now().UTC().Format("20060102")
	day, err := q.rdb.Get(ctx, aiLLMKeyDay("ns", dayKey)).Int()
	if err != nil {
		t.Fatal(err)
	}
	if day != 100 {
		t.Fatalf("dayTokens=%d want 100", day)
	}
}
