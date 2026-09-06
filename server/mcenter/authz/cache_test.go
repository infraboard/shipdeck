package authz

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/infraboard/shipdeck/server/mcenter/token"

	"golang.org/x/sync/singleflight"
)

func TestCachedEffectiveAuthzMergesConcurrentMiss(t *testing.T) {
	resetEffectiveCache(t)
	var calls atomic.Int32
	load := func(context.Context, *token.Token, string) (*EffectiveAuthz, error) {
		calls.Add(1)
		time.Sleep(30 * time.Millisecond)
		return &EffectiveAuthz{Permissions: []string{"a.read"}, Namespace: "ns"}, nil
	}
	tk := &token.Token{UserId: 11, NamespaceName: "ns"}

	var wg sync.WaitGroup
	got := make([]*EffectiveAuthz, 12)
	errs := make([]error, 12)
	for i := 0; i < 12; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			got[i], errs[i] = cachedEffectiveAuthz(context.Background(), tk, "ns", load)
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
		if got[i] == nil || len(got[i].Permissions) != 1 {
			t.Fatalf("caller %d: %#v", i, got[i])
		}
	}
	got[0].Permissions[0] = "mutated"
	if got[1].Permissions[0] != "a.read" {
		t.Fatal("callers shared EffectiveAuthz")
	}
}

func TestCachedEffectiveAuthzInvalidateBumps(t *testing.T) {
	resetEffectiveCache(t)
	var calls atomic.Int32
	load := func(context.Context, *token.Token, string) (*EffectiveAuthz, error) {
		n := calls.Add(1)
		return &EffectiveAuthz{Permissions: []string{string(rune('a' + n - 1))}}, nil
	}
	tk := &token.Token{UserId: 2, NamespaceName: "ns"}
	first, err := cachedEffectiveAuthz(context.Background(), tk, "ns", load)
	if err != nil {
		t.Fatal(err)
	}
	second, err := cachedEffectiveAuthz(context.Background(), tk, "ns", load)
	if err != nil {
		t.Fatal(err)
	}
	if first.Permissions[0] != second.Permissions[0] {
		t.Fatal("expected cache hit")
	}
	InvalidateEffectiveAuthzCache()
	third, err := cachedEffectiveAuthz(context.Background(), tk, "ns", load)
	if err != nil {
		t.Fatal(err)
	}
	if third.Permissions[0] == first.Permissions[0] {
		t.Fatal("expected reload after invalidate")
	}
	if calls.Load() != 2 {
		t.Fatalf("load called %d times, want 2", calls.Load())
	}
}

func TestCloneEffectiveIsolatesMaps(t *testing.T) {
	src := &EffectiveAuthz{
		Permissions: []string{"x"},
		UIActions:   map[string]bool{"ui.a": true},
		RoleDetails: []RoleBrief{{Name: "r"}},
	}
	dst := cloneEffective(src)
	dst.Permissions[0] = "y"
	dst.UIActions["ui.a"] = false
	dst.RoleDetails[0].Name = "z"
	if src.Permissions[0] != "x" || !src.UIActions["ui.a"] || src.RoleDetails[0].Name != "r" {
		t.Fatal("clone leaked mutation")
	}
}

func resetEffectiveCache(t *testing.T) {
	t.Helper()
	effectiveCache = sync.Map{}
	effectiveFlight = singleflight.Group{}
	effectiveTTL = defaultEffectiveAuthzTTL
}
