package assistant

import (
	"strings"
	"testing"
)

func TestExplainVerifyReportNamesTheFailedRequest(t *testing.T) {
	pack := &ContextPack{
		Links: map[string]string{"ui": "/develop/release-records/rel-1"},
		Resources: map[string]any{
			"verify_report": map[string]any{
				"track_label": "接口报告",
				"items": []any{
					map[string]any{
						"id":         "ev-1",
						"target_url": "http://127.0.0.1:9080/orders",
						"log":        "$ curl -X POST 'http://127.0.0.1:9080/orders'\nhttp 500\n{\"error\":\"boom\"}\n",
						"cases": []map[string]any{
							{
								"name":    "列出订单",
								"method":  "GET",
								"url":     "http://127.0.0.1:9080/orders",
								"expect":  "返回 200",
								"actual":  "HTTP 200",
								"passed":  true,
								"detail":  "响应：{\"items\":[]}",
							},
							{
								"name":    "缺少参数时拒绝创建",
								"method":  "POST",
								"url":     "http://127.0.0.1:9080/orders",
								"expect":  "空请求应返回 400",
								"actual":  "HTTP 500",
								"passed":  false,
								"detail":  "实际 HTTP 500。期望：空请求应返回 400。响应：{\"error\":\"boom\"}",
							},
						},
					},
				},
			},
		},
	}
	ans := ExplainVerifyReport(pack, "怎么才能通过")
	if ans == nil || ans.Markdown == "" {
		t.Fatal("empty answer")
	}
	for _, want := range []string{"缺少参数时拒绝创建", "HTTP 500", "上游返回了错误状态", "通过 1，失败 1", "插件运行日志"} {
		if !strings.Contains(ans.Markdown, want) {
			t.Fatalf("missing %q\n%s", want, ans.Markdown)
		}
	}
	if len(ans.Citations) != 1 || ans.Citations[0].ID != "ev-1" {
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
