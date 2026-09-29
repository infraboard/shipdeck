package impl

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/shipdeck/server/ai/assistant"
	"github.com/infraboard/shipdeck/server/ai/correlate"
	"github.com/infraboard/shipdeck/server/ai/provider"
	"github.com/infraboard/shipdeck/server/mcenter/token"
)

func (i *AssistantServiceImpl) GetCatalog(ctx context.Context) *assistant.AICatalog {
	c := assistant.DefaultAICatalog()
	assistant.ApplyAgentDebugCatalog(c)
	c.PermissionGuide = assistant.DefaultPermissionGuide()
	c.Credential = assistant.BuildCatalogCredential(ctx)
	if c.Credential != nil && c.Credential.DebugSurface {
		c.PermissionGuide = assistant.DebugPermissionGuide()
	}
	assistant.EnrichMCPInstallAvailability(c.MCPInstall)
	if tk := token.GetTokenFromCtx(ctx); tk != nil {
		c.BoundNamespace = tk.CurrentNamespace()
	}
	if c.Credential != nil {
		c.SuggestedAudience = assistant.SuggestAudienceFromRoles(c.Credential.Roles)
		c.SuggestedAudienceNote = assistant.SuggestAudienceNote(c.SuggestedAudience)
	}
	if c.BoundNamespace != "" {
		if view, err := i.GetAgentPolicy(ctx, c.BoundNamespace); err == nil {
			c.AgentPolicy = view
		} else {
			c.AgentPolicy = assistant.NewUnrestrictedAgentPolicyView(c.BoundNamespace)
		}
	}
	if p := provider.TryService(); p != nil && c.BoundNamespace != "" {
		if c.Limits != nil {
			q := p.QuotaPolicyFor(ctx, c.BoundNamespace)
			c.Limits.SpaceRPM = q.SpaceRPM
			c.Limits.SpaceDailyTokens = q.SpaceDailyTokens
			c.Limits.MaxInflightPerSpace = q.MaxInflightPerSpace
			c.Limits.MaxInflightPerUser = q.MaxInflightPerUser
			c.Limits.QuotaBackend = q.Backend
		}
		if p.EnabledFor(ctx, c.BoundNamespace) {
			c.LLMEnabled = true
			for _, e := range c.Engines {
				if e != nil && e.Value == "llm" {
					e.Disabled = false
				}
			}
		} else {
			c.LLMEnabled = false
			for _, e := range c.Engines {
				if e != nil && e.Value == "llm" {
					e.Disabled = true
				}
			}
		}
	}
	return c
}

func (i *AssistantServiceImpl) BuildContextPack(ctx context.Context, ref *assistant.ContextRef) (*assistant.ContextPack, error) {
	if ref == nil {
		return nil, exception.NewBadRequest("context ref is required")
	}
	ref.Normalize()
	if err := assistant.EnforceAPIKeyNamespace(ctx, &ref.Namespace); err != nil {
		return nil, err
	}
	if ref.Namespace == "" {
		if tk := token.GetTokenFromCtx(ctx); tk != nil {
			ref.Namespace = tk.CurrentNamespace()
		}
	}
	subject := subjectFromCtx(ctx)
	pack, err := assistant.BuildPack(ctx, ref, subject)
	if err != nil {
		return nil, err
	}
	assistant.RecordContextPack(ctx, pack, subject)
	i.log.Info().
		Str("surface", ref.Surface).
		Str("resource_id", ref.ResourceID).
		Str("namespace", pack.Namespace).
		Msg("assistant.context_pack")
	return pack, nil
}

func (i *AssistantServiceImpl) CorrelateChanges(ctx context.Context, in *correlate.Request) (*assistant.ContextPack, error) {
	if in == nil {
		return nil, exception.NewBadRequest("correlate request is required")
	}
	in.Normalize()
	if err := assistant.EnforceAPIKeyNamespace(ctx, &in.Namespace); err != nil {
		return nil, err
	}
	if in.Namespace == "" {
		if tk := token.GetTokenFromCtx(ctx); tk != nil {
			in.Namespace = tk.CurrentNamespace()
		}
	}
	subject := subjectFromCtx(ctx)
	ref := &assistant.ContextRef{
		Namespace: in.Namespace,
		Surface:   string(assistant.SurfaceAlertChange),
		Hints: map[string]string{
			"service_id":          in.ServiceID,
			"environment_id":      in.EnvironmentID,
			"external_alert_id":   in.ExternalAlertID,
			"external_ticket_url": in.ExternalTicketURL,
		},
	}
	if !in.WindowStart.IsZero() {
		ref.Hints["window_start"] = in.WindowStart.Format(time.RFC3339)
	}
	if !in.WindowEnd.IsZero() {
		ref.Hints["window_end"] = in.WindowEnd.Format(time.RFC3339)
	}
	pack, err := assistant.BuildPack(ctx, ref, subject)
	if err != nil {
		return nil, err
	}
	assistant.RecordCorrelateChanges(ctx, pack, subject, in)
	i.log.Info().
		Str("namespace", pack.Namespace).
		Str("service_id", in.ServiceID).
		Str("environment_id", in.EnvironmentID).
		Msg("assistant.correlate_changes")
	return pack, nil
}

func (i *AssistantServiceImpl) GetReportExcerpt(ctx context.Context, in *assistant.ReportExcerptRequest) (*assistant.ReportExcerptResponse, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	in.Normalize()
	if err := assistant.EnforceAPIKeyNamespace(ctx, &in.Namespace); err != nil {
		return nil, err
	}
	if in.Namespace == "" {
		if tk := token.GetTokenFromCtx(ctx); tk != nil {
			in.Namespace = tk.CurrentNamespace()
		}
	}
	out, err := assistant.FetchReportExcerpt(ctx, in)
	if err != nil {
		return nil, err
	}
	assistant.RecordReportExcerpt(ctx, out, subjectFromCtx(ctx), in.Namespace)
	chars := 0
	hasReport := false
	if out != nil {
		chars = out.Chars
		hasReport = out.HasReport
	}
	i.log.Info().
		Str("evidence_id", in.EvidenceID).
		Bool("has_report", hasReport).
		Int("chars", chars).
		Msg("assistant.report_excerpt")
	return out, nil
}

func (i *AssistantServiceImpl) ListUncoveredLines(ctx context.Context, in *assistant.ListUncoveredLinesRequest) (*assistant.ListUncoveredLinesResponse, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	in.Normalize()
	if err := assistant.EnforceAPIKeyNamespace(ctx, &in.Namespace); err != nil {
		return nil, err
	}
	if in.Namespace == "" {
		if tk := token.GetTokenFromCtx(ctx); tk != nil {
			in.Namespace = tk.CurrentNamespace()
		}
	}
	out, err := assistant.FetchUncoveredLines(ctx, in)
	if err != nil {
		return nil, err
	}
	fileN := 0
	if out != nil {
		fileN = len(out.Files)
	}
	i.log.Info().
		Str("evidence_id", in.EvidenceID).
		Int("files", fileN).
		Msg("assistant.list_uncovered_lines")
	return out, nil
}

func (i *AssistantServiceImpl) ListImageFindings(ctx context.Context, in *assistant.ListImageFindingsRequest) (*assistant.ListImageFindingsResponse, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	in.Normalize()
	if err := assistant.EnforceAPIKeyNamespace(ctx, &in.Namespace); err != nil {
		return nil, err
	}
	if in.Namespace == "" {
		if tk := token.GetTokenFromCtx(ctx); tk != nil {
			in.Namespace = tk.CurrentNamespace()
		}
	}
	out, err := assistant.FetchImageFindings(ctx, in)
	if err != nil {
		return nil, err
	}
	n := 0
	if out != nil {
		n = len(out.Findings)
	}
	i.log.Info().
		Str("evidence_id", in.EvidenceID).
		Int("findings", n).
		Msg("assistant.list_image_findings")
	return out, nil
}

func (i *AssistantServiceImpl) ListSastFindings(ctx context.Context, in *assistant.ListSastFindingsRequest) (*assistant.ListSastFindingsResponse, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	in.Normalize()
	if err := assistant.EnforceAPIKeyNamespace(ctx, &in.Namespace); err != nil {
		return nil, err
	}
	if in.Namespace == "" {
		if tk := token.GetTokenFromCtx(ctx); tk != nil {
			in.Namespace = tk.CurrentNamespace()
		}
	}
	out, err := assistant.FetchSastFindings(ctx, in)
	if err != nil {
		return nil, err
	}
	n := 0
	if out != nil {
		n = len(out.Findings)
	}
	i.log.Info().
		Str("evidence_id", in.EvidenceID).
		Int("findings", n).
		Msg("assistant.list_sast_findings")
	return out, nil
}

func (i *AssistantServiceImpl) ListScaFindings(ctx context.Context, in *assistant.ListScaFindingsRequest) (*assistant.ListScaFindingsResponse, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	in.Normalize()
	if err := assistant.EnforceAPIKeyNamespace(ctx, &in.Namespace); err != nil {
		return nil, err
	}
	if in.Namespace == "" {
		if tk := token.GetTokenFromCtx(ctx); tk != nil {
			in.Namespace = tk.CurrentNamespace()
		}
	}
	out, err := assistant.FetchScaFindings(ctx, in)
	if err != nil {
		return nil, err
	}
	n := 0
	if out != nil {
		n = len(out.Findings)
	}
	i.log.Info().
		Str("evidence_id", in.EvidenceID).
		Int("findings", n).
		Msg("assistant.list_sca_findings")
	return out, nil
}

func (i *AssistantServiceImpl) SearchOpenAPI(ctx context.Context, in *assistant.OpenAPISearchRequest) (*assistant.OpenAPISearchResponse, error) {
	return assistant.SearchOpenAPI(ctx, in)
}

func (i *AssistantServiceImpl) ChatOps(ctx context.Context, in *assistant.ChatOpsRequest) (*assistant.ChatOpsResponse, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	in.Normalize()
	if err := assistant.EnforceAPIKeyNamespace(ctx, &in.Namespace); err != nil {
		return nil, err
	}
	if in.Namespace == "" {
		if tk := token.GetTokenFromCtx(ctx); tk != nil {
			in.Namespace = tk.CurrentNamespace()
		}
	}
	subject := subjectFromCtx(ctx)
	out, err := assistant.RunChatOps(ctx, in, func(c context.Context, req *correlate.Request) (*assistant.ContextPack, error) {
		return i.CorrelateChanges(c, req)
	})
	if err != nil {
		return nil, err
	}
	assistant.RecordChatOps(ctx, out, subject, in)
	i.log.Info().
		Str("channel", in.Channel).
		Str("service_id", in.ServiceID).
		Str("environment_id", in.EnvironmentID).
		Int("deep_links", len(out.DeepLinks)).
		Msg("assistant.chatops")
	return out, nil
}

func (i *AssistantServiceImpl) ChatOpsIngress(ctx context.Context, in *assistant.ChatOpsIngressRequest) (*assistant.ChatOpsIngressResponse, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	in.Normalize()
	if err := assistant.EnforceAPIKeyNamespace(ctx, &in.Namespace); err != nil {
		return nil, err
	}
	if in.Namespace == "" {
		if tk := token.GetTokenFromCtx(ctx); tk != nil {
			in.Namespace = tk.CurrentNamespace()
		}
	}
	subject := subjectFromCtx(ctx)
	out, err := assistant.RunChatOpsIngress(ctx, in, func(c context.Context, req *correlate.Request) (*assistant.ContextPack, error) {
		return i.CorrelateChanges(c, req)
	})
	if err != nil {
		return nil, err
	}
	if out != nil && out.HandledAs == "message" {
		assistant.RecordChatOps(ctx, &assistant.ChatOpsResponse{
			ReplyMarkdown:   out.ReplyMarkdown,
			DeepLinks:       out.DeepLinks,
			Engine:          out.Engine,
			Channel:         out.Channel,
			ParseNotes:      out.ParseNotes,
			PackMeta:        out.PackMeta,
			TicketWriteback: out.TicketWriteback,
		}, subject, &assistant.ChatOpsRequest{
			Namespace:     in.Namespace,
			Channel:       firstNonEmpty(out.Channel, in.Channel),
			ServiceID:     in.ServiceID,
			EnvironmentID: in.EnvironmentID,
		})
	}
	i.log.Info().
		Str("channel", in.Channel).
		Str("handled_as", out.HandledAs).
		Int("deep_links", len(out.DeepLinks)).
		Msg("assistant.chatops_ingress")
	return out, nil
}

func (i *AssistantServiceImpl) Chat(ctx context.Context, req *assistant.ChatRequest) (*assistant.ChatResponse, error) {
	if err := req.Validate(); err != nil {
		return nil, exception.NewBadRequest("%s", err.Error())
	}
	pack, err := i.BuildContextPack(ctx, req.ContextRef)
	if err != nil {
		return nil, err
	}

	preset := req.ContextRef.PresetPrompt
	if preset == "" && len(req.Messages) > 0 {
		for j := len(req.Messages) - 1; j >= 0; j-- {
			if strings.EqualFold(req.Messages[j].Role, "user") && strings.TrimSpace(req.Messages[j].Content) != "" {
				preset = req.Messages[j].Content
				break
			}
		}
	}

	var rule *assistant.RuleAnswer
	switch assistant.Surface(pack.Surface) {
	case assistant.SurfacePipelineTaskFailed:
		rule = assistant.ExplainPipelineTaskFailed(pack, preset)
	case assistant.SurfaceReleaseSession:
		rule = assistant.ExplainReleaseSession(pack, preset)
	case assistant.SurfaceAlertChange, assistant.SurfaceChatOps:
		rule = assistant.ExplainAlertChange(pack, preset)
	case assistant.SurfaceArtifactQuality:
		rule = assistant.ExplainArtifactQuality(pack, preset)
	case assistant.SurfaceVerifyReport:
		rule = assistant.ExplainVerifyReport(pack, preset)
	case assistant.SurfaceGeneric:
		rule = assistant.ExplainGeneric(pack, preset)
	default:
		rule = &assistant.RuleAnswer{
			Markdown:         "当前 surface 的规则解释尚未实现。请使用已支持的页面入口或 correlate-changes。",
			Citations:        []assistant.Citation{},
			SuggestedActions: []assistant.SuggestedAction{},
		}
		if len(pack.Notes) > 0 {
			rule.Markdown += "\n\n" + strings.Join(pack.Notes, "\n")
		}
	}

	resp := &assistant.ChatResponse{
		AnswerMarkdown:   rule.Markdown,
		Engine:           "rules",
		Citations:        rule.Citations,
		SuggestedActions: rule.SuggestedActions,
		PackMeta: &assistant.PackMeta{
			Surface:     pack.Surface,
			GeneratedAt: pack.GeneratedAt,
			Redaction:   pack.Redaction,
		},
	}
	md, usedLLM, quotaHint, llmErr := tryLLM(ctx, pack, preset, subjectFromCtx(ctx))
	if llmErr != nil {
		return nil, llmErr
	}
	if usedLLM {
		resp.AnswerMarkdown = md
		resp.Engine = "llm"
	} else if quotaHint != "" {
		resp.QuotaHint = quotaHint
		resp.AnswerMarkdown = rule.Markdown + "\n\n> " + quotaHint
	}
	assistant.RecordChat(ctx, pack, subjectFromCtx(ctx), resp.Engine, len(resp.Citations))
	i.log.Info().
		Str("surface", pack.Surface).
		Str("engine", resp.Engine).
		Int("citations", len(resp.Citations)).
		Msg("assistant.chat")
	return resp, nil
}

// tryLLM 调用上游；失败时按 FallbackMode：rules→静默回落；error→返回错误（聊天入口可见）。
// 配额超限：恒回落规则并带 quotaHint（设计 §7.7）。
func tryLLM(ctx context.Context, pack *assistant.ContextPack, userPrompt string, subject *assistant.Subject) (string, bool, string, error) {
	p := provider.TryService()
	ns := ""
	if pack != nil {
		ns = pack.Namespace
	}
	if p == nil || !p.EnabledFor(ctx, ns) {
		return "", false, "", nil
	}
	raw, err := json.Marshal(pack)
	if err != nil {
		md, used, e := fallbackLLM(ctx, p, ns, err)
		return md, used, "", e
	}
	if len(raw) > 48*1024 {
		raw = raw[:48*1024]
	}
	prompt := strings.TrimSpace(userPrompt)
	if prompt == "" {
		prompt = "解释当前上下文中的失败或风险，并给出可执行下一步。必须基于给定 JSON，不要臆测。"
	}
	userMsg := prompt + "\n\nContext Pack JSON:\n" + string(raw)
	estimate := len([]rune(userMsg))/4 + 2048
	subID := ""
	if subject != nil {
		subID = firstNonEmpty(subject.ID, subject.Name)
	}
	release, qerr := p.BeginLLMCall(ctx, ns, subID, estimate)
	if qerr != nil {
		if errors.Is(qerr, provider.ErrQuotaExceeded) {
			return "", false, "已达空间 LLM 配额（rpm/日 token/并发），本次改用规则引擎。" + qerr.Error(), nil
		}
		md, used, e := fallbackLLM(ctx, p, ns, qerr)
		return md, used, "", e
	}
	committed := false
	defer func() {
		if !committed {
			release(-1)
		}
	}()

	out, err := p.Complete(ctx, &provider.CompleteRequest{
		Namespace: ns,
		System:    "You are ShipDeck assistant. Answer in Chinese markdown. Cite only facts in the JSON context pack. Do not invent secrets or logs.",
		User:      userMsg,
	})
	if err != nil {
		if errors.Is(err, provider.ErrDisabled) {
			return "", false, "", nil
		}
		md, used, e := fallbackLLM(ctx, p, ns, err)
		return md, used, "", e
	}
	if out == nil || strings.TrimSpace(out.Content) == "" {
		md, used, e := fallbackLLM(ctx, p, ns, fmt.Errorf("empty llm content"))
		return md, used, "", e
	}
	usedTok := out.TokensUsed
	if usedTok <= 0 {
		usedTok = estimate
	}
	release(usedTok)
	committed = true
	return out.Content, true, "", nil
}

func fallbackLLM(ctx context.Context, p provider.Service, namespace string, err error) (string, bool, error) {
	if p != nil && p.FallbackModeFor(ctx, namespace) == provider.FallbackError {
		return "", false, exception.NewInternalServerError("AI 上游失败（fallback=error）: %s", err.Error())
	}
	return "", false, nil
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	return ""
}

func subjectFromCtx(ctx context.Context) *assistant.Subject {
	tk := token.GetTokenFromCtx(ctx)
	if tk == nil {
		return nil
	}
	sub := &assistant.Subject{
		ID:   tk.UserIdString(),
		Name: tk.UserName,
		Kind: "user",
	}
	if tk.IsAPIToken() {
		sub.Kind = "service_account"
	}
	return sub
}
