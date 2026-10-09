package handlers

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

// TestRetryWritebackTransientThenOK 钉死 F0 ✓：瞬时写库失败（`unexpected EOF` / `driver: bad connection`
// —— A37 真实踩到的错误 ✓）后必须重试并最终成功 ✓；重试仍是**有界**的 ✓。
func TestRetryWritebackTransientThenOK(t *testing.T) {
	ctx := context.Background()
	transient := errors.New("Error 2013: unexpected EOF")
	calls := 0
	retries := 0
	err := retryWriteback(ctx, 3, time.Millisecond, func() error {
		calls++
		if calls < 3 {
			return transient
		}
		return nil
	}, func(attempt int, _ time.Duration, err error) {
		retries++
		if !strings.Contains(err.Error(), "unexpected EOF") {
			t.Fatalf("retry should see the transient error, got %v", err)
		}
		if attempt < 2 {
			t.Fatalf("retry callback attempt=%d", attempt)
		}
	})
	if err != nil {
		t.Fatalf("err=%v", err)
	}
	if calls != 3 || retries != 2 {
		t.Fatalf("calls=%d retries=%d", calls, retries)
	}
}

// TestRetryWritebackExhausted 重试耗尽后返回**最后一次**错误 ✓（调用方据此告警/交给看门狗兜底 ✓）。
func TestRetryWritebackExhausted(t *testing.T) {
	ctx := context.Background()
	last := errors.New("driver: bad connection")
	calls := 0
	err := retryWriteback(ctx, 3, time.Millisecond, func() error {
		calls++
		return last
	}, nil)
	if !errors.Is(err, last) {
		t.Fatalf("want last error, got %v", err)
	}
	if calls != 3 {
		t.Fatalf("calls=%d", calls)
	}
}

// TestRetryWritebackStopsOnCtxCancel Agent 连接已关闭时不得继续空转 ✗（原逻辑也会直接放弃 ✓）。
func TestRetryWritebackStopsOnCtxCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	calls := 0
	err := retryWriteback(ctx, 5, time.Hour, func() error {
		calls++
		cancel()
		return errors.New("boom")
	}, nil)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("want context.Canceled, got %v", err)
	}
	if calls != 1 {
		t.Fatalf("canceled ctx must stop retrying, calls=%d", calls)
	}
}

// TestRetryWritebackAtLeastOnce 次数配置非法时也要尝试一次 ✓（结果不能因为配置写错而静默丢弃 ✗）。
func TestRetryWritebackAtLeastOnce(t *testing.T) {
	calls := 0
	if err := retryWriteback(context.Background(), 0, time.Millisecond, func() error {
		calls++
		return nil
	}, nil); err != nil {
		t.Fatal(err)
	}
	if calls != 1 {
		t.Fatalf("calls=%d", calls)
	}
}
