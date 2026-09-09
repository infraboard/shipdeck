package assistant

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/shipdeck/server/ai/correlate"
)

var (
	reSlackMention = regexp.MustCompile(`<@[A-Z0-9]+>`)
	reTeamsAtTag   = regexp.MustCompile(`(?i)</?at[^>]*>`)
)

// ParseChatOpsChannelRaw 将飞书 / Slack / Teams 入站信封解析为 ChatOpsRequest。
// verification：仅 challenge，不调 correlate；message：含 text；ignored：非目标事件。
func ParseChatOpsChannelRaw(channel string, raw json.RawMessage) (req *ChatOpsRequest, handledAs, challenge string, notes []string, err error) {
	ch := strings.ToLower(strings.TrimSpace(channel))
	notes = []string{}
	if len(raw) == 0 {
		return nil, "", "", notes, exception.NewBadRequest("raw is required")
	}
	switch ch {
	case "feishu", "lark":
		return parseFeishuRaw(raw)
	case "slack":
		return parseSlackRaw(raw)
	case "teams", "msteams":
		return parseTeamsRaw(raw)
	default:
		return nil, "", "", notes, exception.NewBadRequest("channel must be feishu, slack, or teams")
	}
}

func parseFeishuRaw(raw json.RawMessage) (*ChatOpsRequest, string, string, []string, error) {
	notes := []string{"feishu envelope"}
	var root map[string]any
	if err := json.Unmarshal(raw, &root); err != nil {
		return nil, "", "", notes, exception.NewBadRequest("invalid feishu raw json: %s", err.Error())
	}
	// url_verification（新旧 schema）
	if t, _ := root["type"].(string); t == "url_verification" {
		ch, _ := root["challenge"].(string)
		return nil, "verification", ch, notes, nil
	}
	if header, ok := root["header"].(map[string]any); ok {
		if et, _ := header["event_type"].(string); et == "url_verification" {
			ch, _ := root["challenge"].(string)
			return nil, "verification", ch, notes, nil
		}
	}

	text := ""
	if event, ok := root["event"].(map[string]any); ok {
		if msg, ok := event["message"].(map[string]any); ok {
			text = extractFeishuMessageText(msg)
		}
		if text == "" {
			if mtype, _ := event["type"].(string); mtype == "message" {
				if content, ok := event["content"].(map[string]any); ok {
					text, _ = content["text"].(string)
				}
			}
		}
	}
	text = strings.TrimSpace(text)
	if text == "" {
		return nil, "ignored", "", append(notes, "no text message"), nil
	}
	return &ChatOpsRequest{Channel: "feishu", Text: text}, "message", "", notes, nil
}

func extractFeishuMessageText(msg map[string]any) string {
	content, _ := msg["content"].(string)
	if strings.TrimSpace(content) == "" {
		return ""
	}
	var c map[string]any
	if err := json.Unmarshal([]byte(content), &c); err != nil {
		return content
	}
	if t, ok := c["text"].(string); ok {
		return t
	}
	return content
}

func parseSlackRaw(raw json.RawMessage) (*ChatOpsRequest, string, string, []string, error) {
	notes := []string{"slack envelope"}
	var root map[string]any
	if err := json.Unmarshal(raw, &root); err != nil {
		return nil, "", "", notes, exception.NewBadRequest("invalid slack raw json: %s", err.Error())
	}
	if t, _ := root["type"].(string); t == "url_verification" {
		ch, _ := root["challenge"].(string)
		return nil, "verification", ch, notes, nil
	}
	text := ""
	if t, _ := root["type"].(string); t == "event_callback" {
		if event, ok := root["event"].(map[string]any); ok {
			et, _ := event["type"].(string)
			if et == "app_mention" || et == "message" {
				text, _ = event["text"].(string)
			}
		}
	}
	// Slash command 常被中间层转成 JSON：command + text
	if text == "" {
		if cmd, _ := root["command"].(string); strings.TrimSpace(cmd) != "" {
			text, _ = root["text"].(string)
			notes = append(notes, "slack slash command")
		}
	}
	if text == "" {
		if t, _ := root["text"].(string); t != "" && root["type"] == nil {
			text = t
		}
	}
	text = stripSlackMentions(strings.TrimSpace(text))
	if text == "" {
		return nil, "ignored", "", append(notes, "no text message"), nil
	}
	return &ChatOpsRequest{Channel: "slack", Text: text}, "message", "", notes, nil
}

func stripSlackMentions(s string) string {
	return strings.TrimSpace(reSlackMention.ReplaceAllString(s, ""))
}

func parseTeamsRaw(raw json.RawMessage) (*ChatOpsRequest, string, string, []string, error) {
	notes := []string{"teams envelope"}
	var root map[string]any
	if err := json.Unmarshal(raw, &root); err != nil {
		return nil, "", "", notes, exception.NewBadRequest("invalid teams raw json: %s", err.Error())
	}
	// Bot Framework 无 Slack 式 challenge；偶发中间层透传 verification
	if t, _ := root["type"].(string); t == "url_verification" {
		ch, _ := root["challenge"].(string)
		return nil, "verification", ch, notes, nil
	}
	atype, _ := root["type"].(string)
	atype = strings.ToLower(strings.TrimSpace(atype))
	if atype != "" && atype != "message" {
		return nil, "ignored", "", append(notes, "activity type="+atype), nil
	}
	text, _ := root["text"].(string)
	text = stripTeamsMentions(strings.TrimSpace(text))
	if text == "" {
		// 部分客户端把纯文本放在 attachments[0].content
		if atts, ok := root["attachments"].([]any); ok && len(atts) > 0 {
			if a0, ok := atts[0].(map[string]any); ok {
				if c, ok := a0["content"].(string); ok {
					text = stripTeamsMentions(strings.TrimSpace(c))
				}
			}
		}
	}
	if text == "" {
		return nil, "ignored", "", append(notes, "no text message"), nil
	}
	return &ChatOpsRequest{Channel: "teams", Text: text}, "message", "", notes, nil
}

func stripTeamsMentions(s string) string {
	s = reTeamsAtTag.ReplaceAllString(s, "")
	return strings.TrimSpace(s)
}

// FormatChannelReply 生成 Bot 回贴载荷（飞书 / Slack / Teams）。
func FormatChannelReply(channel string, out *ChatOpsResponse) map[string]any {
	ch := strings.ToLower(strings.TrimSpace(channel))
	if out == nil {
		return map[string]any{"ok": false, "error": "empty chatops response"}
	}
	md := strings.TrimSpace(out.ReplyMarkdown)
	links := out.DeepLinks
	switch ch {
	case "feishu", "lark":
		return formatFeishuReply(md, links, out.TicketWriteback)
	case "slack":
		return formatSlackReply(md, links, out.TicketWriteback)
	case "teams", "msteams":
		return formatTeamsReply(md, links, out.TicketWriteback)
	default:
		return map[string]any{
			"text":       md,
			"deep_links": links,
		}
	}
}

func formatFeishuReply(md string, links []ChatOpsLink, tw *TicketWriteback) map[string]any {
	var b strings.Builder
	b.WriteString(md)
	if len(links) > 0 {
		b.WriteString("\n\n深链：\n")
		for _, l := range links {
			b.WriteString(fmt.Sprintf("- %s %s\n", firstNonEmpty(l.Label, l.ID), l.UIPath))
		}
	}
	if tw != nil && !tw.Empty && tw.PasteText != "" {
		b.WriteString("\n工单粘贴：\n")
		b.WriteString(tw.PasteText)
	}
	return map[string]any{
		"msg_type": "text",
		"content": map[string]any{
			"text": b.String(),
		},
	}
}

func formatSlackReply(md string, links []ChatOpsLink, tw *TicketWriteback) map[string]any {
	var b strings.Builder
	b.WriteString(md)
	if len(links) > 0 {
		b.WriteString("\n\n*深链*\n")
		for _, l := range links {
			label := firstNonEmpty(l.Label, l.ID)
			b.WriteString(fmt.Sprintf("• <%s|%s>\n", l.UIPath, label))
		}
	}
	if tw != nil && !tw.Empty && tw.PasteText != "" {
		b.WriteString("\n```")
		b.WriteString(tw.PasteText)
		b.WriteString("```\n")
	}
	text := b.String()
	return map[string]any{
		"response_type": "in_channel",
		"text":          text,
		"blocks": []any{
			map[string]any{
				"type": "section",
				"text": map[string]any{"type": "mrkdwn", "text": text},
			},
		},
	}
}

func formatTeamsReply(md string, links []ChatOpsLink, tw *TicketWriteback) map[string]any {
	var b strings.Builder
	b.WriteString(md)
	if len(links) > 0 {
		b.WriteString("\n\n**深链**\n")
		for _, l := range links {
			label := firstNonEmpty(l.Label, l.ID)
			// Teams 支持 markdown 链接；ui_path 多为相对路径，Bot 侧可拼 UI 基址
			b.WriteString(fmt.Sprintf("- [%s](%s)\n", label, l.UIPath))
		}
	}
	if tw != nil && !tw.Empty && tw.PasteText != "" {
		b.WriteString("\n```\n")
		b.WriteString(tw.PasteText)
		b.WriteString("\n```\n")
	}
	text := b.String()
	return map[string]any{
		"type":       "message",
		"text":       text,
		"textFormat": "markdown",
	}
}

// MergeChatOpsIngressOverrides 将 ingress 显式字段盖到解析结果上。
func MergeChatOpsIngressOverrides(base *ChatOpsRequest, in *ChatOpsIngressRequest) *ChatOpsRequest {
	if base == nil {
		base = &ChatOpsRequest{}
	}
	if in == nil {
		return base
	}
	if in.Namespace != "" {
		base.Namespace = in.Namespace
	}
	if in.Channel != "" {
		base.Channel = in.Channel
	}
	if in.Text != "" {
		base.Text = in.Text
	}
	if in.ServiceID != "" {
		base.ServiceID = in.ServiceID
	}
	if in.EnvironmentID != "" {
		base.EnvironmentID = in.EnvironmentID
	}
	if in.WindowStart != "" {
		base.WindowStart = in.WindowStart
	}
	if in.WindowEnd != "" {
		base.WindowEnd = in.WindowEnd
	}
	if in.ExternalAlertID != "" {
		base.ExternalAlertID = in.ExternalAlertID
	}
	if in.ExternalTicketURL != "" {
		base.ExternalTicketURL = in.ExternalTicketURL
	}
	return base
}

// RunChatOpsIngress 解析原生信封 →（可选）RunChatOps → 通道回贴载荷。
func RunChatOpsIngress(ctx context.Context, in *ChatOpsIngressRequest, correlateFn func(context.Context, *correlate.Request) (*ContextPack, error)) (*ChatOpsIngressResponse, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	in.Normalize()
	if in.Channel == "" {
		return nil, exception.NewBadRequest("channel is required (feishu|slack|teams)")
	}
	parsed, handledAs, challenge, notes, err := ParseChatOpsChannelRaw(in.Channel, in.Raw)
	if err != nil {
		return nil, err
	}
	out := &ChatOpsIngressResponse{
		HandledAs:  handledAs,
		Challenge:  challenge,
		Channel:    in.Channel,
		ParseNotes: notes,
	}
	if handledAs == "verification" {
		out.ChannelReply = map[string]any{"challenge": challenge}
		return out, nil
	}
	if handledAs == "ignored" {
		out.ReplyMarkdown = "（已忽略：非文本消息事件）"
		out.Engine = "rules"
		out.ChannelReply = FormatChannelReply(in.Channel, &ChatOpsResponse{
			ReplyMarkdown: out.ReplyMarkdown,
			Engine:        "rules",
			Channel:       in.Channel,
		})
		return out, nil
	}
	req := MergeChatOpsIngressOverrides(parsed, in)
	req.Normalize()
	co, err := RunChatOps(ctx, req, correlateFn)
	if err != nil {
		return nil, err
	}
	out.ReplyMarkdown = co.ReplyMarkdown
	out.DeepLinks = co.DeepLinks
	out.Engine = co.Engine
	out.Channel = co.Channel
	out.ParseNotes = append(out.ParseNotes, co.ParseNotes...)
	out.PackMeta = co.PackMeta
	out.TicketWriteback = co.TicketWriteback
	out.ChannelReply = FormatChannelReply(co.Channel, co)
	return out, nil
}
