package assistant

import (
	"strings"
	"testing"
)

func TestExplainVerifyReportUsesExitNotReportShape(t *testing.T) {
	pack := &ContextPack{
		Links: map[string]string{"ui": "/develop/release-records/rel-1"},
		Resources: map[string]any{
			"verify_report": map[string]any{
				"track_label": "端到端报告",
				"items": []any{
					map[string]any{
						"id":               "ev-1",
						"target_url":       "http://127.0.0.1:9080/",
						"status":           "failed",
						"summary":          "exit 1",
						"has_report":       true,
						"report_name":      "playwright.html",
						"report_format":    "html",
						"pipeline_task_id": "task-1",
					},
					map[string]any{
						"id":         "ev-2",
						"status":     "succeeded",
						"has_report": false,
					},
				},
			},
		},
	}
	ans := ExplainVerifyReport(pack, "怎么才能通过")
	if ans == nil || ans.Markdown == "" {
		t.Fatal("empty answer")
	}
	for _, want := range []string{"成功 1，失败 1", "playwright.html", "html", "task-1", "这次没有报告", "不解析"} {
		if !strings.Contains(ans.Markdown, want) {
			t.Fatalf("missing %q\n%s", want, ans.Markdown)
		}
	}
	if strings.Contains(ans.Markdown, "期望") || strings.Contains(ans.Markdown, "检查合计") {
		t.Fatalf("still interpreting a case table\n%s", ans.Markdown)
	}
	if len(ans.Citations) != 2 || ans.Citations[0].ID != "ev-1" {
		t.Fatalf("citations = %#v", ans.Citations)
	}
}

func TestRedactVerifySecrets(t *testing.T) {
	got := redactVerifySecrets("body password=hunter2 secret=abc")
	if strings.Contains(got, "hunter2") || strings.Contains(got, "abc") {
		t.Fatalf("secret leaked: %s", got)
	}
	if !strings.Contains(got, "password=<redacted>") || !strings.Contains(got, "secret=<redacted>") {
		t.Fatalf("got %s", got)
	}
}

func TestParseSurfaceVerifyReport(t *testing.T) {
	if _, err := ParseSurface("verify_report"); err != nil {
		t.Fatal(err)
	}
}
