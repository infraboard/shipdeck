package storagegrade

import (
	"testing"
	"time"
)

func TestAppendKindFillsMissingPriorities(t *testing.T) {
	report := &StockReport{}
	cfg := DefaultRetentionConfig()
	appendKind(report, kindMeta{Kind: "event", Label: "操作事件"}, []PriorityCount{
		{Priority: StoragePriorityMedium, Total: 10, Expired: 4},
		{Priority: StoragePriorityPermanent, Total: 2, Expired: 9},
	}, cfg)
	if len(report.Items) != 4 {
		t.Fatalf("items=%d", len(report.Items))
	}
	if report.Items[1].Priority != "medium" || report.Items[1].Total != 10 || report.Items[1].Expired != 4 {
		t.Fatalf("medium row: %+v", report.Items[1])
	}
	if report.Items[3].Expired != 0 || report.Items[3].Total != 2 || report.Items[3].RetentionDays != -1 {
		t.Fatalf("permanent must not be expired: %+v", report.Items[3])
	}
	if report.Total != 12 || report.Expired != 4 {
		t.Fatalf("totals total=%d expired=%d", report.Total, report.Expired)
	}
}

func TestCutoffAtDisabled(t *testing.T) {
	now := time.Date(2026, 10, 4, 0, 0, 0, 0, time.UTC)
	if !cutoffAt(-1, now).IsZero() {
		t.Fatal("negative days must be zero cutoff")
	}
	got := cutoffAt(7, now)
	want := now.Add(-7 * 24 * time.Hour)
	if !got.Equal(want) {
		t.Fatalf("cutoff=%s want=%s", got, want)
	}
}
