package assistant

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
)

func TestParseFeishuURLVerification(t *testing.T) {
	raw := json.RawMessage(`{"type":"url_verification","challenge":"abc123","token":"t"}`)
	_, handled, ch, _, err := ParseChatOpsChannelRaw("feishu", raw)
	if err != nil {
		t.Fatal(err)
	}
	if handled != "verification" || ch != "abc123" {
		t.Fatalf("handled=%s challenge=%s", handled, ch)
	}
}

func TestParseFeishuMessage(t *testing.T) {
	raw := json.RawMessage(`{
	  "schema":"2.0",
	  "header":{"event_type":"im.message.receive_v1"},
	  "event":{"message":{"message_type":"text","content":"{\"text\":\"service_id=svc1 environment_id=env1 最近2小时\"}"}}
	}`)
	req, handled, _, _, err := ParseChatOpsChannelRaw("feishu", raw)
	if err != nil {
		t.Fatal(err)
	}
	if handled != "message" || req == nil {
		t.Fatalf("handled=%s req=%v", handled, req)
	}
	if !strings.Contains(req.Text, "service_id=svc1") {
		t.Fatalf("text=%q", req.Text)
	}
	if req.Channel != "feishu" {
		t.Fatalf("channel=%s", req.Channel)
	}
}

func TestParseSlackAppMention(t *testing.T) {
	raw := json.RawMessage(`{
	  "type":"event_callback",
	  "event":{"type":"app_mention","text":"<@U123> service_id=svc-x env=env-y"}
	}`)
	req, handled, _, _, err := ParseChatOpsChannelRaw("slack", raw)
	if err != nil {
		t.Fatal(err)
	}
	if handled != "message" || req == nil {
		t.Fatal(handled)
	}
	if strings.Contains(req.Text, "<@") {
		t.Fatalf("mention not stripped: %q", req.Text)
	}
	if !strings.Contains(req.Text, "service_id=svc-x") {
		t.Fatalf("text=%q", req.Text)
	}
}

func TestFormatChannelReplyFeishuSlack(t *testing.T) {
	co := &ChatOpsResponse{
		ReplyMarkdown: "## ChatOps\nok",
		DeepLinks:     []ChatOpsLink{{Label: "sess", UIPath: "/ops/release-sessions/1"}},
		Engine:        "rules",
		Channel:       "feishu",
	}
	fe := FormatChannelReply("feishu", co)
	content, _ := fe["content"].(map[string]any)
	if content == nil || content["text"] == nil {
		t.Fatalf("feishu reply: %#v", fe)
	}
	sl := FormatChannelReply("slack", co)
	if sl["text"] == nil || sl["blocks"] == nil {
		t.Fatalf("slack reply: %#v", sl)
	}
}

func TestParseTeamsMessage(t *testing.T) {
	raw := json.RawMessage(`{
	  "type":"message",
	  "text":"<at>ShipDeck</at> service_id=svc-t environment_id=env-t 最近2小时"
	}`)
	req, handled, _, _, err := ParseChatOpsChannelRaw("teams", raw)
	if err != nil {
		t.Fatal(err)
	}
	if handled != "message" || req == nil {
		t.Fatalf("handled=%s", handled)
	}
	if strings.Contains(strings.ToLower(req.Text), "<at>") {
		t.Fatalf("at tag not stripped: %q", req.Text)
	}
	if !strings.Contains(req.Text, "service_id=svc-t") {
		t.Fatalf("text=%q", req.Text)
	}
	if req.Channel != "teams" {
		t.Fatalf("channel=%s", req.Channel)
	}
}

func TestParseTeamsIgnoredActivity(t *testing.T) {
	raw := json.RawMessage(`{"type":"conversationUpdate","membersAdded":[]}`)
	_, handled, _, _, err := ParseChatOpsChannelRaw("teams", raw)
	if err != nil {
		t.Fatal(err)
	}
	if handled != "ignored" {
		t.Fatalf("handled=%s", handled)
	}
}

func TestFormatChannelReplyTeams(t *testing.T) {
	co := &ChatOpsResponse{
		ReplyMarkdown: "## ChatOps\nok",
		DeepLinks:     []ChatOpsLink{{Label: "sess", UIPath: "/ops/release-sessions/1"}},
		Engine:        "rules",
		Channel:       "teams",
	}
	tm := FormatChannelReply("teams", co)
	if tm["type"] != "message" || tm["textFormat"] != "markdown" {
		t.Fatalf("%#v", tm)
	}
	text, _ := tm["text"].(string)
	if !strings.Contains(text, "sess") {
		t.Fatalf("text=%q", text)
	}
}

func TestRunChatOpsIngressVerification(t *testing.T) {
	in := &ChatOpsIngressRequest{
		Channel: "slack",
		Raw:     json.RawMessage(`{"type":"url_verification","challenge":"c1"}`),
	}
	out, err := RunChatOpsIngress(context.Background(), in, nil)
	if err != nil {
		t.Fatal(err)
	}
	if out.HandledAs != "verification" || out.Challenge != "c1" {
		t.Fatalf("%#v", out)
	}
}
