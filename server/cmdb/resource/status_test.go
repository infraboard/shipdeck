package resource

import "testing"

func TestNormalizePhase(t *testing.T) {
	cases := map[string]PHASE{
		"RUNNING":   PHASE_RUNNING,
		"running":   PHASE_RUNNING,
		"PENDING":   PHASE_PENDING,
		"":          PHASE_UNKNOWN,
		"LAUNCH_FAILED": PHASE_UNKNOWN, // 厂商原串不得落库
		"weird":     PHASE_UNKNOWN,
	}
	for in, want := range cases {
		if got := NormalizePhase(in); got != want {
			t.Fatalf("NormalizePhase(%q)=%q want %q", in, got, want)
		}
	}
}

func TestNormalizeChargeAndRenew(t *testing.T) {
	if got := NormalizeChargeType("PREPAID"); got != CHARGE_PREPAID {
		t.Fatalf("charge=%q", got)
	}
	if got := NormalizeChargeType("postpaid"); got != CHARGE_POSTPAID {
		t.Fatalf("charge=%q", got)
	}
	if got := NormalizeRenewFlag("NOTIFY_AND_AUTO_RENEW"); got != RENEW_AUTO {
		t.Fatalf("renew=%q", got)
	}
	if got := NormalizeRenewFlag("NOTIFY_AND_MANUAL_RENEW"); got != RENEW_MANUAL {
		t.Fatalf("renew=%q", got)
	}
	if got := NormalizeRenewFlag("DISABLE_NOTIFY_AND_MANUAL_RENEW"); got != RENEW_NONE {
		t.Fatalf("renew=%q", got)
	}
}

func TestNormalizeRestrict(t *testing.T) {
	if got := NormalizeRestrict("NETWORK_RESTRICT"); got != RESTRICT_NETWORK_RESTRICT {
		t.Fatalf("got=%q", got)
	}
	if got := NormalizeRestrict("EXPIRED_ISOLATED"); got != RESTRICT_UNKNOWN {
		t.Fatalf("unmapped must be unknown, got=%q", got)
	}
}
