package crontab

import "testing"

func TestValidateTarget_Job(t *testing.T) {
	err := ValidateTarget(TARGET_TYPE_JOB, map[string]any{
		"job_name": "build",
		"env_name": "dev",
	})
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}

	err = ValidateTarget(TARGET_TYPE_JOB, map[string]any{
		"job_name": "build",
	})
	if err == nil {
		t.Fatal("expected env_name required")
	}
}

func TestValidateTarget_PipelineTemplate(t *testing.T) {
	if err := ValidateTarget(TARGET_TYPE_PIPELINE_TEMPLATE, map[string]any{
		"template_id": "tpl-1",
	}); err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if err := ValidateTarget(TARGET_TYPE_PIPELINE_TEMPLATE, map[string]any{}); err == nil {
		t.Fatal("expected template_id required")
	}
}

func TestParseTarget_PipelineTemplateEnvOverlay(t *testing.T) {
	raw, err := ParseTarget(TARGET_TYPE_PIPELINE_TEMPLATE, map[string]any{
		"template_id": "tpl-1",
		"env_name":    "staging",
		"params":      map[string]any{"branch": "main"},
		"agent_label": map[string]any{"region": "cn"},
	})
	if err != nil {
		t.Fatal(err)
	}
	pt, ok := raw.(*PipelineTemplateTarget)
	if !ok || pt.TemplateId != "tpl-1" || pt.EnvName != "staging" {
		t.Fatalf("%#v", raw)
	}
	if pt.Params["branch"] != "main" || pt.AgentLabel["region"] != "cn" {
		t.Fatalf("%#v", pt)
	}
}

func TestValidateTarget_TriggerPolicy(t *testing.T) {
	if err := ValidateTarget(TARGET_TYPE_TRIGGER_POLICY, map[string]any{
		"policy_id": "pol-1",
	}); err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if err := ValidateTarget(TARGET_TYPE_TRIGGER_POLICY, map[string]any{}); err == nil {
		t.Fatal("expected policy_id required")
	}
}

func TestComputeNextTriggeredAt(t *testing.T) {
	from := mustParseTime(t, "2026-01-01T00:00:00Z")
	next, err := ComputeNextTriggeredAt("@every 1h", "UTC", from)
	if err != nil {
		t.Fatalf("ComputeNextTriggeredAt: %v", err)
	}
	if next == nil || !next.After(from) {
		t.Fatalf("next=%v should be after from", next)
	}
}

func TestResolveNextTriggeredAt_Disabled(t *testing.T) {
	f := false
	next, err := ResolveNextTriggeredAt(&ScheduleSpec{
		Enabled:  &f,
		CronExpr: "@every 1m",
	}, mustParseTime(t, "2026-01-01T00:00:00Z"))
	if err != nil {
		t.Fatal(err)
	}
	if next != nil {
		t.Fatalf("disabled should return nil next, got %v", next)
	}
}
