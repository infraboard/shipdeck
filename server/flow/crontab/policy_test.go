package crontab

import (
	"testing"
	"time"
)

func TestResolveMisfirePlan_Skip(t *testing.T) {
	spec := &ScheduleSpec{
		CronExpr:      "@every 1m",
		Timezone:      "UTC",
		Enabled:       boolPtr(true),
		MisfirePolicy: MISFIRE_SKIP,
	}
	planned := time.Now().UTC().Add(-5 * time.Minute)
	now := time.Now().UTC()
	plan, err := ResolveMisfirePlan(spec, &planned, now)
	if err != nil {
		t.Fatal(err)
	}
	if plan.FireCount != 1 {
		t.Fatalf("fire_count=%d want 1", plan.FireCount)
	}
	if plan.Next == nil || !plan.Next.After(now.Add(-time.Second)) {
		t.Fatalf("next should be after now, got %v", plan.Next)
	}
}

func TestResolveMisfirePlan_FireAllTruncated(t *testing.T) {
	spec := &ScheduleSpec{
		CronExpr:      "@every 1m",
		Timezone:      "UTC",
		Enabled:       boolPtr(true),
		MisfirePolicy: MISFIRE_FIRE_ALL,
		MaxCatchUp:    3,
	}
	planned := time.Now().UTC().Add(-10 * time.Minute)
	now := time.Now().UTC()
	plan, err := ResolveMisfirePlan(spec, &planned, now)
	if err != nil {
		t.Fatal(err)
	}
	if plan.FireCount != 3 {
		t.Fatalf("fire_count=%d want 3", plan.FireCount)
	}
	if !plan.Truncated {
		t.Fatal("expected truncated")
	}
}

func TestResolveEffectiveHistory_ZeroUsesGlobal(t *testing.T) {
	eh := ResolveEffectiveHistory(&ScheduleSpec{}, DefaultHistoryDefaults())
	if eh.RetentionDays != 30 || eh.RetentionMax != 500 {
		t.Fatalf("unexpected %+v", eh)
	}
	if eh.FailedPriority != HISTORY_FAILED_PREFER_PURGE {
		t.Fatalf("priority=%s", eh.FailedPriority)
	}
}

func boolPtr(v bool) *bool { return &v }
