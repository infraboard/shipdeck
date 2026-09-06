package token

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"golang.org/x/sync/singleflight"
)

func TestCachedValidateMergesConcurrentMiss(t *testing.T) {
	resetValidateCache(t)
	var calls atomic.Int32
	load := func(context.Context) (*Token, error) {
		calls.Add(1)
		time.Sleep(30 * time.Millisecond)
		exp := time.Now().Add(time.Hour)
		return &Token{UserId: 7, AccessToken: "tok-a", AccessTokenExpiredAt: &exp}, nil
	}

	var wg sync.WaitGroup
	got := make([]*Token, 16)
	errs := make([]error, 16)
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			got[i], errs[i] = CachedValidate(context.Background(), "tok-a", load)
		}(i)
	}
	wg.Wait()

	if n := calls.Load(); n != 1 {
		t.Fatalf("load called %d times, want 1", n)
	}
	for i, err := range errs {
		if err != nil {
			t.Fatalf("caller %d: %v", i, err)
		}
		if got[i] == nil || got[i].UserId != 7 {
			t.Fatalf("caller %d: unexpected token %#v", i, got[i])
		}
	}
	got[0].UserId = 99
	if got[1].UserId != 7 {
		t.Fatal("callers shared the same Token pointer")
	}
}

func TestCachedValidateHitSkipsLoad(t *testing.T) {
	resetValidateCache(t)
	var calls atomic.Int32
	load := func(context.Context) (*Token, error) {
		calls.Add(1)
		exp := time.Now().Add(time.Hour)
		return &Token{UserId: 1, AccessToken: "tok-b", AccessTokenExpiredAt: &exp}, nil
	}
	if _, err := CachedValidate(context.Background(), "tok-b", load); err != nil {
		t.Fatal(err)
	}
	if _, err := CachedValidate(context.Background(), "tok-b", load); err != nil {
		t.Fatal(err)
	}
	if n := calls.Load(); n != 1 {
		t.Fatalf("load called %d times, want 1", n)
	}
}

func TestInvalidateValidateCacheForcesReload(t *testing.T) {
	resetValidateCache(t)
	var calls atomic.Int32
	load := func(context.Context) (*Token, error) {
		n := calls.Add(1)
		exp := time.Now().Add(time.Hour)
		return &Token{UserId: uint64(n), AccessToken: "tok-c", AccessTokenExpiredAt: &exp}, nil
	}
	first, err := CachedValidate(context.Background(), "tok-c", load)
	if err != nil {
		t.Fatal(err)
	}
	InvalidateValidateCache("tok-c")
	second, err := CachedValidate(context.Background(), "tok-c", load)
	if err != nil {
		t.Fatal(err)
	}
	if first.UserId == second.UserId {
		t.Fatalf("expected reload after invalidate, both user_id=%d", first.UserId)
	}
	if calls.Load() != 2 {
		t.Fatalf("load called %d times, want 2", calls.Load())
	}
}

func TestCachedValidateSkipStoreAfterInvalidateDuringLoad(t *testing.T) {
	resetValidateCache(t)
	var calls atomic.Int32
	load := func(context.Context) (*Token, error) {
		calls.Add(1)
		InvalidateValidateCache("tok-race")
		exp := time.Now().Add(time.Hour)
		return &Token{UserId: 8, AccessTokenExpiredAt: &exp}, nil
	}
	if _, err := CachedValidate(context.Background(), "tok-race", load); err != nil {
		t.Fatal(err)
	}
	if _, err := CachedValidate(context.Background(), "tok-race", load); err != nil {
		t.Fatal(err)
	}
	if n := calls.Load(); n != 2 {
		t.Fatalf("invalidate during load must not cache, load=%d", n)
	}
}

func TestCachedValidateDoesNotStoreExpired(t *testing.T) {
	resetValidateCache(t)
	past := time.Now().Add(-time.Second)
	var calls atomic.Int32
	load := func(context.Context) (*Token, error) {
		calls.Add(1)
		return &Token{UserId: 3, AccessTokenExpiredAt: &past}, nil
	}
	if _, err := CachedValidate(context.Background(), "tok-exp", load); err != nil {
		t.Fatal(err)
	}
	if _, err := CachedValidate(context.Background(), "tok-exp", load); err != nil {
		t.Fatal(err)
	}
	if n := calls.Load(); n != 2 {
		t.Fatalf("expired token should not be cached, load=%d", n)
	}
}

func TestTokenCloneIsolatesStatusAndExtras(t *testing.T) {
	lockAt := time.Now()
	src := &Token{
		UserId: 1,
		Extras: map[string]string{"kind": "pat"},
		Status: &Status{LockReason: "x", LockAt: &lockAt},
	}
	dst := src.Clone()
	dst.Extras["kind"] = "api_token"
	dst.Status.LockReason = "y"
	if src.Extras["kind"] != "pat" {
		t.Fatal("extras mutated")
	}
	if src.Status.LockReason != "x" {
		t.Fatal("status mutated")
	}
}

func resetValidateCache(t *testing.T) {
	t.Helper()
	validateCache = sync.Map{}
	validateFlight = singleflight.Group{}
	validateCacheTTL = defaultValidateCacheTTL
	validateVersion.Store(0)
}
