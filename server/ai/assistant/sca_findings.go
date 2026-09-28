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

// ListScaFindingsRequest SCA 结构化依赖漏洞清单。
type ListScaFindingsRequest struct {
	EvidenceID     string `json:"evidence_id"`
	Namespace      string `json:"namespace,omitempty"`
	Limit          int    `json:"limit,omitempty" description:"最多返回多少条 finding，默认 80，上限 300"`
	Severities     string `json:"severities,omitempty" description:"逗号分隔 CRITICAL,HIGH；空=全部"`
	OnlyFixable    bool   `json:"only_fixable,omitempty" description:"仅返回有 FixedVersion 的项"`
	MaxModuleFixes int    `json:"max_module_fixes,omitempty" description:"模块升级建议条数，默认 40，上限 100"`
}

func (r *ListScaFindingsRequest) Normalize() {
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
	if r.MaxModuleFixes <= 0 {
		r.MaxModuleFixes = 40
	}
	if r.MaxModuleFixes > 100 {
		r.MaxModuleFixes = 100
	}
}

func (r *ListScaFindingsRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("request is required")
	}
	r.Normalize()
	if r.EvidenceID == "" {
		return fmt.Errorf("evidence_id is required")
	}
	return nil
}

// ScaFindingView 单条依赖漏洞。
type ScaFindingView struct {
	Severity         string   `json:"severity"`
	OSVID            string   `json:"osv_id"`
	CVEIDs           []string `json:"cve_ids,omitempty"`
	Title            string   `json:"title,omitempty"`
	Module           string   `json:"module"`
	InstalledVersion string   `json:"installed_version,omitempty"`
	FixedVersion     string   `json:"fixed_version,omitempty"`
	Package          string   `json:"package,omitempty"`
	File             string   `json:"file,omitempty"`
	Line             int      `json:"line,omitempty"`
	PrimaryURL       string   `json:"primary_url,omitempty"`
	FixHint          string   `json:"fix_hint"`
}

// ScaModuleFixView 按模块聚合升级建议。
type ScaModuleFixView struct {
	Module           string   `json:"module"`
	InstalledVersion string   `json:"installed_version,omitempty"`
	FixedVersion     string   `json:"fixed_version,omitempty"`
	SeverityMax      string   `json:"severity_max"`
	VulnCount        int      `json:"vuln_count"`
	OSVIDs           []string `json:"osv_ids,omitempty"`
	FixHint          string   `json:"fix_hint"`
}

// ListScaFindingsResponse AI / 产品抽屉可消费。
type ListScaFindingsResponse struct {
	EvidenceID  string             `json:"evidence_id"`
	HasReport   bool               `json:"has_report"`
	Tool        string             `json:"tool,omitempty"`
	Critical    int                `json:"critical"`
	High        int                `json:"high"`
	Medium      int                `json:"medium"`
	Low         int                `json:"low"`
	ModuleFixes []ScaModuleFixView `json:"module_fixes"`
	Findings    []ScaFindingView   `json:"findings"`
	Truncated   bool               `json:"truncated"`
	Hint        string             `json:"hint,omitempty"`
	ReportURI   string             `json:"report_uri,omitempty"`
}

var scaFindingsScriptRe = regexp.MustCompile(`(?is)<script[^>]*id=["']sca-findings-data["'][^>]*>([\s\S]*?)</script>`)

// FetchScaFindings 从 SCA 产品报告解析结构化漏洞清单。
func FetchScaFindings(ctx context.Context, in *ListScaFindingsRequest) (*ListScaFindingsResponse, error) {
	if err := in.Validate(); err != nil {
		return nil, exception.NewBadRequest("%s", err.Error())
	}
	body, _, _, meta, err := artifact.GetService().OpenEvidenceReport(ctx, in.EvidenceID)
	if err != nil {
		if exception.IsNotFoundError(err) && strings.TrimSpace(meta.Id) != "" {
			return &ListScaFindingsResponse{
				EvidenceID: in.EvidenceID,
				HasReport:  false,
				ReportURI:  artifact.StableEvidenceReportPath(in.EvidenceID),
				Hint:       "该证据无报告：请为 go_sca / sca Job 注入 environment_id（环境需 object_storage）后重新扫描",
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
	parsed, ok := parseScaFindingsPayload(string(raw))
	if !ok {
		return &ListScaFindingsResponse{
			EvidenceID: in.EvidenceID,
			HasReport:  true,
			ReportURI:  firstNonEmpty(strings.TrimSpace(meta.ReportURI), artifact.StableEvidenceReportPath(in.EvidenceID)),
			Hint:       "报告中未找到 sca-findings-data；请升级 go_sca 插件后重新扫描",
		}, nil
	}

	out := &ListScaFindingsResponse{
		EvidenceID: in.EvidenceID,
		HasReport:  true,
		Tool:       strMap(parsed, "tool", "Tool"),
		ReportURI:  firstNonEmpty(strings.TrimSpace(meta.ReportURI), artifact.StableEvidenceReportPath(in.EvidenceID)),
		Hint:       strMap(parsed, "hint", "Hint"),
	}
	if out.Hint == "" {
		out.Hint = "优先按 module_fixes 升级依赖；制品页「查看 SCA 明细」对照验收"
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
		fixed := strMap(fm, "fixed_version", "FixedVersion")
		if in.OnlyFixable && fixed == "" {
			continue
		}
		line, _ := intMap(fm, "line", "Line")
		out.Findings = append(out.Findings, ScaFindingView{
			Severity:         sev,
			OSVID:            strMap(fm, "osv_id", "OSVID"),
			CVEIDs:           stringSliceMap(fm, "cve_ids", "CVEIDs"),
			Title:            strMap(fm, "title", "Title"),
			Module:           strMap(fm, "module", "Module"),
			InstalledVersion: strMap(fm, "installed_version", "InstalledVersion"),
			FixedVersion:     fixed,
			Package:          strMap(fm, "package", "Package"),
			File:             strMap(fm, "file", "File"),
			Line:             line,
			PrimaryURL:       strMap(fm, "primary_url", "PrimaryURL"),
			FixHint:          strMap(fm, "fix_hint", "FixHint"),
		})
	}
	sort.SliceStable(out.Findings, func(i, j int) bool {
		ri, rj := imageSevRank(out.Findings[i].Severity), imageSevRank(out.Findings[j].Severity)
		if ri != rj {
			return ri < rj
		}
		return out.Findings[i].OSVID < out.Findings[j].OSVID
	})
	if len(out.Findings) > in.Limit {
		out.Findings = out.Findings[:in.Limit]
		out.Truncated = true
	}

	fixesRaw, _ := parsed["module_fixes"].([]any)
	if fixesRaw == nil {
		fixesRaw, _ = parsed["ModuleFixes"].([]any)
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
		fixed := strMap(fm, "fixed_version", "FixedVersion")
		if in.OnlyFixable && fixed == "" {
			continue
		}
		ids := stringSliceMap(fm, "osv_ids", "OSVIDs")
		cnt, _ := intMap(fm, "vuln_count", "VulnCount")
		if cnt == 0 {
			cnt = len(ids)
		}
		out.ModuleFixes = append(out.ModuleFixes, ScaModuleFixView{
			Module:           strMap(fm, "module", "Module"),
			InstalledVersion: strMap(fm, "installed_version", "InstalledVersion"),
			FixedVersion:     fixed,
			SeverityMax:      sev,
			VulnCount:        cnt,
			OSVIDs:           ids,
			FixHint:          strMap(fm, "fix_hint", "FixHint"),
		})
	}
	if len(out.ModuleFixes) > in.MaxModuleFixes {
		out.ModuleFixes = out.ModuleFixes[:in.MaxModuleFixes]
		out.Truncated = true
	}
	return out, nil
}

func parseScaFindingsPayload(text string) (map[string]any, bool) {
	if m := scaFindingsScriptRe.FindStringSubmatch(text); len(m) > 1 {
		var obj map[string]any
		if json.Unmarshal([]byte(strings.TrimSpace(m[1])), &obj) == nil && obj != nil {
			return obj, true
		}
	}
	var obj map[string]any
	if json.Unmarshal([]byte(strings.TrimSpace(text)), &obj) == nil && obj != nil {
		if _, ok := obj["findings"]; ok || obj["Findings"] != nil || obj["module_fixes"] != nil {
			return obj, true
		}
	}
	return nil, false
}
