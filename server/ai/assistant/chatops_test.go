package assistant

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/infraboard/shipdeck/server/ai/correlate"
)

func TestApplyChatOpsTextParse(t *testing.T) {
	in := &ChatOpsRequest{
		Text: "service_id=svc-1 env=env-2 alert=dd-9 最近2小时 2026-09-09T12:00:00+08:00",
	}
	notes := ApplyChatOpsTextParse(in)
	if in.ServiceID != "svc-1" || in.EnvironmentID != "env-2" {
		t.Fatalf("%+v notes=%v", in, notes)
	}
	if in.ExternalAlertID != "dd-9" {
		t.Fatalf("alert=%s", in.ExternalAlertID)
	}
	if in.WindowEnd == "" || in.WindowStart == "" {
		t.Fatalf("window start=%s end=%s", in.WindowStart, in.WindowEnd)
	}
}

func TestRunChatOps_HelpWithoutIDs(t *testing.T) {
	out, err := RunChatOps(context.Background(), &ChatOpsRequest{Text: "有什么发布"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.ReplyMarkdown, "service_id") {
		t.Fatalf("%s", out.ReplyMarkdown)
	}
	if len(out.DeepLinks) != 0 {
		t.Fatal(out.DeepLinks)
	}
}

func TestRunChatOps_DeepLinks(t *testing.T) {
	fn := func(ctx context.Context, req *correlate.Request) (*ContextPack, error) {
		if req.ServiceID != "svc-1" {
			t.Fatalf("service=%s", req.ServiceID)
		}
		return &ContextPack{
			GeneratedAt: time.Now(),
			Surface:     string(SurfaceAlertChange),
			Resources: map[string]any{
				"candidates": []any{
					map[string]any{
						"id": "sess-1", "label": "ok",
						"ui_path": "/ops/release-sessions/sess-1",
						"digest":  "sha256:abc",
					},
				},
			},
		}, nil
	}
	out, err := RunChatOps(context.Background(), &ChatOpsRequest{
		ServiceID: "svc-1",
		Channel:   "feishu",
		Text:      "刚发了什么",
	}, fn)
	if err != nil {
		t.Fatal(err)
	}
	if out.Channel != "feishu" || out.Engine != "rules" {
		t.Fatalf("%+v", out)
	}
	if len(out.DeepLinks) != 1 || out.DeepLinks[0].UIPath == "" {
		t.Fatalf("%+v", out.DeepLinks)
	}
	if out.TicketWriteback == nil || !out.TicketWriteback.A5Pass() {
		t.Fatalf("ticket_writeback=%+v", out.TicketWriteback)
	}
	if !strings.Contains(out.ReplyMarkdown, "ChatOps") {
		t.Fatalf("%s", out.ReplyMarkdown)
	}
}
