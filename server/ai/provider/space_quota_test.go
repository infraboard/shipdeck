package provider

import "testing"

func TestMergeQuotaPolicy(t *testing.T) {
	plat := QuotaPolicy{SpaceRPM: 30, SpaceDailyTokens: 1000, MaxInflightPerSpace: 3, Backend: "memory"}
	rpm := 10
	zero := 0
	ov := &SpaceQuota{SpaceRPM: &rpm, MaxInflightPerUser: &zero}
	got := MergeQuotaPolicy(plat, ov)
	if got.SpaceRPM != 10 || got.SpaceDailyTokens != 1000 || got.MaxInflightPerSpace != 3 || got.MaxInflightPerUser != 0 {
		t.Fatalf("%+v", got)
	}
	if got.Backend != "memory" {
		t.Fatalf("backend should stay platform: %s", got.Backend)
	}
	got2 := MergeQuotaPolicy(plat, nil)
	if got2 != plat {
		t.Fatalf("nil override: %+v", got2)
	}
}
