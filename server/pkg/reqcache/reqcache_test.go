package reqcache_test

import (
	"context"
	"testing"

	"github.com/infraboard/shipdeck/server/pkg/reqcache"
)

func TestMemoWithoutOpenAlwaysRuns(t *testing.T) {
	calls := 0
	fn := func() (string, error) { calls++; return "v", nil }
	for i := 0; i < 3; i++ {
		if got, err := reqcache.Memo(context.Background(), "k", fn); err != nil || got != "v" {
			t.Fatalf("unexpected result %q %v", got, err)
		}
	}
	if calls != 3 {
		t.Fatalf("expected fn to run every time without an open cache, got %d", calls)
	}
}

func TestMemoDedupsWithinRequest(t *testing.T) {
	ctx := reqcache.Open(context.Background())
	calls := 0
	fn := func() (int, error) { calls++; return 7, nil }
	for i := 0; i < 5; i++ {
		got, err := reqcache.Memo(ctx, reqcache.Join("env", "e1"), fn)
		if err != nil || got != 7 {
			t.Fatalf("unexpected result %d %v", got, err)
		}
	}
	if calls != 1 {
		t.Fatalf("expected 1 underlying call, got %d", calls)
	}
}

func TestMemoIsolatesByKey(t *testing.T) {
	ctx := reqcache.Open(context.Background())
	calls := map[string]int{}
	for _, id := range []string{"e1", "e2", "e1", "e2", "e1"} {
		key := reqcache.Join("env", id)
		got, err := reqcache.Memo(ctx, key, func() (string, error) { calls[id]++; return id, nil })
		if err != nil || got != id {
			t.Fatalf("unexpected result %q %v", got, err)
		}
	}
	if calls["e1"] != 1 || calls["e2"] != 1 {
		t.Fatalf("expected one call per distinct key, got %+v", calls)
	}
}

func TestMemoCachesError(t *testing.T) {
	ctx := reqcache.Open(context.Background())
	calls := 0
	fn := func() (string, error) { calls++; return "", context.Canceled }
	for i := 0; i < 3; i++ {
		if _, err := reqcache.Memo(ctx, "bad", fn); err == nil {
			t.Fatal("expected error")
		}
	}
	if calls != 1 {
		t.Fatalf("expected a failed lookup to be remembered within the request, got %d calls", calls)
	}
}

func TestOpenIsIdempotentAndScoped(t *testing.T) {
	root := context.Background()
	ctx := reqcache.Open(root)
	if reqcache.Open(ctx) != ctx {
		t.Fatal("nested Open must not replace the cache")
	}
	if reqcache.From(root) != nil {
		t.Fatal("cache must not leak to the parent context")
	}
	if reqcache.From(ctx) == nil {
		t.Fatal("cache must be visible on the opened context")
	}
}
