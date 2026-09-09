package assistant

import (
	"fmt"
	"strings"
)

// TicketWriteback A5：工单系统「疑似变更」字段回写契约。
type TicketWriteback struct {
	// SuggestedChangePath 相对 UI 路径（工单侧拼接 ShipDeck Origin）。
	SuggestedChangePath string `json:"suggested_change_path,omitempty"`
	// AbsoluteHint 说明如何拼绝对 URL（不绑定部署域名）。
	AbsoluteHint string `json:"absolute_hint,omitempty"`
	SessionID    string `json:"session_id,omitempty"`
	Digest       string `json:"digest,omitempty"`
	ArtifactID   string `json:"artifact_id,omitempty"`
	GitSHA       string `json:"git_sha,omitempty"`
	Label        string `json:"label,omitempty"`
	// PasteText 可直接贴进工单评论的一行摘要。
	PasteText string `json:"paste_text,omitempty"`
	Empty     bool   `json:"empty" description:"无候选时为 true"`
	Reason    string `json:"reason,omitempty"`
}

// BuildTicketWritebackFromPack 取 candidates[0] 生成工单回写块。
func BuildTicketWritebackFromPack(pack *ContextPack) *TicketWriteback {
	if pack == nil || pack.Resources == nil {
		return &TicketWriteback{Empty: true, Reason: "无 Pack"}
	}
	raw, _ := pack.Resources["candidates"].([]any)
	if len(raw) == 0 {
		reason := "时间窗内无候选发布会话"
		if len(pack.Notes) > 0 {
			reason = pack.Notes[0]
		}
		return &TicketWriteback{Empty: true, Reason: reason}
	}
	c, ok := raw[0].(map[string]any)
	if !ok {
		return &TicketWriteback{Empty: true, Reason: "候选格式异常"}
	}
	return ticketWritebackFromCandidateMap(c)
}

// BuildTicketWritebackFromLinks 取 deep_links[0]。
func BuildTicketWritebackFromLinks(links []ChatOpsLink, emptyReason string) *TicketWriteback {
	if len(links) == 0 {
		return &TicketWriteback{Empty: true, Reason: firstNonEmpty(emptyReason, "无深链")}
	}
	l := links[0]
	tw := &TicketWriteback{
		SuggestedChangePath: strings.TrimSpace(l.UIPath),
		SessionID:           strings.TrimSpace(l.ID),
		Digest:              strings.TrimSpace(l.Digest),
		Label:               strings.TrimSpace(l.Label),
		AbsoluteHint:        "绝对 URL = {SHIPDECK_ORIGIN}" + strings.TrimSpace(l.UIPath),
	}
	tw.PasteText = formatTicketPaste(tw)
	return tw
}

func ticketWritebackFromCandidateMap(c map[string]any) *TicketWriteback {
	ui, _ := c["ui_path"].(string)
	id, _ := c["id"].(string)
	label, _ := c["label"].(string)
	digest, _ := c["digest"].(string)
	artID, _ := c["artifact_id"].(string)
	sha, _ := c["git_sha"].(string)
	tw := &TicketWriteback{
		SuggestedChangePath: strings.TrimSpace(ui),
		SessionID:           strings.TrimSpace(id),
		Digest:              strings.TrimSpace(digest),
		ArtifactID:          strings.TrimSpace(artID),
		GitSHA:              strings.TrimSpace(sha),
		Label:               strings.TrimSpace(label),
		AbsoluteHint:        "绝对 URL = {SHIPDECK_ORIGIN}" + strings.TrimSpace(ui),
	}
	if tw.SuggestedChangePath == "" && tw.Digest == "" {
		tw.Empty = true
		tw.Reason = "首条候选缺少 ui_path 与 digest"
		return tw
	}
	tw.PasteText = formatTicketPaste(tw)
	return tw
}

func formatTicketPaste(tw *TicketWriteback) string {
	if tw == nil {
		return ""
	}
	parts := []string{"ShipDeck 疑似变更"}
	if tw.Label != "" {
		parts = append(parts, tw.Label)
	}
	if tw.SessionID != "" {
		parts = append(parts, "session="+tw.SessionID)
	}
	if tw.Digest != "" {
		parts = append(parts, "digest="+tw.Digest)
	}
	if tw.GitSHA != "" {
		parts = append(parts, "sha="+tw.GitSHA)
	}
	if tw.SuggestedChangePath != "" {
		parts = append(parts, "path="+tw.SuggestedChangePath)
	}
	return strings.Join(parts, " | ")
}

// A5Pass 契约级通过：有 session 路径或 digest 之一即可挂工单。
func (t *TicketWriteback) A5Pass() bool {
	if t == nil || t.Empty {
		return false
	}
	return strings.TrimSpace(t.SuggestedChangePath) != "" || strings.TrimSpace(t.Digest) != ""
}

func (t *TicketWriteback) String() string {
	if t == nil {
		return ""
	}
	return fmt.Sprintf("path=%s digest=%s empty=%v", t.SuggestedChangePath, t.Digest, t.Empty)
}
