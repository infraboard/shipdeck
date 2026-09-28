package assistant

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"regexp"
	"sort"
	"strings"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/shipdeck/server/flow/artifact"
)

// ListSastFindingsRequest SAST 结构化问题清单（规则聚合 + file:line）。
type ListSastFindingsRequest struct {
	EvidenceID  string `json:"evidence_id"`
	Namespace   string `json:"namespace,omitempty"`
	Limit       int    `json:"limit,omitempty" description:"最多返回多少条 finding，默认 80，上限 300"`
	Severities  string `json:"severities,omitempty" description:"逗号分隔 CRITICAL,HIGH；空=全部"`
	MaxRuleFixes int   `json:"max_rule_fixes,omitempty" description:"规则修复建议条数，默认 40，上限 100"`
}

func (r *ListSastFindingsRequest) Normalize() {
	if r == nil {
		return
	}
	r.EvidenceID = strings.TrimSpace(r.EvidenceID)
	r.Namespace = strings.TrimSpace(r.Namespace)
	r.Severities = strings.ToUpper(strings.TrimSpace(r.Severities))
	if r.Limit <= 0 {
		r.Limit = 80
	}
	if r.Limit > 300 {
		r.Limit = 300
	}
	if r.MaxRuleFixes <= 0 {
		r.MaxRuleFixes = 40
	}
	if r.MaxRuleFixes > 100 {
		r.MaxRuleFixes = 100
	}
}

func (r *ListSastFindingsRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("request is required")
	}
	r.Normalize()
	if r.EvidenceID == "" {
		return fmt.Errorf("evidence_id is required")
	}
	return nil
}

// SastFindingView 单条可定位问题。
type SastFindingView struct {
	Severity   string `json:"severity"`
	Confidence string `json:"confidence,omitempty"`
	RuleID     string `json:"rule_id"`
	Title      string `json:"title,omitempty"`
	File       string `json:"file"`
	Line       int    `json:"line"`
	Column     int    `json:"column,omitempty"`
	Code       string `json:"code,omitempty"`
	CWE        string `json:"cwe,omitempty"`
	CWEURL     string `json:"cwe_url,omitempty"`
	FixHint    string `json:"fix_hint"`
}

// SastRuleFixView 按规则聚合的修复建议。
type SastRuleFixView struct {
	RuleID      string   `json:"rule_id"`
	SeverityMax string   `json:"severity_max"`
	Count       int      `json:"count"`
	SampleFiles []string `json:"sample_files,omitempty"`
	FixHint     string   `json:"fix_hint"`
	Title       string   `json:"title,omitempty"`
}

// ListSastFindingsResponse AI / 产品抽屉可消费。
type ListSastFindingsResponse struct {
	EvidenceID string            `json:"evidence_id"`
	HasReport  bool              `json:"has_report"`
	Tool       string            `json:"tool,omitempty"`
	Critical   int               `json:"critical"`
	High       int               `json:"high"`
	Medium     int               `json:"medium"`
	Low        int               `json:"low"`
	RuleFixes  []SastRuleFixView `json:"rule_fixes"`
	Findings   []SastFindingView `json:"findings"`
	Truncated  bool              `json:"truncated"`
	Hint       string            `json:"hint,omitempty"`
	ReportURI  string            `json:"report_uri,omitempty"`
}

var sastFindingsScriptRe = regexp.MustCompile(`(?is)<script[^>]*id=["']sast-findings-data["'][^>]*>([\s\S]*?)</script>`)

// FetchSastFindings 从 SAST 产品报告解析结构化问题清单。
func FetchSastFindings(ctx context.Context, in *ListSastFindingsRequest) (*ListSastFindingsResponse, error) {
	if err := in.Validate(); err != nil {
		return nil, exception.NewBadRequest("%s", err.Error())
	}
	body, _, _, meta, err := artifact.GetService().OpenEvidenceReport(ctx, in.EvidenceID)
	if err != nil {
		if exception.IsNotFoundError(err) && strings.TrimSpace(meta.Id) != "" {
			return &ListSastFindingsResponse{
				EvidenceID: in.EvidenceID,
				HasReport:  false,
				ReportURI:  artifact.StableEvidenceReportPath(in.EvidenceID),
				Hint:       "该证据无报告：请为 go_sast / sast Job 注入 environment_id（环境需 object_storage）后重新扫描",
			}, nil
		}
		return nil, err
	}
	defer body.Close()

	if ns := strings.TrimSpace(in.Namespace); ns != "" {
		metaNS := strings.TrimSpace(meta.Namespace)
		if metaNS == "" && strings.TrimSpace(meta.ArtifactId) != "" {
			if art, aerr := artifact.GetService().DescribeArtifact(ctx, artifact.NewDescribeArtifactRequest(meta.ArtifactId)); aerr == nil && art != nil {
				metaNS = strings.TrimSpace(art.Namespace)
			}
		}
		if metaNS != "" && metaNS != ns {
			return nil, exception.NewNotFound("evidence %s not found", in.EvidenceID)
		}
	}

	raw, readErr := io.ReadAll(io.LimitReader(body, 12<<20))
	if readErr != nil {
		return nil, exception.NewInternalServerError("read evidence report: %s", readErr.Error())
	}
	parsed, ok := parseSastFindingsPayload(string(raw))
	if !ok {
		return &ListSastFindingsResponse{
			EvidenceID: in.EvidenceID,
			HasReport:  true,
			ReportURI:  firstNonEmpty(strings.TrimSpace(meta.ReportURI), artifact.StableEvidenceReportPath(in.EvidenceID)),
			Hint:       "报告中未找到 sast-findings-data；请升级 go_sast 插件后重新扫描",
		}, nil
	}

	out := &ListSastFindingsResponse{
		EvidenceID: in.EvidenceID,
		HasReport:  true,
		Tool:       strMap(parsed, "tool", "Tool"),
		ReportURI:  firstNonEmpty(strings.TrimSpace(meta.ReportURI), artifact.StableEvidenceReportPath(in.EvidenceID)),
		Hint:       strMap(parsed, "hint", "Hint"),
	}
	if out.Hint == "" {
		out.Hint = "优先按 rule_fixes 修高频规则；制品页「查看 SAST 明细」对照 file:line 验收"
	}
	if n, ok := intMap(parsed, "critical", "Critical"); ok {
		out.Critical = n
	}
	if n, ok := intMap(parsed, "high", "High"); ok {
		out.High = n
	}
	if n, ok := intMap(parsed, "medium", "Medium"); ok {
		out.Medium = n
	}
	if n, ok := intMap(parsed, "low", "Low"); ok {
		out.Low = n
	}

	sevAllow := map[string]bool{}
	if in.Severities != "" {
		for _, s := range strings.Split(in.Severities, ",") {
			s = strings.TrimSpace(s)
			if s != "" {
				sevAllow[s] = true
			}
		}
	}

	findingsRaw, _ := parsed["findings"].([]any)
	if findingsRaw == nil {
		findingsRaw, _ = parsed["Findings"].([]any)
	}
	for _, row := range findingsRaw {
		fm, ok := row.(map[string]any)
		if !ok {
			continue
		}
		sev := strings.ToUpper(strMap(fm, "severity", "Severity"))
		if len(sevAllow) > 0 && !sevAllow[sev] {
			continue
		}
		line, _ := intMap(fm, "line", "Line")
		col, _ := intMap(fm, "column", "Column")
		out.Findings = append(out.Findings, SastFindingView{
			Severity:   sev,
			Confidence: strMap(fm, "confidence", "Confidence"),
			RuleID:     strMap(fm, "rule_id", "RuleID"),
			Title:      strMap(fm, "title", "Title"),
			File:       strMap(fm, "file", "File"),
			Line:       line,
			Column:     col,
			Code:       strMap(fm, "code", "Code"),
			CWE:        strMap(fm, "cwe", "CWE"),
			CWEURL:     strMap(fm, "cwe_url", "CWEURL"),
			FixHint:    strMap(fm, "fix_hint", "FixHint"),
		})
	}
	sort.SliceStable(out.Findings, func(i, j int) bool {
		ri, rj := imageSevRank(out.Findings[i].Severity), imageSevRank(out.Findings[j].Severity)
		if ri != rj {
			return ri < rj
		}
		if out.Findings[i].RuleID != out.Findings[j].RuleID {
			return out.Findings[i].RuleID < out.Findings[j].RuleID
		}
		if out.Findings[i].File != out.Findings[j].File {
			return out.Findings[i].File < out.Findings[j].File
		}
		return out.Findings[i].Line < out.Findings[j].Line
	})
	if len(out.Findings) > in.Limit {
		out.Findings = out.Findings[:in.Limit]
		out.Truncated = true
	}

	fixesRaw, _ := parsed["rule_fixes"].([]any)
	if fixesRaw == nil {
		fixesRaw, _ = parsed["RuleFixes"].([]any)
	}
	for _, row := range fixesRaw {
		fm, ok := row.(map[string]any)
		if !ok {
			continue
		}
		sev := strings.ToUpper(strMap(fm, "severity_max", "SeverityMax"))
		if len(sevAllow) > 0 && !sevAllow[sev] {
			continue
		}
		cnt, _ := intMap(fm, "count", "Count")
		out.RuleFixes = append(out.RuleFixes, SastRuleFixView{
			RuleID:      strMap(fm, "rule_id", "RuleID"),
			SeverityMax: sev,
			Count:       cnt,
			SampleFiles: stringSliceMap(fm, "sample_files", "SampleFiles"),
			FixHint:     strMap(fm, "fix_hint", "FixHint"),
			Title:       strMap(fm, "title", "Title"),
		})
	}
	if len(out.RuleFixes) > in.MaxRuleFixes {
		out.RuleFixes = out.RuleFixes[:in.MaxRuleFixes]
		out.Truncated = true
	}
	return out, nil
}

func parseSastFindingsPayload(text string) (map[string]any, bool) {
	if m := sastFindingsScriptRe.FindStringSubmatch(text); len(m) > 1 {
		var obj map[string]any
		if json.Unmarshal([]byte(strings.TrimSpace(m[1])), &obj) == nil && obj != nil {
			return obj, true
		}
	}
	var obj map[string]any
	if json.Unmarshal([]byte(strings.TrimSpace(text)), &obj) == nil && obj != nil {
		if _, ok := obj["findings"]; ok || obj["Findings"] != nil || obj["rule_fixes"] != nil {
			return obj, true
		}
	}
	return nil, false
}
