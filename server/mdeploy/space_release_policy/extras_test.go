package spacereleasepolicy

import "testing"

func TestSpecFromExtrasAutoBatchDefaultsOn(t *testing.T) {
	if !SpecFromExtras(nil).AllowAutoBatchRemediation {
		t.Fatal("missing extras should allow auto rollback")
	}
	off := SpecFromExtras(map[string]string{ExtraKeyAllowAutoBatchRemediation: "false"})
	if off.AllowAutoBatchRemediation {
		t.Fatal("explicit false should stay off")
	}
}

func TestSpecFromExtrasAndStrip(t *testing.T) {
	extras := map[string]string{
		ExtraKeyDefaultPromoteTemplateID:   "tpl-1",
		ExtraKeyAllowedChangeRefPatterns:   "^refs/tags/v.*$\n^[0-9a-f]{7,40}$",
		ExtraKeyRequireCriticalSodDisjoint: "true",
		ExtraKeyAllowAutoBatchRemediation:  "1",
		ExtraKeyApprovalProvider:           "webhook",
		ExtraKeyApprovalWebhookSecret:      "sec",
		ExtraKeyNotifyWebhookURL:           "https://hook.example/bot",
		"other.key":                        "keep",
	}
	spec := SpecFromExtras(extras)
	if spec.DefaultPromoteTemplateID != "tpl-1" {
		t.Fatalf("tpl=%s", spec.DefaultPromoteTemplateID)
	}
	if len(spec.AllowedChangeRefPatterns) != 2 {
		t.Fatalf("patterns=%v", spec.AllowedChangeRefPatterns)
	}
	if !spec.RequireCriticalSodDisjoint || !spec.AllowAutoBatchRemediation {
		t.Fatal("bools")
	}
	if spec.ApprovalProvider != "webhook" || spec.ApprovalWebhookSecret != "sec" {
		t.Fatal("provider")
	}
	if !ExtrasHasReleasePolicy(extras) {
		t.Fatal("has")
	}
	cleaned := StripReleaseExtras(extras)
	if cleaned["other.key"] != "keep" {
		t.Fatalf("cleaned=%v", cleaned)
	}
	if ExtrasHasReleasePolicy(cleaned) {
		t.Fatal("should strip all apprelease keys")
	}
}

func TestUpsertValidate(t *testing.T) {
	req := &UpsertSpaceReleasePolicyRequest{Namespace: "demo"}
	if err := req.Validate(); err != nil {
		t.Fatal(err)
	}
	if req.ApprovalProvider != "builtin" {
		t.Fatalf("provider=%s", req.ApprovalProvider)
	}
	req.NotifyWebhookURL = "ftp://x"
	if err := req.Validate(); err == nil {
		t.Fatal("expect bad notify url")
	}
}
