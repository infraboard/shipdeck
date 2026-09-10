package permission

import "testing"

func TestIntersectAgentHardBan(t *testing.T) {
	hit := IntersectAgentHardBan([]string{"ai.assistant:read", "flow.secret:manage", "flow.secret:manage", ""})
	if len(hit) != 1 || hit[0] != "flow.secret:manage" {
		t.Fatalf("hit=%v", hit)
	}
}

func TestIsAgentPurposeRole(t *testing.T) {
	if !IsAgentPurposeRole("ai_reader") || !IsAgentPurposeRole("ai_custom") {
		t.Fatal("expected ai roles")
	}
	if IsAgentPurposeRole("biz_dev") {
		t.Fatal("biz_dev is not agent purpose")
	}
}
