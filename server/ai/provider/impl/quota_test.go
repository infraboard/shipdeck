package impl

import (
	"context"
	"errors"
	"testing"

	"github.com/infraboard/shipdeck/server/ai/provider"
)

func TestMemoryQuotaRPM(t *testing.T) {
	q := newMemoryQuota(provider.QuotaPolicy{})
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
	// 另一空间不受影响
	r3, err := q.begin(ctx, "ns2", "u1", 100, pol)
	if err != nil {
		t.Fatal(err)
	}
	r3(-1)
}

func TestMemoryQuotaInflightReleaseOnFail(t *testing.T) {
	q := newMemoryQuota(provider.QuotaPolicy{})
	ctx := context.Background()
	pol := provider.QuotaPolicy{MaxInflightPerSpace: 1, SpaceDailyTokens: 10000}
	r1, err := q.begin(ctx, "ns", "u", 100, pol)
	if err != nil {
		t.Fatal(err)
	}
	_, err = q.begin(ctx, "ns", "u", 100, pol)
	if !errors.Is(err, provider.ErrQuotaExceeded) {
		t.Fatalf("want inflight exceed, got %v", err)
	}
	r1(-1) // 失败释放，不计日 token
	r2, err := q.begin(ctx, "ns", "u", 100, pol)
	if err != nil {
		t.Fatal(err)
	}
	r2(0) // 用估算计入
	if q.space["ns"].dayTokens != 100 {
		t.Fatalf("dayTokens=%d want 100", q.space["ns"].dayTokens)
	}
}
