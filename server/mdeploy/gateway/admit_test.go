package gateway

import "testing"

func TestAdmitContentHashIgnoresGenerationAndValueOrder(t *testing.T) {
	a := AdmitContentHash(AdmitModeHeader, "lane-1", "X-User", "tag-1", AdmitPrioritySession, []string{"b", "a"})
	b := AdmitContentHash(AdmitModeHeader, "lane-1", "X-User", "tag-1", AdmitPrioritySession, []string{"a", "b"})
	if a != b {
		t.Fatalf("hash %s != %s", a, b)
	}
	c := AdmitContentHash(AdmitModeJWT, "lane-1", "X-User", "tag-1", AdmitPrioritySession, []string{"a", "b"})
	if a == c {
		t.Fatal("mode change must change hash")
	}
}

func TestAdmitRuleStatusWithoutAckStaysPending(t *testing.T) {
	if got := AdmitRuleStatus(AdmitDesiredActive, "h", AdmitMemory{}); got != AdmitStatusPending {
		t.Fatalf("active without ack = %s", got)
	}
	if got := AdmitRuleStatus(AdmitDesiredDelete, "h", AdmitMemory{}); got != AdmitStatusDeletePending {
		t.Fatalf("delete without ack = %s", got)
	}
	if got := AdmitRuleStatus(AdmitDesiredDelete, "h", AdmitMemory{Acked: true}); got != AdmitStatusDeleted {
		t.Fatalf("acked absent = %s", got)
	}
	if got := AdmitRuleStatus(AdmitDesiredActive, "h", AdmitMemory{Acked: true, Hash: "h"}); got != AdmitStatusEffective {
		t.Fatalf("match = %s", got)
	}
	if got := AdmitRuleStatus(AdmitDesiredActive, "h2", AdmitMemory{Acked: true, Hash: "h"}); got != AdmitStatusUpdatePending {
		t.Fatalf("stale = %s", got)
	}
}

func TestValidateAdmitKeysRequiresOneDefaultAndBusinessUidCopy(t *testing.T) {
	err := ValidateAdmitKeys([]AdmitKey{{Name: "X-Gray-Uid", Description: "平台用户", Default: true}})
	if err == nil {
		t.Fatal("expected business-user explanation")
	}
	err = ValidateAdmitKeys([]AdmitKey{
		{Name: "X-Gray-Uid", Description: "业务用户 id，由业务网关写入", Default: true},
		{Name: "X-Shop", Description: "店铺", Default: true},
	})
	if err == nil {
		t.Fatal("expected single default")
	}
	if err := ValidateAdmitKeys([]AdmitKey{{Name: "X-Shop", Description: "店铺 id", Default: true}}); err != nil {
		t.Fatal(err)
	}
}

func TestCheckAdmitOverlaps(t *testing.T) {
	existing := []AdmitRule{{
		Id: "r1", Source: AdmitSourceSession, SourceId: "s1", Priority: AdmitPrioritySession,
		RouteId: "lane", Key: "X-Shop", Desired: AdmitDesiredActive, Values: []string{"u1", "u2"},
	}}
	incoming := AdmitRule{
		Source: AdmitSourceSession, SourceId: "s2", Priority: AdmitPrioritySession,
		RouteId: "lane", Key: "X-Shop", Values: []string{"u2"},
	}
	if CheckAdmitOverlaps(existing, incoming) == nil {
		t.Fatal("same priority must reject")
	}
	incoming.Source = AdmitSourceProgram
	incoming.SourceId = "p1"
	incoming.Priority = AdmitPriorityProgram
	if err := CheckAdmitOverlaps(existing, incoming); err != nil {
		t.Fatal(err)
	}
	warns := AdmitOverlapWarnings(existing, incoming)
	if len(warns) != 1 || warns[0].Values[0] != "u2" {
		t.Fatalf("warnings %+v", warns)
	}
	incoming.RouteId = "other"
	if len(AdmitOverlapWarnings(existing, incoming)) != 0 {
		t.Fatal("different route must not overlap")
	}
}

func TestResolveAdmitKeyUsesDefault(t *testing.T) {
	keys := []AdmitKey{{Name: "sub", Description: "用户", Default: true}}
	got, err := ResolveAdmitKey(keys, "")
	if err != nil || got != "sub" {
		t.Fatalf("got %s %v", got, err)
	}
	if _, err := ResolveAdmitKey(keys, "tenant"); err == nil {
		t.Fatal("unknown key must fail")
	}
}

func TestNormalizeAdmitValues(t *testing.T) {
	got := NormalizeAdmitValues([]string{" b ", "a", "b", ""})
	if len(got) != 2 || got[0] != "a" || got[1] != "b" {
		t.Fatalf("%v", got)
	}
}
