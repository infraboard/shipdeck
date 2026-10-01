package gateway

import "testing"

func TestExtractUserCenterMembers(t *testing.T) {
	raw := []byte(`{"members":[{"user_id":"u1"},{"user_id":"u2"},{"user_id":"u1"},{"name":"skip"}]}`)
	got, err := ExtractUserCenterMembers(raw, "user_id")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0] != "u1" || got[1] != "u2" {
		t.Fatalf("%v", got)
	}
	empty, err := ExtractUserCenterMembers([]byte(`[]`), "user_id")
	if err != nil || len(empty) != 0 {
		t.Fatalf("empty list err=%v got=%v", err, empty)
	}
	if _, err := ExtractUserCenterMembers([]byte(`{"nope":1}`), "user_id"); err == nil {
		t.Fatal("missing list should fail")
	}
}

func TestMatchUserCenterStampNeedsCacheAndRule(t *testing.T) {
	rules := []AdmitRule{
		{RouteId: "lane", Mode: AdmitModeUserCenter, Key: "user_id", Values: []string{"u1"}, ReleaseTag: "sess", Priority: AdmitPrioritySession, Desired: AdmitDesiredActive},
		{RouteId: "lane", Mode: AdmitModeUserCenter, Key: "user_id", Values: []string{"u1"}, ReleaseTag: "prog", Priority: AdmitPriorityProgram, Desired: AdmitDesiredActive},
		{RouteId: "lane", Mode: AdmitModeHeader, Key: "user_id", Values: []string{"u1"}, ReleaseTag: "hdr", Priority: 9, Desired: AdmitDesiredActive},
	}
	if _, ok := MatchUserCenterStamp("lane", "user_id", "u1", nil, rules); ok {
		t.Fatal("no cache should not stamp")
	}
	if _, ok := MatchUserCenterStamp("lane", "user_id", "u1", []string{}, rules); ok {
		t.Fatal("empty cache should not stamp")
	}
	if _, ok := MatchUserCenterStamp("lane", "user_id", "u9", []string{"u9"}, rules); ok {
		t.Fatal("member outside this release should not stamp")
	}
	tag, ok := MatchUserCenterStamp("lane", "user_id", "u1", []string{"u1", "u2"}, rules)
	if !ok || tag != "prog" {
		t.Fatalf("tag %s ok %v", tag, ok)
	}
}
