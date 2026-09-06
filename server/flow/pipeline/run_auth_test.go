package pipeline

import (
	"context"
	"testing"
)

func TestRequiresRunRolesAuth(t *testing.T) {
	tests := []struct {
		src  TRIGGER_SOURCE
		want bool
	}{
		{TRIGGER_SOURCE_MANUAL, true},
		{TRIGGER_SOURCE_API, true},
		{TRIGGER_SOURCE_CRON, false},
		{TRIGGER_SOURCE_WEBHOOK, false},
		{TRIGGER_SOURCE_DEPLOY, false},
		{TRIGGER_SOURCE_BLUEPRINT, false},
		{"unknown", true},
	}
	for _, tc := range tests {
		if got := RequiresRunRolesAuth(tc.src); got != tc.want {
			t.Fatalf("RequiresRunRolesAuth(%q)=%v want %v", tc.src, got, tc.want)
		}
	}
}

func TestAuthorizeTemplateRun_Disabled(t *testing.T) {
	err := AuthorizeTemplateRun(context.Background(), TemplateRunPolicy{Enabled: false}, TRIGGER_SOURCE_MANUAL)
	if err == nil {
		t.Fatal("expected error for disabled template")
	}
}

func TestAuthorizeTemplateRun_EmptyRunRoles(t *testing.T) {
	if err := AuthorizeTemplateRun(context.Background(), TemplateRunPolicy{Enabled: true}, TRIGGER_SOURCE_MANUAL); err != nil {
		t.Fatalf("empty run_roles should pass: %v", err)
	}
}

func TestAuthorizeTemplateRun_SkipForCron(t *testing.T) {
	pol := TemplateRunPolicy{
		Enabled:  true,
		RunRoles: []string{"pipeline-admin"},
	}
	if err := AuthorizeTemplateRun(context.Background(), pol, TRIGGER_SOURCE_CRON); err != nil {
		t.Fatalf("cron trigger should skip run_roles: %v", err)
	}
}

func TestEffectiveAuditRoles(t *testing.T) {
	got := EffectiveAuditRoles(nil, []string{"runner"})
	if len(got) != 1 || got[0] != "runner" {
		t.Fatalf("fallback run_roles: %v", got)
	}
	got = EffectiveAuditRoles([]string{"approver"}, []string{"runner"})
	if len(got) != 1 || got[0] != "approver" {
		t.Fatalf("prefer audit_roles: %v", got)
	}
	got = EffectiveAuditRoles([]string{" ", "a", "a"}, []string{"b"})
	if len(got) != 1 || got[0] != "a" {
		t.Fatalf("normalize audit: %v", got)
	}
}

func TestSnapshotRunRoles(t *testing.T) {
	if got := SnapshotRunRoles(nil); len(got) != 0 {
		t.Fatalf("nil => [], got %v", got)
	}
	got := SnapshotRunRoles([]string{" devops ", "release", "devops"})
	if len(got) != 2 || got[0] != "devops" || got[1] != "release" {
		t.Fatalf("snapshot=%v", got)
	}
}

func TestAuthorizePipelineAudit_EmptyRoles(t *testing.T) {
	if err := AuthorizePipelineAudit(context.Background(), nil, nil); err != nil {
		t.Fatalf("empty roles should pass: %v", err)
	}
}

func TestAuthorizePipelineOperate_EmptyRoles(t *testing.T) {
	if err := AuthorizePipelineOperate(context.Background(), nil); err != nil {
		t.Fatalf("empty roles should pass: %v", err)
	}
}

func TestEffectiveNotifyWebhookURL(t *testing.T) {
	p := &PipelineTask{NotifyWebhookURL: " https://a.example/hook "}
	if got := p.EffectiveNotifyWebhookURL(); got != "https://a.example/hook" {
		t.Fatalf("got %s", got)
	}
	p = &PipelineTask{LarkNotifyGroupId: "https://legacy.example/hook"}
	if got := p.EffectiveNotifyWebhookURL(); got != "https://legacy.example/hook" {
		t.Fatalf("legacy url: %s", got)
	}
	p = &PipelineTask{LarkNotifyGroupId: "oc_group_not_url"}
	if got := p.EffectiveNotifyWebhookURL(); got != "" {
		t.Fatalf("non-url group id ignored: %s", got)
	}
}
