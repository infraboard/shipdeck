package correlate_test

import (
	"testing"
	"time"

	"github.com/infraboard/shipdeck/server/ai/correlate"
)

func TestApplyWindowDefaults(t *testing.T) {
	end := time.Date(2026, 9, 9, 12, 0, 0, 0, time.UTC)
	r := &correlate.Request{WindowEnd: end}
	r.ApplyWindowDefaults()
	if !r.WindowStart.Equal(end.Add(-2 * time.Hour)) {
		t.Fatalf("start=%v", r.WindowStart)
	}
	r2 := &correlate.Request{
		WindowStart: end.Add(-48 * time.Hour),
		WindowEnd:   end,
	}
	r2.ApplyWindowDefaults()
	if !r2.WindowStart.Equal(end.Add(-24 * time.Hour)) {
		t.Fatalf("capped start=%v", r2.WindowStart)
	}
}

func TestValidateRequiresServiceOrEnv(t *testing.T) {
	r := &correlate.Request{}
	if err := r.Validate(); err == nil {
		t.Fatal("expected error")
	}
	r.ServiceID = "svc"
	if err := r.Validate(); err != nil {
		t.Fatal(err)
	}
}
