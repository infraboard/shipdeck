package assistant

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/shipdeck/server/ai/correlate"
)

// RunChatOps 通道适配：解析 → correlate → 规则摘要 + 深链（不调 /chat）。
func RunChatOps(ctx context.Context, in *ChatOpsRequest, correlateFn func(context.Context, *correlate.Request) (*ContextPack, error)) (*ChatOpsResponse, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	in.Normalize()
	notes := ApplyChatOpsTextParse(in)

	out := &ChatOpsResponse{
		Engine:     "rules",
		Channel:    in.Channel,
		DeepLinks:  []ChatOpsLink{},
		ParseNotes: notes,
	}

	if in.ServiceID == "" && in.EnvironmentID == "" {
		out.ReplyMarkdown = ChatOpsHelpMarkdown()
		if strings.TrimSpace(in.Text) != "" {
			out.ParseNotes = append(out.ParseNotes, "text 未能解析出 service_id / environment_id")
		}
		return out, nil
	}

	req := &correlate.Request{
		Namespace:         in.Namespace,
		ServiceID:         in.ServiceID,
		EnvironmentID:     in.EnvironmentID,
		ExternalAlertID:   in.ExternalAlertID,
		ExternalTicketURL: in.ExternalTicketURL,
	}
	if in.WindowStart != "" {
		t, err := parseRFC3339(in.WindowStart)
		if err != nil {
			return nil, exception.NewBadRequest("invalid window_start: %s", err.Error())
		}
		req.WindowStart = t
	}
	if in.WindowEnd != "" {
		t, err := parseRFC3339(in.WindowEnd)
		if err != nil {
			return nil, exception.NewBadRequest("invalid window_end: %s", err.Error())
		}
		req.WindowEnd = t
	}

	if correlateFn == nil {
		return nil, exception.NewInternalServerError("correlate fn is nil")
	}
	pack, err := correlateFn(ctx, req)
	if err != nil {
		return nil, err
	}
	if pack != nil {
		pack.Surface = string(SurfaceChatOps)
	}
	preset := strings.TrimSpace(in.Text)
	if preset == "" {
		preset = "列出时间窗内可能相关的发布与制品，并给出 UI 深链"
	}
	rule := ExplainAlertChange(pack, preset)
	var b strings.Builder
	b.WriteString("## ChatOps · 告警→变更\n\n")
	b.WriteString(fmt.Sprintf("_通道：`%s`（只读 + 深链）_\n\n", in.Channel))
	if rule != nil {
		b.WriteString(rule.Markdown)
	}
	out.ReplyMarkdown = b.String()
	out.DeepLinks = deepLinksFromPack(pack)
	out.TicketWriteback = BuildTicketWritebackFromLinks(out.DeepLinks, "")
	if out.TicketWriteback != nil && out.TicketWriteback.Empty {
		out.TicketWriteback = BuildTicketWritebackFromPack(pack)
	}
	if pack != nil {
		out.PackMeta = &PackMeta{
			Surface:     string(SurfaceChatOps),
			GeneratedAt: pack.GeneratedAt,
			Redaction:   pack.Redaction,
		}
	}
	return out, nil
}

func parseRFC3339(v string) (time.Time, error) {
	t, err := time.Parse(time.RFC3339, v)
	if err == nil {
		return t, nil
	}
	return time.Parse(time.RFC3339Nano, v)
}

func deepLinksFromPack(pack *ContextPack) []ChatOpsLink {
	out := []ChatOpsLink{}
	if pack == nil || pack.Resources == nil {
		return out
	}
	raw, _ := pack.Resources["candidates"].([]any)
	for _, item := range raw {
		c, ok := item.(map[string]any)
		if !ok {
			continue
		}
		ui, _ := c["ui_path"].(string)
		if strings.TrimSpace(ui) == "" {
			continue
		}
		id, _ := c["id"].(string)
		label, _ := c["label"].(string)
		digest, _ := c["digest"].(string)
		out = append(out, ChatOpsLink{
			Kind:   "release_session",
			ID:     id,
			Label:  firstNonEmpty(label, id),
			UIPath: ui,
			Digest: digest,
		})
	}
	return out
}
