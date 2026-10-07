package releasesession

import "testing"

func TestSessionStatusIsActiveIncludesRollingBack(t *testing.T) {
	if !SESSION_STATUS_ROLLING_BACK.IsActive() {
		t.Fatal("rolling_back must be active lock")
	}
	if SESSION_STATUS_COMPLETED.IsActive() {
		t.Fatal("completed must not be active")
	}
	if SESSION_STATUS_ROLLBACK_FAILED.IsActive() {
		t.Fatal("rollback_failed must not be active")
	}
	if !SESSION_STATUS_COMPLETED.CanPostCompleteRollback() {
		t.Fatal("completed can rollback")
	}
	if !SESSION_STATUS_ROLLBACK_FAILED.CanPostCompleteRollback() {
		t.Fatal("rollback_failed can retry")
	}
	if SESSION_STATUS_ROLLED_BACK.CanPostCompleteRollback() {
		t.Fatal("rolled_back cannot rollback again")
	}
}

func TestActiveStatusStrings(t *testing.T) {
	got := ActiveStatusStrings()
	want := map[string]bool{"open": true, "awaiting_user": true, "rolling_back": true}
	if len(got) != 3 {
		t.Fatalf("len=%d %v", len(got), got)
	}
	for _, s := range got {
		if !want[s] {
			t.Fatalf("unexpected %s", s)
		}
	}
}

func TestCatalogHasRollbackStatuses(t *testing.T) {
	c := DefaultReleaseSessionCatalog()
	seen := map[string]bool{}
	for _, o := range c.SessionStatuses {
		if o != nil {
			seen[o.Value] = true
		}
	}
	for _, v := range []string{"rolling_back", "rolled_back", "rollback_failed"} {
		if !seen[v] {
			t.Fatalf("catalog missing %s", v)
		}
	}
}

func TestRollbackStatusBlockReason(t *testing.T) {
	cases := map[SESSION_STATUS]string{
		SESSION_STATUS_COMPLETED:       "",
		SESSION_STATUS_ROLLBACK_FAILED: "",
		SESSION_STATUS_ROLLING_BACK:    "回滚进行中",
		SESSION_STATUS_ROLLED_BACK:     "本场已回滚",
		SESSION_STATUS_CANCELLED:       "中途结束的会话请用发版单回上一版或单元页",
		SESSION_STATUS_OPEN:            "会话尚未办结，请用取消收口或继续正向发布",
	}
	for st, want := range cases {
		if got := st.RollbackStatusBlockReason(); got != want {
			t.Fatalf("%s: got %q want %q", st, got, want)
		}
	}
}
