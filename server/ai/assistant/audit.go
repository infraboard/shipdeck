package assistant

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"github.com/infraboard/shipdeck/server/ai/correlate"
	"github.com/infraboard/shipdeck/server/flow/event"
)

// RecordContextPack 审计组装 Pack（不含敏感全文）。
func RecordContextPack(ctx context.Context, pack *ContextPack, subject *Subject) {
	if pack == nil {
		return
	}
	spec := event.NewEventSpec().
		SetNamespace(pack.Namespace).
		SetType(event.TypeAssistantContextPack).
		SetResourceKind(event.ResourceKindAssistant).
		SetResourceName(pack.Surface).
		SetMessage(fmt.Sprintf("组装 Context Pack surface=%s", pack.Surface)).
		SetLabel("surface", pack.Surface).
		SetMeta("scm_missing", strconv.FormatBool(pack.Redaction.SCMMissing)).
		SetMeta("partial", strconv.FormatBool(pack.Redaction.Partial)).
		SetMeta("pack_bytes", strconv.Itoa(packJSONBytes(pack)))
	if subject != nil {
		spec.SetOperator(firstNonEmpty(subject.Name, subject.ID)).
			SetMeta("subject_kind", subject.Kind).
			SetMeta("subject_id", subject.ID)
	}
	if rid := resourceIDFromPack(pack); rid != "" {
		spec.SetMeta("resource_id", rid)
	}
	event.Record(ctx, spec)
}

// RecordChat 审计页内对话（不存完整 Prompt/回答）。
func RecordChat(ctx context.Context, pack *ContextPack, subject *Subject, engine string, citationCount int) {
	if pack == nil {
		return
	}
	spec := event.NewEventSpec().
		SetNamespace(pack.Namespace).
		SetType(event.TypeAssistantChat).
		SetResourceKind(event.ResourceKindAssistant).
		SetResourceName(pack.Surface).
		SetMessage(fmt.Sprintf("助手对话 surface=%s engine=%s", pack.Surface, engine)).
		SetLabel("surface", pack.Surface).
		SetMeta("engine", strings.TrimSpace(engine)).
		SetMeta("citation_count", strconv.Itoa(citationCount)).
		SetMeta("pack_bytes", strconv.Itoa(packJSONBytes(pack)))
	if subject != nil {
		spec.SetOperator(firstNonEmpty(subject.Name, subject.ID)).
			SetMeta("subject_kind", subject.Kind).
			SetMeta("subject_id", subject.ID)
	}
	if rid := resourceIDFromPack(pack); rid != "" {
		spec.SetMeta("resource_id", rid)
	}
	event.Record(ctx, spec)
}

// RecordCorrelateChanges 审计告警→变更关联。
func RecordCorrelateChanges(ctx context.Context, pack *ContextPack, subject *Subject, in *correlate.Request) {
	if pack == nil {
		return
	}
	count := 0
	if cands, ok := pack.Resources["candidates"].([]any); ok {
		count = len(cands)
	}
	spec := event.NewEventSpec().
		SetNamespace(pack.Namespace).
		SetType(event.TypeAssistantCorrelateChanges).
		SetResourceKind(event.ResourceKindAssistant).
		SetResourceName(pack.Surface).
		SetMessage(fmt.Sprintf("告警变更关联 candidates=%d", count)).
		SetLabel("surface", pack.Surface).
		SetMeta("candidate_count", strconv.Itoa(count)).
		SetMeta("pack_bytes", strconv.Itoa(packJSONBytes(pack)))
	if in != nil {
		spec.SetMeta("service_id", in.ServiceID).
			SetMeta("environment_id", in.EnvironmentID).
			SetMeta("external_alert_id", in.ExternalAlertID)
	}
	if subject != nil {
		spec.SetOperator(firstNonEmpty(subject.Name, subject.ID)).
			SetMeta("subject_kind", subject.Kind).
			SetMeta("subject_id", subject.ID)
	}
	event.Record(ctx, spec)
}

// RecordReportExcerpt 审计证据报告摘录（不存全文）。
func RecordReportExcerpt(ctx context.Context, out *ReportExcerptResponse, subject *Subject, namespace string) {
	if out == nil {
		return
	}
	spec := event.NewEventSpec().
		SetNamespace(namespace).
		SetType(event.TypeAssistantReportExcerpt).
		SetResourceKind(event.ResourceKindAssistant).
		SetResourceName(out.EvidenceID).
		SetMessage(fmt.Sprintf("证据报告摘录 evidence_id=%s chars=%d", out.EvidenceID, out.Chars)).
		SetMeta("evidence_id", out.EvidenceID).
		SetMeta("chars", strconv.Itoa(out.Chars)).
		SetMeta("truncated", strconv.FormatBool(out.Truncated)).
		SetMeta("has_report", strconv.FormatBool(out.HasReport))
	if subject != nil {
		spec.SetOperator(firstNonEmpty(subject.Name, subject.ID)).
			SetMeta("subject_kind", subject.Kind).
			SetMeta("subject_id", subject.ID)
	}
	event.Record(ctx, spec)
}

// RecordChatOps 审计值班通道查询（不存完整群消息全文时可仅记摘要长度）。
func RecordChatOps(ctx context.Context, out *ChatOpsResponse, subject *Subject, in *ChatOpsRequest) {
	if out == nil {
		return
	}
	ns := ""
	if in != nil {
		ns = in.Namespace
	}
	channel := "webhook"
	if in != nil && in.Channel != "" {
		channel = in.Channel
	}
	spec := event.NewEventSpec().
		SetNamespace(ns).
		SetType(event.TypeAssistantChatOps).
		SetResourceKind(event.ResourceKindAssistant).
		SetResourceName(channel).
		SetMessage(fmt.Sprintf("ChatOps deep_links=%d", len(out.DeepLinks))).
		SetMeta("deep_link_count", strconv.Itoa(len(out.DeepLinks))).
		SetMeta("reply_chars", strconv.Itoa(len([]rune(out.ReplyMarkdown))))
	if in != nil {
		spec.SetMeta("channel", in.Channel).
			SetMeta("service_id", in.ServiceID).
			SetMeta("environment_id", in.EnvironmentID).
			SetMeta("external_alert_id", in.ExternalAlertID)
	}
	if subject != nil {
		spec.SetOperator(firstNonEmpty(subject.Name, subject.ID)).
			SetMeta("subject_kind", subject.Kind).
			SetMeta("subject_id", subject.ID)
	}
	event.Record(ctx, spec)
}

func resourceIDFromPack(pack *ContextPack) string {
	if pack == nil || pack.Resources == nil {
		return ""
	}
	if res, ok := pack.Resources["task"].(map[string]any); ok {
		if id, _ := res["id"].(string); strings.TrimSpace(id) != "" {
			return id
		}
	}
	if res, ok := pack.Resources["artifact"].(map[string]any); ok {
		if id, _ := res["id"].(string); strings.TrimSpace(id) != "" {
			return id
		}
	}
	return ""
}

func packJSONBytes(pack *ContextPack) int {
	if pack == nil {
		return 0
	}
	b, err := json.Marshal(pack)
	if err != nil {
		return 0
	}
	return len(b)
}
