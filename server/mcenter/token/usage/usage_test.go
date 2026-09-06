package usage

import (
	"net/http"
	"testing"
	"time"
)

func TestClientIP_XFF(t *testing.T) {
	r, _ := http.NewRequest(http.MethodGet, "/", nil)
	r.Header.Set("X-Forwarded-For", "1.2.3.4, 10.0.0.1")
	r.RemoteAddr = "127.0.0.1:1234"
	if got := ClientIP(r); got != "1.2.3.4" {
		t.Fatalf("got %q", got)
	}
}

func TestMergeUsage_MaxCounts(t *testing.T) {
	now := time.Now().UTC().Format(time.RFC3339)
	hot := &UsageView{RequestCount: 5, SuccessCount: 4, LastUsedAt: now, LastUsedIP: "1.1.1.1", FirstUsedAt: "2026-01-01T00:00:00Z"}
	cold := &UsageView{RequestCount: 10, SuccessCount: 9, LastUsedAt: "2026-08-28T12:00:00Z", LastUsedIP: "2.2.2.2", FirstUsedAt: "2026-02-01T00:00:00Z"}
	out := mergeUsage(7, hot, cold)
	if out.RequestCount != 10 || out.SuccessCount != 9 {
		t.Fatalf("counts %+v", out)
	}
	if out.LastUsedIP != "1.1.1.1" {
		t.Fatalf("last ip %q", out.LastUsedIP)
	}
	if out.FirstUsedAt != "2026-01-01T00:00:00Z" {
		t.Fatalf("first %q", out.FirstUsedAt)
	}
	if out.UsageStatus != UsageStatusActive {
		t.Fatalf("status %q", out.UsageStatus)
	}
}

func TestEarlierTime(t *testing.T) {
	got := EarlierTime("2026-08-29T12:00:00Z", "2026-01-01T00:00:00Z")
	if got != "2026-01-01T00:00:00Z" {
		t.Fatalf("got %q", got)
	}
}

func TestClassifyUsageStatus(t *testing.T) {
	now := time.Date(2026, 8, 29, 12, 0, 0, 0, time.UTC)
	if ClassifyUsageStatus(nil, now) != UsageStatusNeverUsed {
		t.Fatal("nil")
	}
	old := now.Add(-100 * 24 * time.Hour)
	if ClassifyUsageStatus(&old, now) != UsageStatusStale {
		t.Fatal("stale")
	}
	fresh := now.Add(-24 * time.Hour)
	if ClassifyUsageStatus(&fresh, now) != UsageStatusActive {
		t.Fatal("active")
	}
}
