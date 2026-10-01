package assistant

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/infraboard/shipdeck/server/flow/agent"
	"github.com/infraboard/shipdeck/server/pkg/catalog"
)

// RuleAnswer 规则引擎产出。
type RuleAnswer struct {
	Markdown         string
	Citations        []Citation
	SuggestedActions []SuggestedAction
}

// ExplainPipelineTaskFailed 基于 Pack / fail_code 生成规则回答（不另造码表，复用 agent catalog）。
func ExplainPipelineTaskFailed(pack *ContextPack, presetPrompt string) *RuleAnswer {
	ans := &RuleAnswer{
		Citations:        []Citation{},
		SuggestedActions: []SuggestedAction{},
	}
	if pack == nil {
		ans.Markdown = "无法组装上下文，请刷新任务页后重试。"
		return ans
	}

	taskID := ""
	failCode := ""
	message := ""
	jobName := ""
	status := ""
	if res, ok := pack.Resources["task"].(map[string]any); ok {
		taskID, _ = res["id"].(string)
		failCode, _ = res["fail_code"].(string)
		message, _ = res["message"].(string)
		jobName, _ = res["ref_job_name"].(string)
		status, _ = res["status"].(string)
	}
	uiPath := ""
	if pack.Links != nil {
		uiPath = pack.Links["ui"]
	}
	if uiPath == "" && taskID != "" {
		uiPath = "/develop/tasks/" + taskID
	}

	if taskID != "" {
		ans.Citations = append(ans.Citations, Citation{
			Kind:   "pipeline_task",
			ID:     taskID,
			Label:  firstNonEmpty(jobName, taskID),
			UIPath: uiPath,
		})
	}

	label, desc := lookupAgentError(failCode)
	var b strings.Builder
	if strings.TrimSpace(presetPrompt) != "" {
		b.WriteString("**问题**：")
		b.WriteString(presetPrompt)
		b.WriteString("\n\n")
	}
	b.WriteString("## 失败解释（规则引擎）\n\n")
	if failCode != "" {
		b.WriteString(fmt.Sprintf("- **失败码**：`%s`（%s）\n", failCode, label))
		if desc != "" {
			b.WriteString(fmt.Sprintf("- **含义**：%s\n", desc))
		}
	} else {
		b.WriteString("- **失败码**：未上报（可能为步骤脚本失败或旧任务）\n")
	}
	if status != "" {
		b.WriteString(fmt.Sprintf("- **状态**：`%s`\n", status))
	}
	if jobName != "" {
		b.WriteString(fmt.Sprintf("- **Job**：`%s`\n", jobName))
	}
	if message != "" {
		b.WriteString(fmt.Sprintf("- **消息**：%s\n", truncateRunes(message, 500)))
	}
	if pack.SCM != nil && !pack.SCM.Empty() {
		b.WriteString("\n### 源码\n")
		if pack.SCM.Repository != "" {
			b.WriteString(fmt.Sprintf("- 仓库：`%s`\n", pack.SCM.Repository))
		}
		if pack.SCM.GitSHA != "" {
			b.WriteString(fmt.Sprintf("- Commit：`%s`\n", pack.SCM.GitSHA))
			ans.Citations = append(ans.Citations, Citation{
				Kind:  "scm",
				ID:    pack.SCM.GitSHA,
				Label: pack.SCM.GitSHA,
			})
		}
		if pack.SCM.GitRef != "" {
			b.WriteString(fmt.Sprintf("- Ref：`%s`\n", pack.SCM.GitRef))
		}
	} else if pack.Redaction.SCMMissing {
		b.WriteString("\n_未关联到制品 SCM 信息。_\n")
	}

	if qe, ok := pack.Resources["quality_eval"].(map[string]any); ok {
		result, _ := qe["result"].(string)
		blocked, _ := qe["blocked"].(bool)
		var reasons []string
		switch r := qe["reasons"].(type) {
		case []string:
			reasons = r
		case []any:
			for _, x := range r {
				if s, ok := x.(string); ok && strings.TrimSpace(s) != "" {
					reasons = append(reasons, s)
				}
			}
		}
		if blocked || len(reasons) > 0 || (result != "" && !strings.EqualFold(result, "passed")) {
			b.WriteString("\n### 制品门禁\n")
			if result != "" {
				b.WriteString(fmt.Sprintf("- **结论**：`%s`", result))
				if blocked {
					b.WriteString("（已阻断）")
				}
				b.WriteString("\n")
			}
			for _, reason := range reasons {
				b.WriteString(fmt.Sprintf("- %s\n", reason))
			}
			artID := ""
			if art, ok := pack.Resources["artifact"].(map[string]any); ok {
				artID, _ = art["id"].(string)
			}
			ans.Citations = append(ans.Citations, Citation{
				Kind:  "evidence",
				ID:    firstNonEmpty(artID, "quality_eval"),
				Label: firstNonEmpty("门禁 "+result, "quality-eval"),
			})
		}
	}

	if len(pack.Knowledge) > 0 {
		b.WriteString("\n### 空间 Runbook\n")
		for _, item := range pack.Knowledge {
			km, ok := item.(map[string]any)
			if !ok {
				continue
			}
			id, _ := km["id"].(string)
			title, _ := km["title"].(string)
			body, _ := km["body"].(string)
			uri, _ := km["uri"].(string)
			label := firstNonEmpty(title, id)
			b.WriteString(fmt.Sprintf("- **%s**", label))
			if uri != "" {
				b.WriteString(fmt.Sprintf("（[%s](%s)）", uri, uri))
			}
			b.WriteString("\n")
			if body != "" {
				b.WriteString(truncateRunes(body, 800))
				b.WriteString("\n")
			}
			ans.Citations = append(ans.Citations, Citation{
				Kind:  "runbook",
				ID:    firstNonEmpty(id, label),
				Label: label,
			})
		}
	}

	b.WriteString("\n### 建议下一步\n")
	b.WriteString("1. 打开任务详情核对完整日志与步骤输出。\n")
	b.WriteString("2. 若为 Agent / 调度类失败码，检查 Agent 在线与环境标签。\n")
	b.WriteString("3. 确认后可在任务页重跑（本助手不代执行）。\n")

	if len(pack.Notes) > 0 {
		b.WriteString("\n### 备注\n")
		for _, n := range pack.Notes {
			b.WriteString("- ")
			b.WriteString(n)
			b.WriteString("\n")
		}
	}

	ans.Markdown = b.String()
	if uiPath != "" {
		ans.SuggestedActions = append(ans.SuggestedActions, SuggestedAction{
			ID:     "open_task",
			Label:  "打开任务详情",
			UIPath: uiPath,
		})
		rerunPath := uiPath
		if pack.Links != nil && pack.Links["rerun"] != "" {
			rerunPath = pack.Links["rerun"]
		} else if !strings.Contains(uiPath, "action=") {
			sep := "?"
			if strings.Contains(uiPath, "?") {
				sep = "&"
			}
			rerunPath = uiPath + sep + "action=rerun"
		}
		ans.SuggestedActions = append(ans.SuggestedActions, SuggestedAction{
			ID:              "rerun_task",
			Label:           "重跑失败步骤",
			UIPath:          rerunPath,
			RequiresConfirm: true,
			ConfirmMessage:  "将跳转到任务页并请求重跑该失败步骤。助手不会在服务端代执行；请在页面上再次确认。",
		})
	}
	return ans
}

// ExplainAlertChange 规则解释时间窗内疑似变更（深链）。
func ExplainAlertChange(pack *ContextPack, presetPrompt string) *RuleAnswer {
	ans := &RuleAnswer{
		Citations:        []Citation{},
		SuggestedActions: []SuggestedAction{},
	}
	if pack == nil {
		ans.Markdown = "无法组装告警变更上下文。"
		return ans
	}
	var b strings.Builder
	if strings.TrimSpace(presetPrompt) != "" {
		b.WriteString("**问题**：")
		b.WriteString(presetPrompt)
		b.WriteString("\n\n")
	}
	b.WriteString("## 告警 → 变更关联\n\n")
	if alert, ok := pack.Resources["alert"].(map[string]any); ok {
		if sid, _ := alert["service_id"].(string); sid != "" {
			b.WriteString(fmt.Sprintf("- **服务**：`%s`\n", sid))
		}
		if eid, _ := alert["environment_id"].(string); eid != "" {
			b.WriteString(fmt.Sprintf("- **环境**：`%s`\n", eid))
		}
		if aid, _ := alert["external_alert_id"].(string); aid != "" {
			b.WriteString(fmt.Sprintf("- **外部告警**：`%s`\n", aid))
		}
	}
	rawCands, _ := pack.Resources["candidates"].([]any)
	if len(rawCands) == 0 {
		b.WriteString("\n_时间窗内未找到疑似发布会话。_\n")
	} else {
		b.WriteString(fmt.Sprintf("\n共 **%d** 条候选（近→远）：\n\n", len(rawCands)))
		for i, item := range rawCands {
			c, ok := item.(map[string]any)
			if !ok {
				continue
			}
			id, _ := c["id"].(string)
			label, _ := c["label"].(string)
			ui, _ := c["ui_path"].(string)
			digest, _ := c["digest"].(string)
			sha, _ := c["git_sha"].(string)
			b.WriteString(fmt.Sprintf("%d. **%s** `%s`", i+1, firstNonEmpty(label, id), id))
			if digest != "" {
				b.WriteString(fmt.Sprintf(" digest=`%s`", truncateRunes(digest, 64)))
			}
			if sha != "" {
				b.WriteString(fmt.Sprintf(" sha=`%s`", sha))
			}
			b.WriteString("\n")
			if ui != "" {
				ans.Citations = append(ans.Citations, Citation{
					Kind:   "release_session",
					ID:     id,
					Label:  firstNonEmpty(label, id),
					UIPath: ui,
				})
				ans.SuggestedActions = append(ans.SuggestedActions, SuggestedAction{
					ID:     "open_session_" + id,
					Label:  "打开发布会话 " + truncateRunes(id, 8),
					UIPath: ui,
				})
			}
		}
	}
	if pack.SCM != nil && !pack.SCM.Empty() && pack.SCM.GitSHA != "" {
		ans.Citations = append(ans.Citations, Citation{
			Kind:  "scm",
			ID:    pack.SCM.GitSHA,
			Label: pack.SCM.GitSHA,
		})
	}
	if len(pack.Notes) > 0 {
		b.WriteString("\n### 备注\n")
		for _, n := range pack.Notes {
			b.WriteString("- ")
			b.WriteString(n)
			b.WriteString("\n")
		}
	}
	ans.Markdown = b.String()
	return ans
}

// ExplainArtifactQuality 规则解释门禁 / 证据缺类。
func ExplainArtifactQuality(pack *ContextPack, presetPrompt string) *RuleAnswer {
	ans := &RuleAnswer{
		Citations:        []Citation{},
		SuggestedActions: []SuggestedAction{},
	}
	if pack == nil {
		ans.Markdown = "无法组装制品门禁上下文。"
		return ans
	}
	artID := ""
	digest := ""
	if res, ok := pack.Resources["artifact"].(map[string]any); ok {
		artID, _ = res["id"].(string)
		digest, _ = res["digest"].(string)
	}
	uiPath := ""
	if pack.Links != nil {
		uiPath = pack.Links["ui"]
	}
	if uiPath == "" && artID != "" {
		uiPath = "/develop/artifacts/" + artID
	}
	if artID != "" {
		ans.Citations = append(ans.Citations, Citation{
			Kind:   "evidence",
			ID:     artID,
			Label:  firstNonEmpty(digest, artID),
			UIPath: uiPath,
		})
		ans.SuggestedActions = append(ans.SuggestedActions, SuggestedAction{
			ID:     "open_artifact",
			Label:  "打开制品详情",
			UIPath: uiPath,
		})
	}

	var b strings.Builder
	if strings.TrimSpace(presetPrompt) != "" {
		b.WriteString("**问题**：")
		b.WriteString(presetPrompt)
		b.WriteString("\n\n")
	}
	b.WriteString("## 制品门禁解释（规则引擎）\n\n")
	if artID != "" {
		b.WriteString(fmt.Sprintf("- **制品**：`%s`\n", artID))
	}
	if digest != "" {
		b.WriteString(fmt.Sprintf("- **Digest**：`%s`\n", truncateRunes(digest, 72)))
	}
	if pack.SCM != nil && !pack.SCM.Empty() {
		b.WriteString("\n### 源码\n")
		if pack.SCM.Repository != "" {
			b.WriteString(fmt.Sprintf("- 仓库：`%s`\n", pack.SCM.Repository))
		}
		if pack.SCM.GitSHA != "" {
			b.WriteString(fmt.Sprintf("- Commit：`%s`\n", pack.SCM.GitSHA))
			ans.Citations = append(ans.Citations, Citation{
				Kind:  "scm",
				ID:    pack.SCM.GitSHA,
				Label: pack.SCM.GitSHA,
			})
		}
		if pack.SCM.GitRef != "" {
			b.WriteString(fmt.Sprintf("- Ref：`%s`\n", pack.SCM.GitRef))
		}
	} else if pack.Redaction.SCMMissing {
		b.WriteString("\n_未关联到制品 SCM 信息。_\n")
	}

	if qe, ok := pack.Resources["quality_eval"].(map[string]any); ok {
		result, _ := qe["result"].(string)
		blocked, _ := qe["blocked"].(bool)
		var reasons []string
		switch r := qe["reasons"].(type) {
		case []string:
			reasons = r
		case []any:
			for _, x := range r {
				if s, ok := x.(string); ok && strings.TrimSpace(s) != "" {
					reasons = append(reasons, s)
				}
			}
		}
		var failedKinds []string
		switch k := qe["failed_kinds"].(type) {
		case []string:
			failedKinds = k
		case []any:
			for _, x := range k {
				if s, ok := x.(string); ok && strings.TrimSpace(s) != "" {
					failedKinds = append(failedKinds, s)
				}
			}
		}
		b.WriteString("\n### 门禁结论\n")
		if result != "" {
			b.WriteString(fmt.Sprintf("- **结果**：`%s`", result))
			if blocked {
				b.WriteString("（阻断部署）")
			}
			b.WriteString("\n")
		}
		if len(failedKinds) > 0 {
			b.WriteString(fmt.Sprintf("- **未过类型**：`%s`\n", strings.Join(failedKinds, "`, `")))
		}
		if len(reasons) > 0 {
			b.WriteString("- **原因**：\n")
			for _, r := range reasons {
				b.WriteString("  - ")
				b.WriteString(truncateRunes(r, 300))
				b.WriteString("\n")
			}
		}
	} else {
		b.WriteString("\n_门禁评估结果不可用。_\n")
	}

	if rawEvs, ok := pack.Resources["evidences"].([]any); ok && len(rawEvs) > 0 {
		b.WriteString(fmt.Sprintf("\n### 证据摘要（%d）\n", len(rawEvs)))
		for i, item := range rawEvs {
			if i >= 12 {
				b.WriteString(fmt.Sprintf("- …另有 %d 条\n", len(rawEvs)-12))
				break
			}
			ev, ok := item.(map[string]any)
			if !ok {
				continue
			}
			kind, _ := ev["kind"].(string)
			status, _ := ev["status"].(string)
			summary, _ := ev["summary"].(string)
			eid, _ := ev["id"].(string)
			hasReport, _ := ev["has_report"].(bool)
			line := fmt.Sprintf("- `%s` status=`%s`", firstNonEmpty(kind, "?"), firstNonEmpty(status, "-"))
			if summary != "" {
				line += " — " + truncateRunes(summary, 120)
			}
			if metrics, ok := ev["metrics"].(map[string]any); ok && len(metrics) > 0 {
				if kind == "coverage" {
					if dr, ok := metricAsFloat(metrics["diff_rate"]); ok {
						line += fmt.Sprintf(" · diff_rate=%.0f%%", dr*100)
					}
					if lr, ok := metricAsFloat(metrics["line_rate"]); ok {
						line += fmt.Sprintf(" · line_rate=%.0f%%", lr*100)
					}
				}
			}
			if hasReport {
				if kind == "coverage" {
					line += "（有增量/覆盖报告：用 list_uncovered_lines 取未覆盖清单指导补测）"
				} else if kind == "image_scan" {
					line += "（有漏洞明细：用 list_image_findings 取 CVE/包/修复版本；页内点「查看漏洞明细」）"
				} else if kind == "sast" {
					line += "（有 SAST 明细：用 list_sast_findings 取规则/file:line/修复建议；页内点「查看 SAST 明细」）"
				} else if kind == "sca" {
					line += "（有 SCA 明细：用 list_sca_findings 取 OSV/模块/修复版本；页内点「查看 SCA 明细」）"
				} else {
					line += "（有全文报告，可用 get_report_excerpt）"
				}
			}
			b.WriteString(line)
			b.WriteString("\n")
			if eid != "" && hasReport {
				ans.Citations = append(ans.Citations, Citation{
					Kind:  "evidence",
					ID:    eid,
					Label: firstNonEmpty(kind, eid),
				})
			}
		}
	} else {
		b.WriteString("\n_暂无证据条目。_\n")
	}

	if covHint := coverageImproveHint(pack); covHint != "" {
		b.WriteString("\n### 提升增量覆盖率\n")
		b.WriteString(covHint)
		b.WriteString("\n")
	}

	if len(pack.Notes) > 0 {
		b.WriteString("\n### 备注\n")
		for _, n := range pack.Notes {
			b.WriteString("- ")
			b.WriteString(n)
			b.WriteString("\n")
		}
	}
	if uiPath != "" {
		ans.SuggestedActions = append(ans.SuggestedActions, SuggestedAction{
			ID:     "open_evidence_tab",
			Label:  "查看证据 Tab",
			UIPath: uiPath + "?tab=evidence",
		})
	}
	ans.Markdown = b.String()
	return ans
}

// ExplainGeneric 全局入口：引导 + Runbook + 深链（无强制资源）。
func ExplainGeneric(pack *ContextPack, presetPrompt string) *RuleAnswer {
	ans := &RuleAnswer{
		Citations:        []Citation{},
		SuggestedActions: []SuggestedAction{},
	}
	if pack == nil {
		ans.Markdown = "无法组装全局助手上下文。"
		return ans
	}
	var b strings.Builder
	prompt := strings.TrimSpace(presetPrompt)
	if prompt != "" {
		b.WriteString("**问题**：")
		b.WriteString(prompt)
		b.WriteString("\n\n")
	}
	b.WriteString("## ShipDeck 助手（全局）\n\n")
	b.WriteString("我是变更 / 质量语境助手，不是全栈观测 RCA。\n\n")
	if prompt == "" {
		b.WriteString("请直接描述问题，例如：\n")
		b.WriteString("- 流水线失败了怎么查？\n")
		b.WriteString("- 制品门禁挂了缺什么证据？\n")
		b.WriteString("- 告警时段内有没有发布？\n\n")
	} else {
		b.WriteString("### 建议入口\n")
		b.WriteString("- **流水线失败**：打开失败步骤页点「问助手」（`pipeline_task_failed`）\n")
		b.WriteString("- **制品门禁**：打开制品详情点「问助手」（`artifact_quality`）\n")
		b.WriteString("- **告警→变更**：调用 `correlate-changes` / MCP `correlate_changes`\n")
		b.WriteString("- **IDE**：用空间 `ai_reader` Key + MCP 拉 Context Pack\n\n")
	}

	if bound, ok := pack.Resources["bound"].(map[string]any); ok {
		kind, _ := bound["resource_kind"].(string)
		id, _ := bound["resource_id"].(string)
		if kind != "" || id != "" {
			b.WriteString(fmt.Sprintf("- 当前可选绑定：`%s` / `%s`\n\n", firstNonEmpty(kind, "-"), firstNonEmpty(id, "-")))
		}
	}

	if raw, ok := pack.Resources["space_ai_playbooks"].([]any); ok && len(raw) > 0 {
		b.WriteString("### 作业提问手册\n")
		for _, item := range raw {
			kb, ok := item.(map[string]any)
			if !ok {
				continue
			}
			title, _ := kb["title"].(string)
			id, _ := kb["id"].(string)
			aud, _ := kb["audience"].(string)
			body, _ := kb["body"].(string)
			b.WriteString(fmt.Sprintf("- **%s**", firstNonEmpty(title, id)))
			if aud != "" {
				b.WriteString("（")
				b.WriteString(aud)
				b.WriteString("）")
			}
			b.WriteString("\n")
			if body != "" {
				b.WriteString(truncateRunes(body, 400))
				b.WriteString("\n")
			}
		}
		b.WriteString("\n")
	}

	if len(pack.Knowledge) > 0 {
		b.WriteString("### 空间 Runbook\n")
		for _, item := range pack.Knowledge {
			kb, ok := item.(map[string]any)
			if !ok {
				continue
			}
			id, _ := kb["id"].(string)
			title, _ := kb["title"].(string)
			body, _ := kb["body"].(string)
			uri, _ := kb["uri"].(string)
			b.WriteString(fmt.Sprintf("- **%s**", firstNonEmpty(title, id)))
			if uri != "" {
				b.WriteString(fmt.Sprintf("（%s）", uri))
			}
			b.WriteString("\n")
			if body != "" {
				b.WriteString(truncateRunes(body, 600))
				b.WriteString("\n")
			}
			ans.Citations = append(ans.Citations, Citation{
				Kind:  "runbook",
				ID:    id,
				Label: firstNonEmpty(title, id),
			})
		}
		b.WriteString("\n")
	}

	if pack.Links != nil {
		if p := pack.Links["pipeline_tasks"]; p != "" {
			ans.SuggestedActions = append(ans.SuggestedActions, SuggestedAction{
				ID: "open_pipeline_tasks", Label: "流水线任务", UIPath: p,
			})
		}
		if p := pack.Links["artifacts"]; p != "" {
			ans.SuggestedActions = append(ans.SuggestedActions, SuggestedAction{
				ID: "open_artifacts", Label: "应用制品", UIPath: p,
			})
		}
		if p := pack.Links["release_sessions"]; p != "" {
			ans.SuggestedActions = append(ans.SuggestedActions, SuggestedAction{
				ID: "open_release_sessions", Label: "发布会话", UIPath: p,
			})
		}
	}
	if len(pack.Notes) > 0 {
		b.WriteString("### 备注\n")
		for _, n := range pack.Notes {
			b.WriteString("- ")
			b.WriteString(n)
			b.WriteString("\n")
		}
	}
	ans.Markdown = b.String()
	return ans
}

// ExplainReleaseSession 发布会话风险 / 阶段问答（规则引擎）。
func ExplainReleaseSession(pack *ContextPack, presetPrompt string) *RuleAnswer {
	ans := &RuleAnswer{
		Citations:        []Citation{},
		SuggestedActions: []SuggestedAction{},
	}
	if pack == nil {
		ans.Markdown = "无法组装发布会话上下文。"
		return ans
	}
	sessID := ""
	status := ""
	stype := ""
	phase := ""
	verified := false
	var actions []string
	if res, ok := pack.Resources["session"].(map[string]any); ok {
		sessID, _ = res["id"].(string)
		status, _ = res["status"].(string)
		stype, _ = res["session_type"].(string)
		if prog, ok := res["progress"].(map[string]any); ok {
			phase, _ = prog["phase_hint"].(string)
			verified, _ = prog["verified"].(bool)
		}
		switch a := res["available_actions"].(type) {
		case []string:
			actions = a
		case []any:
			for _, x := range a {
				if s, ok := x.(string); ok {
					actions = append(actions, s)
				}
			}
		}
	}
	uiPath := ""
	if pack.Links != nil {
		uiPath = pack.Links["ui"]
	}
	if uiPath == "" && sessID != "" {
		uiPath = "/ops/release-sessions/" + sessID
	}
	if sessID != "" {
		ans.Citations = append(ans.Citations, Citation{
			Kind:   "release_session",
			ID:     sessID,
			Label:  firstNonEmpty(stype, sessID),
			UIPath: uiPath,
		})
		ans.SuggestedActions = append(ans.SuggestedActions, SuggestedAction{
			ID: "open_session", Label: "打开发布会话", UIPath: uiPath,
		})
	}

	var b strings.Builder
	if strings.TrimSpace(presetPrompt) != "" {
		b.WriteString("**问题**：")
		b.WriteString(presetPrompt)
		b.WriteString("\n\n")
	}
	b.WriteString("## 发布会话解释（规则引擎）\n\n")
	if sessID != "" {
		b.WriteString(fmt.Sprintf("- **会话**：`%s`\n", sessID))
	}
	if stype != "" {
		b.WriteString(fmt.Sprintf("- **类型**：`%s`\n", stype))
	}
	if status != "" {
		b.WriteString(fmt.Sprintf("- **状态**：`%s`\n", status))
	}
	if phase != "" {
		b.WriteString(fmt.Sprintf("- **阶段提示**：%s\n", phase))
	}
	b.WriteString(fmt.Sprintf("- **验证确认**：%v\n", verified))
	if len(actions) > 0 {
		b.WriteString(fmt.Sprintf("- **当前可执行动作**：`%s`\n", strings.Join(actions, "`, `")))
		b.WriteString("\n_助手只建议带确认的深链；流量切换请在会话页由人在环执行。_\n")
		for _, act := range actions {
			act = strings.TrimSpace(act)
			if act == "" || uiPath == "" {
				continue
			}
			label, confirm, writeLike := releaseSessionActionHint(act)
			path := uiPath + "?action=" + act
			sa := SuggestedAction{
				ID:     "session_" + act,
				Label:  label,
				UIPath: path,
			}
			if writeLike {
				sa.RequiresConfirm = true
				sa.ConfirmMessage = confirm
			}
			ans.SuggestedActions = append(ans.SuggestedActions, sa)
		}
	}

	if pack.SCM != nil && !pack.SCM.Empty() {
		b.WriteString("\n### 源码\n")
		if pack.SCM.GitSHA != "" {
			b.WriteString(fmt.Sprintf("- Commit：`%s`\n", pack.SCM.GitSHA))
			ans.Citations = append(ans.Citations, Citation{Kind: "scm", ID: pack.SCM.GitSHA, Label: pack.SCM.GitSHA})
		}
		if pack.SCM.Repository != "" {
			b.WriteString(fmt.Sprintf("- 仓库：`%s`\n", pack.SCM.Repository))
		}
	} else if pack.Redaction.SCMMissing {
		b.WriteString("\n_未关联到制品 SCM 信息。_\n")
	}

	if qe, ok := pack.Resources["quality_eval"].(map[string]any); ok {
		result, _ := qe["result"].(string)
		blocked, _ := qe["blocked"].(bool)
		b.WriteString("\n### 制品门禁\n")
		if result != "" {
			b.WriteString(fmt.Sprintf("- **结论**：`%s`", result))
			if blocked {
				b.WriteString("（阻断）")
			}
			b.WriteString("\n")
		}
		if art, ok := pack.Resources["artifact"].(map[string]any); ok {
			if aid, _ := art["id"].(string); aid != "" {
				ans.Citations = append(ans.Citations, Citation{
					Kind: "evidence", ID: aid, Label: "制品门禁",
					UIPath: "/develop/artifacts/" + aid + "?tab=evidence",
				})
			}
		}
	}

	if raw, ok := pack.Resources["deploys"].([]any); ok && len(raw) > 0 {
		b.WriteString(fmt.Sprintf("\n### 近期部署（%d）\n", len(raw)))
		for _, item := range raw {
			if m, ok := item.(map[string]any); ok {
				b.WriteString(fmt.Sprintf("- `%s` status=`%v`\n", m["id"], m["status"]))
			}
		}
	}
	if raw, ok := pack.Resources["traffic_ops"].([]any); ok && len(raw) > 0 {
		b.WriteString(fmt.Sprintf("\n### 近期流量操作（%d）\n", len(raw)))
		for _, item := range raw {
			if m, ok := item.(map[string]any); ok {
				b.WriteString(fmt.Sprintf("- `%s` kind=`%v` executed=`%v`\n", m["id"], m["kind"], m["executed"]))
			}
		}
	}

	if len(pack.Knowledge) > 0 {
		b.WriteString("\n### 空间 Runbook\n")
		for _, item := range pack.Knowledge {
			kb, ok := item.(map[string]any)
			if !ok {
				continue
			}
			id, _ := kb["id"].(string)
			title, _ := kb["title"].(string)
			b.WriteString(fmt.Sprintf("- **%s**\n", firstNonEmpty(title, id)))
			ans.Citations = append(ans.Citations, Citation{Kind: "runbook", ID: id, Label: firstNonEmpty(title, id)})
		}
	}
	if len(pack.Notes) > 0 {
		b.WriteString("\n### 备注\n")
		for _, n := range pack.Notes {
			b.WriteString("- ")
			b.WriteString(n)
			b.WriteString("\n")
		}
	}
	ans.Markdown = b.String()
	return ans
}

func releaseSessionActionHint(action string) (label, confirm string, writeLike bool) {
	switch strings.TrimSpace(action) {
	case "complete":
		return "办结会话", "将打开发布会话并请求办结。不代执行；请在页面确认。", true
	case "cancel":
		return "取消会话", "将打开发布会话并请求取消。不代执行；请在页面确认。", true
	case "fail":
		return "标记失败", "将打开发布会话并请求标记失败。不代执行；请在页面确认。", true
	case "ack_verify":
		return "确认验证", "将打开发布会话并请求确认验证通过。不代执行；请在页面确认。", true
	case "promote_weight", "switch_traffic", "apply_whitelist", "sync_gateway_tag",
		"deploy.roll", "deploy.continue_batch", "deploy.config_only":
		return "执行 " + action, "将打开发布会话定位到写操作「" + action + "」。流量/部署须人在环确认，助手不代执行。", true
	default:
		return "打开动作 " + action, "", false
	}
}

func lookupAgentError(code string) (label, desc string) {
	code = strings.TrimSpace(code)
	if code == "" {
		return "", ""
	}
	for _, o := range agent.DefaultAgentCatalog().Errors {
		if o != nil && o.Value == code {
			return o.Label, o.Description
		}
	}
	return catalog.LabelOf(nil, code, code), ""
}

func coverageImproveHint(pack *ContextPack) string {
	if pack == nil {
		return ""
	}
	rawEvs, ok := pack.Resources["evidences"].([]any)
	if !ok {
		return ""
	}
	for _, item := range rawEvs {
		ev, ok := item.(map[string]any)
		if !ok {
			continue
		}
		if kind, _ := ev["kind"].(string); kind != "coverage" {
			continue
		}
		hasReport, _ := ev["has_report"].(bool)
		eid, _ := ev["id"].(string)
		metrics, _ := ev["metrics"].(map[string]any)
		dr, hasDR := metricAsFloat(metrics["diff_rate"])
		var b strings.Builder
		if hasDR {
			b.WriteString(fmt.Sprintf("- 当前 **diff_rate=%.0f%%**。", dr*100))
		} else {
			b.WriteString("- 已有 coverage 证据。")
		}
		if hasReport && eid != "" {
			b.WriteString(fmt.Sprintf(" 在制品页点「查看增量覆盖」看绿/红行；或对证据 `%s` 调用 **list_uncovered_lines** 取结构化未覆盖清单（优先于 get_report_excerpt）。\n", eid))
		} else if hasReport {
			b.WriteString(" 在制品页打开「查看增量覆盖」，或用 **list_uncovered_lines** 读取未覆盖行。\n")
		} else {
			b.WriteString(" 流水线需配置 `base_ref`（MR 事件会自动注入）并重新上报，才会生成增量报告。\n")
		}
		return b.String()
	}
	return ""
}

func metricAsFloat(v any) (float64, bool) {
	switch t := v.(type) {
	case float64:
		return t, true
	case float32:
		return float64(t), true
	case int:
		return float64(t), true
	case int64:
		return float64(t), true
	case json.Number:
		f, err := t.Float64()
		return f, err == nil
	default:
		return 0, false
	}
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}

func truncateRunes(s string, max int) string {
	r := []rune(s)
	if len(r) <= max {
		return s
	}
	return string(r[:max]) + "…"
}
