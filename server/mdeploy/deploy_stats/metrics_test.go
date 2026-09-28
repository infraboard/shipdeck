package deploystats

import (
	"testing"
	"time"
)

func TestClassifyHealthAbnormalFail(t *testing.T) {
	h, hint := ClassifyHealth(Counters{Success: 7, Failed: 3}, Counters{})
	if h != HEALTH_ABNORMAL {
		t.Fatalf("got %s hint=%s", h, hint)
	}
}

func TestClassifyHealthRollback(t *testing.T) {
	h, _ := ClassifyHealth(Counters{Success: 10, RollbackSuccess: 2}, Counters{})
	if h != HEALTH_ABNORMAL {
		t.Fatalf("got %s", h)
	}
}

func TestClassifyHealthSteady(t *testing.T) {
	h, _ := ClassifyHealth(Counters{Success: 10, Failed: 0}, Counters{})
	if h != HEALTH_STEADY {
		t.Fatalf("got %s", h)
	}
}

func TestSuccessRateNilWhenNoJudged(t *testing.T) {
	c := Counters{Cancelled: 3}
	if c.SuccessRate() != nil {
		t.Fatal("expected nil rate")
	}
}

func TestFillTrendGaps(t *testing.T) {
	got := FillTrend("2026-09-01", "2026-09-03", map[string]Counters{
		"2026-09-01": {Success: 1},
		"2026-09-03": {Success: 2},
	})
	if len(got) != 3 {
		t.Fatalf("len=%d", len(got))
	}
	if got[1].Success != 0 || got[0].Success != 1 || got[2].Success != 2 {
		t.Fatalf("%+v", got)
	}
}

func TestParseWindowDefault(t *testing.T) {
	if ParseWindow("") != WINDOW_30D {
		t.Fatal(ParseWindow(""))
	}
	if ParseWindow("7d").Days() != 7 {
		t.Fatal("7d")
	}
}

func TestWindowRangeToday(t *testing.T) {
	loc := LoadLocation("Asia/Shanghai")
	now, _ := parseDateIn("2026-09-15", loc)
	now = now.Add(15 * time.Hour)
	r := WindowRange(loc, now, WINDOW_7D)
	if r.Today != "2026-09-15" || r.FromDate != "2026-09-09" || r.Yesterday != "2026-09-14" {
		t.Fatalf("%+v", r)
	}
	from, to, ok := ClosedDays(r)
	if !ok || from != "2026-09-09" || to != "2026-09-14" {
		t.Fatalf("closed %s %s %v", from, to, ok)
	}
}

func TestWindowRange1dNoClosed(t *testing.T) {
	loc := LoadLocation("Asia/Shanghai")
	now, _ := parseDateIn("2026-09-15", loc)
	r := WindowRange(loc, now, WINDOW_1D)
	if _, _, ok := ClosedDays(r); ok {
		t.Fatal("1d should not have closed days")
	}
}
