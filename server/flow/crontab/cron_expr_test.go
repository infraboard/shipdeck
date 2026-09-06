package crontab

import (
	"testing"
	"time"
)

func mustParseTime(t *testing.T, s string) time.Time {
	t.Helper()
	ts, err := time.Parse(time.RFC3339, s)
	if err != nil {
		t.Fatal(err)
	}
	return ts
}

func TestParseCronSchedule_Every(t *testing.T) {
	sched, loc, err := ParseCronSchedule("@every 5m", "Asia/Shanghai")
	if err != nil {
		t.Fatal(err)
	}
	if sched == nil || loc == nil {
		t.Fatal("expected schedule and location")
	}
	if loc.String() != "Asia/Shanghai" {
		t.Fatalf("loc=%s", loc)
	}
}

func TestParseCronSchedule_Invalid(t *testing.T) {
	if _, _, err := ParseCronSchedule("", "UTC"); err == nil {
		t.Fatal("expected empty expr error")
	}
	if _, _, err := ParseCronSchedule("@every 1m", "Not/AZone"); err == nil {
		t.Fatal("expected invalid timezone error")
	}
}
