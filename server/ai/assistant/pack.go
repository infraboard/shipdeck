package assistant

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/http/request"
	"github.com/infraboard/shipdeck/server/ai/airesource"
	"github.com/infraboard/shipdeck/server/ai/correlate"
	"github.com/infraboard/shipdeck/server/ai/knowledge"
	"github.com/infraboard/shipdeck/server/artifact/artifact"
	"github.com/infraboard/shipdeck/server/flow/task"
	tasklog "github.com/infraboard/shipdeck/server/flow/task_log"
	releasesession "github.com/infraboard/shipdeck/server/mdeploy/release_session"
)

// BuildPack 按 surface 组装 Context Pack。
func BuildPack(ctx context.Context, ref *ContextRef, subject *Subject) (*ContextPack, error) {
	if err := ref.Validate(); err != nil {
		return nil, exception.NewBadRequest("%s", err.Error())
	}
	surface, _ := ParseSurface(ref.Surface)
	pack := &ContextPack{
		GeneratedAt: time.Now(),
		Namespace:   ref.Namespace,
		Surface:     string(surface),
		Subject:     subject,
		Resources:   map[string]any{},
		SCM:         nil,
		Knowledge:   []any{},
		Redaction: RedactionMeta{
			SecretsStripped: true,
		},
		Links: map[string]string{},
		Notes: []string{},
	}

	switch surface {
	case SurfacePipelineTaskFailed:
		if err := fillPipelineTaskFailed(ctx, pack, ref); err != nil {
			return nil, err
		}
	case SurfaceReleaseSession:
		if err := fillReleaseSession(ctx, pack, ref); err != nil {
			return nil, err
		}
	case SurfaceAlertChange:
		if err := fillAlertChange(ctx, pack, ref); err != nil {
			return nil, err
		}
	case SurfaceArtifactQuality:
		if err := fillArtifactQuality(ctx, pack, ref); err != nil {
			return nil, err
		}
	case SurfaceVerifyReport:
		if err := fillVerifyReport(ctx, pack, ref); err != nil {
			return nil, err
		}
	case SurfaceGeneric:
		if err := fillGeneric(ctx, pack, ref); err != nil {
			return nil, err
		}
	case SurfaceChatOps:
		// 与 alert_change 同源 Pack；通道差异在 /assistant/chatops 响应层
		if err := fillAlertChange(ctx, pack, ref); err != nil {
			return nil, err
		}
		pack.Surface = string(SurfaceChatOps)
	default:
		pack.Redaction.Partial = true
		pack.Notes = append(pack.Notes, fmt.Sprintf("surface %s 尚未实现", surface))
	}
	attachKnowledge(ctx, pack)
	attachLivePlaybooks(ctx, pack, ref)
	enforcePackSizeLimit(pack)
	return pack, nil
}

// enforcePackSizeLimit P0：超限时截断次要字段并标记 partial（设计 §5.3）。
func enforcePackSizeLimit(pack *ContextPack) {
	if pack == nil {
		return
	}
	maxBytes := DefaultPackMaxJSONKiB * 1024
	if maxBytes <= 0 {
		return
	}
	if packJSONBytes(pack) <= maxBytes {
		return
	}
	// 先丢知识与日志尾，再截断 message
	if len(pack.Knowledge) > 0 {
		pack.Knowledge = nil
		pack.Notes = append(pack.Notes, "Pack 超限：已丢弃 knowledge")
	}
	if pack.Resources != nil {
		if _, ok := pack.Resources["task_log_tail"]; ok {
			delete(pack.Resources, "task_log_tail")
			pack.Redaction.TaskLogTruncated = true
			pack.Notes = append(pack.Notes, "Pack 超限：已丢弃 task_log_tail")
		}
	}
	pack.Redaction.Partial = true
	if packJSONBytes(pack) <= maxBytes {
		return
	}
	if res, ok := pack.Resources["task"].(map[string]any); ok {
		if msg, _ := res["message"].(string); len([]rune(msg)) > 200 {
			res["message"] = truncateRunes(msg, 200)
			pack.Notes = append(pack.Notes, "Pack 超限：已截断 task.message")
		}
	}
	if packJSONBytes(pack) > maxBytes {
		pack.Notes = append(pack.Notes, fmt.Sprintf("Pack 仍可能超过 %d KiB 上限，请改用分 Tool 拉取（P1）", DefaultPackMaxJSONKiB))
	}
}

func attachKnowledge(ctx context.Context, pack *ContextPack) {
	if pack == nil {
		return
	}
	svc := knowledge.TryService()
	if svc == nil {
		return
	}
	items, err := svc.ListForSurface(ctx, pack.Namespace, pack.Surface)
	if err != nil {
		pack.Notes = append(pack.Notes, "知识挂载跳过："+err.Error())
		return
	}
	totalRunes := 0
	for _, e := range items {
		if e == nil {
			continue
		}
		body := e.InlineMarkdown
		if body != "" {
			body, _ = TruncateAndRedactLog(body, knowledge.MaxInlineRunes)
		}
		entryRunes := len([]rune(body))
		if totalRunes+entryRunes > knowledge.MaxPackKnowledgeRunes {
			pack.Notes = append(pack.Notes, "知识挂载达合计上限，其余条目已省略")
			break
		}
		totalRunes += entryRunes
		pack.Knowledge = append(pack.Knowledge, map[string]any{
			"id":    e.ID,
			"title": e.Title,
			"tags":  e.Tags,
			"body":  body,
			"uri":   e.URI,
		})
	}
}

// attachLivePlaybooks 页内助手按登录者作业角色现取提问手册（不暴露安装计划）。
func attachLivePlaybooks(ctx context.Context, pack *ContextPack, ref *ContextRef) {
	if pack == nil || strings.TrimSpace(pack.Namespace) == "" {
		return
	}
	svc := airesource.TryService()
	if svc == nil {
		return
	}
	hint := liveAudienceHint(ref)
	var roles []string
	if cred := BuildCatalogCredential(ctx); cred != nil {
		roles = cred.Roles
	}
	q := ResolveLivePlaybookQuery(roles, hint)
	set, err := svc.Search(ctx, &airesource.SearchRequest{
		Namespace:   pack.Namespace,
		Audience:    q.SearchAudience,
		Kind:        airesource.KindPlaybook,
		IncludeBody: true,
	})
	if err != nil {
		pack.Notes = append(pack.Notes, "作业手册挂载跳过："+err.Error())
		return
	}
	var items []any
	if set != nil {
		set.ForEach(func(h *airesource.Hit) {
			if h == nil {
				return
			}
			elidePlaybookIfNeeded(h, q.KeepBodies)
			items = append(items, map[string]any{
				"id":          h.ID,
				"title":       h.Title,
				"audience":    h.Audience,
				"body":        h.Body,
				"body_elided": h.BodyElided,
			})
		})
	}
	if len(items) == 0 {
		return
	}
	if pack.Resources == nil {
		pack.Resources = map[string]any{}
	}
	pack.Resources["space_ai_playbooks"] = items
	if q.Note != "" {
		pack.Notes = append(pack.Notes, q.Note)
	}
}

func liveAudienceHint(ref *ContextRef) string {
	if ref == nil {
		return ""
	}
	if ref.Hints != nil {
		if a := strings.TrimSpace(ref.Hints["audience"]); a != "" {
			return a
		}
		if a := strings.TrimSpace(ref.Hints["ai_audience"]); a != "" {
			return a
		}
	}
	return ref.PresetPrompt
}

func elidePlaybookIfNeeded(h *airesource.Hit, keep []string) {
	if h == nil || len(keep) == 0 {
		return
	}
	allow := map[string]struct{}{}
	for _, a := range keep {
		allow[a] = struct{}{}
	}
	if _, ok := allow[h.Audience]; ok {
		return
	}
	h.Body = ""
	h.BodyElided = true
}

func fillPipelineTaskFailed(ctx context.Context, pack *ContextPack, ref *ContextRef) error {
	taskID := strings.TrimSpace(ref.ResourceID)
	if taskID == "" {
		taskID = strings.TrimSpace(ref.Hints["task_id"])
	}
	if taskID == "" {
		taskID = strings.TrimSpace(ref.Hints["failed_step_id"])
	}
	if taskID == "" {
		return exception.NewBadRequest("resource_id (task id) is required for pipeline_task_failed")
	}

	pack.Links["ui"] = "/develop/tasks/" + taskID

	t, err := task.GetService().DescribeTask(ctx, task.NewDescribeTaskRequest(taskID))
	if err != nil {
		pack.Redaction.Partial = true
		pack.Notes = append(pack.Notes, "无法加载任务："+err.Error())
		pack.Resources["task"] = map[string]any{"id": taskID}
		pack.Redaction.SCMMissing = true
		return nil
	}

	if pack.Namespace == "" {
		pack.Namespace = t.Namespace
	}
	failCode := t.FailCode()
	message := t.Message
	status := string(t.Status)
	runID := strings.TrimSpace(t.PipelineTaskId)
	if runID != "" {
		pack.Links["ui"] = "/develop/pipeline-runs/" + runID + "?step=" + t.Id
		pack.Links["rerun"] = "/develop/pipeline-runs/" + runID + "?step=" + t.Id + "&action=rerun"
	} else {
		pack.Links["rerun"] = "/develop/tasks/" + t.Id + "/rerun"
	}
	taskRes := map[string]any{
		"id":               t.Id,
		"namespace":        t.Namespace,
		"ref_job_name":     t.RefJobName,
		"node_name":        t.NodeName,
		"pipeline_task_id": t.PipelineTaskId,
		"status":           status,
		"fail_code":        failCode,
		"message":          truncateRunes(message, 2000),
		"status_extras":    filterExtras(t.StatusExtras),
	}
	if failedStep := strings.TrimSpace(ref.Hints["failed_step_id"]); failedStep != "" {
		taskRes["failed_step_hint"] = failedStep
	}
	pack.Resources["task"] = taskRes

	// 日志（可降级）
	if logText, truncated, logErr := loadTaskLogTail(ctx, taskID); logErr != nil {
		pack.Redaction.Partial = true
		pack.Notes = append(pack.Notes, "任务日志不可用："+logErr.Error())
	} else if logText != "" {
		pack.Resources["task_log_tail"] = logText
		pack.Redaction.TaskLogTruncated = truncated
	}

	// 制品 / SCM：优先 pipeline_task_id 作 build_id
	buildKey := strings.TrimSpace(t.PipelineTaskId)
	if buildKey == "" {
		buildKey = t.Id
	}
	if art, aerr := findArtifactForBuild(ctx, t.Namespace, buildKey); aerr != nil {
		pack.Notes = append(pack.Notes, "制品查询跳过："+aerr.Error())
		pack.Redaction.SCMMissing = true
	} else if art == nil {
		pack.Redaction.SCMMissing = true
	} else {
		pack.Resources["artifact"] = map[string]any{
			"id":         art.Id,
			"digest":     art.Digest,
			"repository": art.Repository,
			"tag":        art.Tag,
			"build_id":   art.BuildId,
			"git_sha":    art.GitSha,
			"git_ref":    art.GitRef,
		}
		scm := &SCMBlock{
			Repository: art.Repository,
			GitSHA:     art.GitSha,
			GitRef:     art.GitRef,
			BuildID:    firstNonEmpty(art.BuildId, buildKey),
		}
		if scm.Empty() {
			pack.Redaction.SCMMissing = true
			pack.SCM = nil
		} else {
			pack.SCM = scm
		}
		// 门禁摘要（可降级）
		if eval, eerr := artifact.GetService().EvaluateQuality(ctx, &artifact.EvaluateQualityRequest{
			ArtifactId: art.Id,
			Namespace:  t.Namespace,
		}); eerr == nil && eval != nil {
			reasons := make([]string, 0, len(eval.Reasons))
			for _, r := range eval.Reasons {
				if !r.Passed {
					reasons = append(reasons, r.Message)
				}
			}
			pack.Resources["quality_eval"] = map[string]any{
				"result":  string(eval.Result),
				"blocked": eval.Blocked,
				"reasons": reasons,
			}
		}
	}

	return nil
}

func fillAlertChange(ctx context.Context, pack *ContextPack, ref *ContextRef) error {
	req := &correlate.Request{Namespace: pack.Namespace}
	if ref != nil && ref.Hints != nil {
		req.ServiceID = ref.Hints["service_id"]
		req.EnvironmentID = ref.Hints["environment_id"]
		req.ExternalAlertID = ref.Hints["external_alert_id"]
		req.ExternalTicketURL = ref.Hints["external_ticket_url"]
		if v := strings.TrimSpace(ref.Hints["window_start"]); v != "" {
			if t, err := time.Parse(time.RFC3339, v); err == nil {
				req.WindowStart = t
			}
		}
		if v := strings.TrimSpace(ref.Hints["window_end"]); v != "" {
			if t, err := time.Parse(time.RFC3339, v); err == nil {
				req.WindowEnd = t
			}
		}
	}
	svc := correlate.TryService()
	if svc == nil {
		pack.Redaction.Partial = true
		pack.Notes = append(pack.Notes, "correlate 服务不可用")
		pack.Redaction.SCMMissing = true
		return nil
	}
	res, err := svc.Correlate(ctx, req)
	if err != nil {
		return err
	}
	applyCorrelateResult(pack, req, res)
	return nil
}

func applyCorrelateResult(pack *ContextPack, req *correlate.Request, res *correlate.Result) {
	if pack == nil {
		return
	}
	if res == nil {
		res = &correlate.Result{Candidates: []correlate.Candidate{}, Notes: []string{"空结果"}}
	}
	pack.Resources["alert"] = map[string]any{
		"service_id":          req.ServiceID,
		"environment_id":      req.EnvironmentID,
		"external_alert_id":   req.ExternalAlertID,
		"external_ticket_url": req.ExternalTicketURL,
		"window_start":        res.WindowStart,
		"window_end":          res.WindowEnd,
	}
	cands := make([]any, 0, len(res.Candidates))
	for _, c := range res.Candidates {
		cands = append(cands, map[string]any{
			"kind":           c.Kind,
			"id":             c.ID,
			"label":          c.Label,
			"status":         c.Status,
			"ui_path":        c.UIPath,
			"digest":         c.Digest,
			"git_sha":        c.GitSHA,
			"git_ref":        c.GitRef,
			"repository":     c.Repository,
			"artifact_id":    c.ArtifactID,
			"create_at":      c.CreateAt,
			"service_id":     c.ServiceID,
			"environment_id": c.EnvironmentID,
		})
	}
	pack.Resources["candidates"] = cands
	pack.Notes = append(pack.Notes, res.Notes...)
	if tw := BuildTicketWritebackFromPack(pack); tw != nil {
		pack.Resources["ticket_writeback"] = map[string]any{
			"suggested_change_path": tw.SuggestedChangePath,
			"absolute_hint":         tw.AbsoluteHint,
			"session_id":            tw.SessionID,
			"digest":                tw.Digest,
			"artifact_id":           tw.ArtifactID,
			"git_sha":               tw.GitSHA,
			"label":                 tw.Label,
			"paste_text":            tw.PasteText,
			"empty":                 tw.Empty,
			"reason":                tw.Reason,
			"a5_pass":               tw.A5Pass(),
		}
	}
	if len(res.Candidates) > 0 {
		top := res.Candidates[0]
		pack.Links["ui"] = top.UIPath
		scm := &SCMBlock{
			Repository: top.Repository,
			GitSHA:     top.GitSHA,
			GitRef:     top.GitRef,
			BuildID:    top.ArtifactID,
		}
		if scm.Empty() {
			pack.Redaction.SCMMissing = true
			pack.SCM = nil
		} else {
			pack.SCM = scm
		}
	} else {
		pack.Redaction.SCMMissing = true
		pack.Redaction.Partial = true
	}
}

func fillArtifactQuality(ctx context.Context, pack *ContextPack, ref *ContextRef) error {
	artID := ""
	if ref != nil {
		artID = strings.TrimSpace(ref.ResourceID)
		if artID == "" && ref.Hints != nil {
			artID = strings.TrimSpace(ref.Hints["artifact_id"])
		}
	}
	if artID == "" {
		return exception.NewBadRequest("resource_id (artifact id) is required for artifact_quality")
	}
	pack.Links["ui"] = "/develop/artifacts/" + artID

	art, err := artifact.GetService().DescribeArtifact(ctx, artifact.NewDescribeArtifactRequest(artID))
	if err != nil {
		pack.Redaction.Partial = true
		pack.Notes = append(pack.Notes, "无法加载制品："+err.Error())
		pack.Resources["artifact"] = map[string]any{"id": artID}
		pack.Redaction.SCMMissing = true
		return nil
	}
	if pack.Namespace == "" {
		pack.Namespace = art.Namespace
	}
	pack.Resources["artifact"] = map[string]any{
		"id":         art.Id,
		"digest":     art.Digest,
		"repository": art.Repository,
		"tag":        art.Tag,
		"build_id":   art.BuildId,
		"git_sha":    art.GitSha,
		"git_ref":    art.GitRef,
		"status":     string(art.Status),
	}
	scm := &SCMBlock{
		Repository: art.Repository,
		GitSHA:     art.GitSha,
		GitRef:     art.GitRef,
		BuildID:    art.BuildId,
	}
	if scm.Empty() {
		pack.Redaction.SCMMissing = true
		pack.SCM = nil
	} else {
		pack.SCM = scm
	}

	if eval, eerr := artifact.GetService().EvaluateQuality(ctx, &artifact.EvaluateQualityRequest{
		ArtifactId: art.Id,
		Namespace:  art.Namespace,
	}); eerr == nil && eval != nil {
		reasons := make([]string, 0, len(eval.Reasons))
		failedKinds := make([]string, 0)
		for _, r := range eval.Reasons {
			if !r.Passed {
				reasons = append(reasons, r.Message)
				if k := strings.TrimSpace(string(r.Kind)); k != "" {
					failedKinds = append(failedKinds, k)
				}
			}
		}
		pack.Resources["quality_eval"] = map[string]any{
			"result":       string(eval.Result),
			"blocked":      eval.Blocked,
			"reasons":      reasons,
			"failed_kinds": failedKinds,
		}
	} else if eerr != nil {
		pack.Notes = append(pack.Notes, "门禁评估跳过："+eerr.Error())
	}

	if bundle, berr := artifact.GetService().ListArtifactEvidence(ctx, &artifact.ListArtifactEvidenceRequest{
		ArtifactId: art.Id,
		Namespace:  art.Namespace,
	}); berr == nil && bundle != nil {
		evs := make([]any, 0, len(bundle.Items))
		for _, s := range bundle.Items {
			if s == nil {
				continue
			}
			evs = append(evs, map[string]any{
				"id":          s.Id,
				"kind":        string(s.Kind),
				"status":      string(s.Status),
				"summary":     truncateRunes(s.Summary, 500),
				"report_uri":  s.ReportURI,
				"has_report":  s.HasReport || strings.TrimSpace(s.RawRef) != "",
				"tool":        s.Tool,
				"recorded_at": s.RecordedAt,
				"metrics":     s.Metrics,
			})
		}
		pack.Resources["evidences"] = evs
	} else if berr != nil {
		pack.Notes = append(pack.Notes, "证据列表跳过："+berr.Error())
		pack.Redaction.Partial = true
	}
	return nil
}

func fillReleaseSession(ctx context.Context, pack *ContextPack, ref *ContextRef) error {
	sid := ""
	if ref != nil {
		sid = strings.TrimSpace(ref.ResourceID)
		if sid == "" && ref.Hints != nil {
			sid = strings.TrimSpace(ref.Hints["release_session_id"])
		}
	}
	if sid == "" {
		return exception.NewBadRequest("resource_id (release session id) is required for release_session")
	}
	pack.Links["ui"] = "/ops/release-sessions/" + sid

	sess, err := releasesession.GetService().DescribeReleaseSession(ctx, &releasesession.DescribeReleaseSessionRequest{
		ReleaseSessionId: sid,
		Namespace:        pack.Namespace,
	})
	if err != nil {
		pack.Redaction.Partial = true
		pack.Notes = append(pack.Notes, "无法加载发布会话："+err.Error())
		pack.Resources["session"] = map[string]any{"id": sid}
		pack.Redaction.SCMMissing = true
		return nil
	}
	if pack.Namespace == "" {
		pack.Namespace = sess.Namespace
	}

	actions := make([]string, 0, len(sess.AvailableActions))
	for _, a := range sess.AvailableActions {
		actions = append(actions, string(a))
	}
	pack.Resources["session"] = map[string]any{
		"id":                     sess.Id,
		"status":                 string(sess.Status),
		"session_type":           string(sess.SessionType),
		"service_id":             sess.ServiceId,
		"environment_id":         sess.EnvironmentId,
		"artifact_id":            sess.ArtifactId,
		"artifact_ref":           sess.ArtifactRef,
		"artifact_tag":           sess.ArtifactTag,
		"lane_id":                sess.LaneId,
		"deploy_unit_id":         sess.DeployUnitId,
		"pipeline_task_id":       sess.PipelineTaskId,
		"application_release_id": sess.ApplicationReleaseId,
		"message":                truncateRunes(sess.Message, 500),
		"available_actions":      actions,
		"progress": map[string]any{
			"phase_hint":    sess.Progress.PhaseHint,
			"verified":      sess.Progress.Verified,
			"last_action":   sess.Progress.LastAction,
			"canary_weight": sess.Progress.CanaryWeight,
			"release_tag":   sess.Progress.ReleaseTag,
		},
	}

	// 最近 Deploy / TrafficOp 摘要（只读，截断）
	if len(sess.Deploys) > 0 {
		items := make([]any, 0, 5)
		for i, d := range sess.Deploys {
			if d == nil || i >= 5 {
				break
			}
			items = append(items, map[string]any{
				"id":     d.Id,
				"status": string(d.Status),
			})
		}
		pack.Resources["deploys"] = items
	}
	if len(sess.TrafficOps) > 0 {
		items := make([]any, 0, 5)
		n := len(sess.TrafficOps)
		start := 0
		if n > 5 {
			start = n - 5
		}
		for _, op := range sess.TrafficOps[start:] {
			if op == nil {
				continue
			}
			items = append(items, map[string]any{
				"id":       op.Id,
				"kind":     string(op.Kind),
				"executed": op.Executed,
				"weight":   op.WeightPercent,
			})
		}
		pack.Resources["traffic_ops"] = items
	}

	artID := strings.TrimSpace(sess.ArtifactId)
	if artID == "" {
		pack.Redaction.SCMMissing = true
		return nil
	}
	art, aerr := artifact.GetService().DescribeArtifact(ctx, artifact.NewDescribeArtifactRequest(artID))
	if aerr != nil {
		pack.Notes = append(pack.Notes, "制品查询跳过："+aerr.Error())
		pack.Redaction.SCMMissing = true
		return nil
	}
	pack.Resources["artifact"] = map[string]any{
		"id":         art.Id,
		"digest":     art.Digest,
		"repository": art.Repository,
		"tag":        art.Tag,
		"git_sha":    art.GitSha,
		"git_ref":    art.GitRef,
		"build_id":   art.BuildId,
	}
	scm := &SCMBlock{
		Repository: art.Repository,
		GitSHA:     art.GitSha,
		GitRef:     art.GitRef,
		BuildID:    art.BuildId,
	}
	if scm.Empty() {
		pack.Redaction.SCMMissing = true
		pack.SCM = nil
	} else {
		pack.SCM = scm
	}
	if eval, eerr := artifact.GetService().EvaluateQuality(ctx, &artifact.EvaluateQualityRequest{
		ArtifactId: art.Id,
		Namespace:  art.Namespace,
	}); eerr == nil && eval != nil {
		reasons := make([]string, 0, len(eval.Reasons))
		for _, r := range eval.Reasons {
			if !r.Passed {
				reasons = append(reasons, r.Message)
			}
		}
		pack.Resources["quality_eval"] = map[string]any{
			"result":  string(eval.Result),
			"blocked": eval.Blocked,
			"reasons": reasons,
		}
	} else if eerr != nil {
		pack.Notes = append(pack.Notes, "门禁评估跳过："+eerr.Error())
	}
	return nil
}

func fillGeneric(ctx context.Context, pack *ContextPack, ref *ContextRef) error {
	_ = ctx
	pack.Redaction.SCMMissing = true
	pack.Resources["entry"] = map[string]any{
		"mode": "global",
		"hint": "用户自填问题；可选绑定资源 Id",
	}
	if ref != nil {
		if k := strings.TrimSpace(ref.ResourceKind); k != "" {
			pack.Resources["bound"] = map[string]any{
				"resource_kind": k,
				"resource_id":   strings.TrimSpace(ref.ResourceID),
			}
		}
		if len(ref.Hints) > 0 {
			pack.Resources["hints"] = filterExtras(ref.Hints)
		}
	}
	// 常见场景深链（只读导航，不代执行）
	pack.Links["pipeline_tasks"] = "/develop/pipeline-runs"
	pack.Links["artifacts"] = "/develop/artifacts"
	pack.Links["release_sessions"] = "/ops/release-sessions"
	pack.Notes = append(pack.Notes,
		"全局助手：无强制资源锚点。失败解释请到任务页；门禁请到制品页；告警变更请用 correlate-changes。",
	)
	return nil
}

func loadTaskLogTail(ctx context.Context, taskID string) (string, bool, error) {
	defer func() { _ = recover() }()
	svc := tasklog.GetService()
	if svc == nil {
		return "", false, fmt.Errorf("task_log service unavailable")
	}
	req := tasklog.NewQueryTaskLogRequest(taskID)
	req.PageRequest = *request.NewPageRequest(200, 1)
	set, err := svc.QueryTaskLog(ctx, req)
	if err != nil {
		return "", false, err
	}
	var b strings.Builder
	for _, item := range set.Items {
		if item == nil {
			continue
		}
		b.WriteString(item.Content)
		if !strings.HasSuffix(item.Content, "\n") {
			b.WriteByte('\n')
		}
	}
	out, truncated := TruncateAndRedactLog(b.String(), DefaultTaskLogMaxChars)
	return out, truncated, nil
}

func findArtifactForBuild(ctx context.Context, namespace, buildID string) (*artifact.AppArtifact, error) {
	defer func() { _ = recover() }()
	buildID = strings.TrimSpace(buildID)
	if buildID == "" {
		return nil, nil
	}
	req := artifact.NewQueryArtifactRequest()
	req.Namespace = namespace
	req.BuildId = buildID
	req.PageRequest = request.NewPageRequest(5, 1)
	set, err := artifact.GetService().QueryArtifact(ctx, req)
	if err != nil {
		return nil, err
	}
	if set == nil || len(set.Items) == 0 {
		return nil, nil
	}
	return set.Items[0], nil
}

func filterExtras(extras map[string]string) map[string]string {
	if len(extras) == 0 {
		return map[string]string{}
	}
	out := map[string]string{}
	for k, v := range extras {
		lk := strings.ToLower(k)
		if strings.Contains(lk, "secret") || strings.Contains(lk, "token") || strings.Contains(lk, "password") {
			continue
		}
		out[k] = truncateRunes(v, 500)
	}
	return out
}
