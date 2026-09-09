package assistant

import (
	"strings"
	"testing"
)

func TestTruncateAndRedactLog(t *testing.T) {
	raw := "ok line\npassword=super-secret\nBearer abcdef\ntail"
	out, truncated := TruncateAndRedactLog(raw, 10_000)
	if truncated {
		t.Fatal("expected not truncated")
	}
	if strings.Contains(out, "super-secret") || strings.Contains(out, "abcdef") {
		t.Fatalf("secret leaked: %q", out)
	}
	if !strings.Contains(out, "password=***") {
		t.Fatalf("expected masked password, got %q", out)
	}

	long := strings.Repeat("x", 100)
	out2, truncated2 := TruncateAndRedactLog(long, 10)
	if !truncated2 {
		t.Fatal("expected truncated")
	}
	if len([]rune(out2)) != 10 {
		t.Fatalf("len=%d", len([]rune(out2)))
	}
}

func TestExplainAlertChange_HasSessionCitation(t *testing.T) {
	pack := &ContextPack{
		Surface: string(SurfaceAlertChange),
		Resources: map[string]any{
			"alert": map[string]any{"service_id": "svc1", "environment_id": "env1"},
			"candidates": []any{
				map[string]any{
					"id": "sess-1", "label": "direct / succeeded",
					"ui_path": "/ops/release-sessions/sess-1", "digest": "sha256:abc",
				},
			},
		},
	}
	ans := ExplainAlertChange(pack, "刚发了什么")
	if !strings.Contains(ans.Markdown, "告警 → 变更") {
		t.Fatal(ans.Markdown)
	}
	found := false
	for _, c := range ans.Citations {
		if c.Kind == "release_session" && c.UIPath != "" {
			found = true
		}
	}
	if !found {
		t.Fatalf("%+v", ans.Citations)
	}
}

func TestExplainArtifactQuality_HasGateAndEvidence(t *testing.T) {
	pack := &ContextPack{
		Surface: string(SurfaceArtifactQuality),
		Resources: map[string]any{
			"artifact": map[string]any{"id": "art-1", "digest": "sha256:dead"},
			"quality_eval": map[string]any{
				"result":       "fail",
				"blocked":      true,
				"reasons":      []string{"coverage below gate"},
				"failed_kinds": []string{"coverage"},
			},
			"evidences": []any{
				map[string]any{
					"id": "ev-1", "kind": "coverage", "status": "succeeded",
					"summary": "line 40%", "has_report": true,
					"metrics": map[string]any{"line_rate": 0.4, "diff_rate": 0.5},
				},
			},
		},
		Links: map[string]string{"ui": "/develop/artifacts/art-1"},
		SCM:   &SCMBlock{Repository: "g/svc", GitSHA: "abc123"},
	}
	ans := ExplainArtifactQuality(pack, "门禁为啥挂")
	if !strings.Contains(ans.Markdown, "制品门禁") || !strings.Contains(ans.Markdown, "coverage") {
		t.Fatalf("%s", ans.Markdown)
	}
	if !strings.Contains(ans.Markdown, "get_report_excerpt") {
		t.Fatalf("expected report excerpt hint: %s", ans.Markdown)
	}
	if !strings.Contains(ans.Markdown, "待补测行") || !strings.Contains(ans.Markdown, "diff_rate") {
		t.Fatalf("expected diff coverage guidance: %s", ans.Markdown)
	}
	if !strings.Contains(ans.Markdown, "查看增量覆盖") {
		t.Fatalf("expected product CTA hint: %s", ans.Markdown)
	}
	if len(ans.SuggestedActions) == 0 {
		t.Fatal("expected suggested actions")
	}
}

func TestExplainReleaseSession_WriteActionConfirm(t *testing.T) {
	pack := &ContextPack{
		Surface: string(SurfaceReleaseSession),
		Resources: map[string]any{
			"session": map[string]any{
				"id": "sess-1", "status": "awaiting_user", "session_type": "direct",
				"available_actions": []string{"complete", "deploy.roll"},
				"progress":          map[string]any{"phase_hint": "待办结", "verified": true},
			},
		},
		Links: map[string]string{"ui": "/ops/release-sessions/sess-1"},
	}
	ans := ExplainReleaseSession(pack, "")
	found := false
	for _, a := range ans.SuggestedActions {
		if a.ID == "session_complete" && a.RequiresConfirm && strings.Contains(a.UIPath, "action=complete") {
			found = true
		}
	}
	if !found {
		t.Fatalf("%+v", ans.SuggestedActions)
	}
}

func TestExplainReleaseSession_HasCitation(t *testing.T) {
	pack := &ContextPack{
		Surface: string(SurfaceReleaseSession),
		Resources: map[string]any{
			"session": map[string]any{
				"id": "sess-1", "status": "awaiting_user", "session_type": "canary",
				"available_actions": []string{"promote_weight", "ack_verify"},
				"progress":          map[string]any{"phase_hint": "金丝雀 10%", "verified": false},
			},
			"quality_eval": map[string]any{"result": "pass", "blocked": false},
			"artifact":     map[string]any{"id": "art-1"},
		},
		Links: map[string]string{"ui": "/ops/release-sessions/sess-1"},
		SCM:   &SCMBlock{GitSHA: "abc", Repository: "g/svc"},
	}
	ans := ExplainReleaseSession(pack, "能否推进？")
	if !strings.Contains(ans.Markdown, "发布会话") || !strings.Contains(ans.Markdown, "canary") {
		t.Fatalf("%s", ans.Markdown)
	}
	found := false
	for _, c := range ans.Citations {
		if c.Kind == "release_session" && c.UIPath != "" {
			found = true
		}
	}
	if !found {
		t.Fatalf("%+v", ans.Citations)
	}
	if len(ans.SuggestedActions) == 0 {
		t.Fatal("expected actions")
	}
}

func TestExplainGeneric_GuidesAndLinks(t *testing.T) {
	pack := &ContextPack{
		Surface: string(SurfaceGeneric),
		Resources: map[string]any{
			"entry": map[string]any{"mode": "global"},
		},
		Links: map[string]string{
			"pipeline_tasks": "/develop/pipelines/tasks",
			"artifacts":      "/develop/artifacts",
		},
		Knowledge: []any{
			map[string]any{"id": "kb1", "title": "入门", "body": "先看任务页"},
		},
	}
	ans := ExplainGeneric(pack, "")
	if !strings.Contains(ans.Markdown, "全局") {
		t.Fatalf("%s", ans.Markdown)
	}
	ans2 := ExplainGeneric(pack, "流水线失败怎么查")
	if !strings.Contains(ans2.Markdown, "pipeline_task_failed") {
		t.Fatalf("%s", ans2.Markdown)
	}
	if len(ans2.SuggestedActions) == 0 {
		t.Fatal("expected deep links")
	}
	found := false
	for _, c := range ans2.Citations {
		if c.Kind == "runbook" {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected runbook citation: %+v", ans2.Citations)
	}
}

func TestReportExcerptRequest_Normalize(t *testing.T) {
	r := &ReportExcerptRequest{EvidenceID: " ev1 ", MaxChars: 0}
	if err := r.Validate(); err != nil {
		t.Fatal(err)
	}
	if r.EvidenceID != "ev1" || r.MaxChars != 8192 {
		t.Fatalf("%+v", r)
	}
	r.MaxChars = 999999
	r.Normalize()
	if r.MaxChars != 65536 {
		t.Fatalf("cap=%d", r.MaxChars)
	}
}

func TestExplainPipelineTaskFailed_HasCitation(t *testing.T) {
	pack := &ContextPack{
		Surface: string(SurfacePipelineTaskFailed),
		Resources: map[string]any{
			"task": map[string]any{
				"id":           "task-1",
				"fail_code":    "AGENT_OFFLINE_ACTIVE",
				"message":      "agent gone",
				"ref_job_name": "build",
				"status":       "FAILED",
			},
		},
		Links: map[string]string{"ui": "/develop/pipelines/tasks/task-1"},
		SCM:   &SCMBlock{Repository: "g/svc", GitSHA: "abc123"},
	}
	ans := ExplainPipelineTaskFailed(pack, "解释这次失败")
	if ans == nil || ans.Markdown == "" {
		t.Fatal("empty answer")
	}
	if len(ans.Citations) == 0 {
		t.Fatal("expected citations")
	}
	if ans.Citations[0].Kind != "pipeline_task" || ans.Citations[0].ID != "task-1" {
		t.Fatalf("citation=%+v", ans.Citations[0])
	}
	if !strings.Contains(ans.Markdown, "AGENT_OFFLINE_ACTIVE") {
		t.Fatalf("missing fail code in %s", ans.Markdown)
	}
	if len(ans.SuggestedActions) == 0 {
		t.Fatal("expected suggested actions")
	}
}

func TestExplainPipelineTaskFailed_QualityEvalCitation(t *testing.T) {
	pack := &ContextPack{
		Surface: string(SurfacePipelineTaskFailed),
		Resources: map[string]any{
			"task": map[string]any{
				"id":        "task-2",
				"fail_code": "SCRIPT_FAILED",
				"status":    "FAILED",
			},
			"artifact": map[string]any{"id": "art-1"},
			"quality_eval": map[string]any{
				"result":  "failed",
				"blocked": true,
				"reasons": []string{"coverage below gate"},
			},
		},
		Links: map[string]string{"ui": "/develop/pipelines/tasks/task-2"},
	}
	ans := ExplainPipelineTaskFailed(pack, "")
	if !strings.Contains(ans.Markdown, "制品门禁") || !strings.Contains(ans.Markdown, "coverage below gate") {
		t.Fatalf("expected quality_eval in markdown: %s", ans.Markdown)
	}
	found := false
	for _, c := range ans.Citations {
		if c.Kind == "evidence" {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("expected evidence citation, got %+v", ans.Citations)
	}
}

func TestExplainPipelineTaskFailed_RunbookCitation(t *testing.T) {
	pack := &ContextPack{
		Surface: string(SurfacePipelineTaskFailed),
		Resources: map[string]any{
			"task": map[string]any{"id": "task-3", "fail_code": "AGENT_OFFLINE_ACTIVE", "status": "FAILED"},
		},
		Knowledge: []any{
			map[string]any{
				"id":    "kb1",
				"title": "Agent 离线排障",
				"body":  "1. 检查心跳\npassword=should-mask",
			},
		},
		Links: map[string]string{"ui": "/develop/pipelines/tasks/task-3"},
	}
	ans := ExplainPipelineTaskFailed(pack, "")
	if !strings.Contains(ans.Markdown, "空间 Runbook") || !strings.Contains(ans.Markdown, "Agent 离线排障") {
		t.Fatalf("expected runbook section: %s", ans.Markdown)
	}
	found := false
	for _, c := range ans.Citations {
		if c.Kind == "runbook" && c.ID == "kb1" {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("expected runbook citation: %+v", ans.Citations)
	}
}

func TestEnforcePackSizeLimit(t *testing.T) {
	pack := &ContextPack{
		Resources: map[string]any{
			"task":          map[string]any{"id": "t1", "message": strings.Repeat("m", 500)},
			"task_log_tail": strings.Repeat("L", DefaultPackMaxJSONKiB*1024),
		},
		Knowledge: []any{map[string]any{"body": "x"}},
	}
	enforcePackSizeLimit(pack)
	if !pack.Redaction.Partial {
		t.Fatal("expected partial")
	}
	if _, ok := pack.Resources["task_log_tail"]; ok {
		t.Fatal("expected task_log_tail dropped")
	}
	if len(pack.Knowledge) != 0 {
		t.Fatal("expected knowledge dropped")
	}
}

func TestParseSurface(t *testing.T) {
	if _, err := ParseSurface("pipeline_task_failed"); err != nil {
		t.Fatal(err)
	}
	if _, err := ParseSurface("nope"); err == nil {
		t.Fatal("expected error")
	}
}
