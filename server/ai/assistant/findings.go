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

// ListImageFindingsRequest 镜像扫描结构化漏洞清单（指导修复，不靠干瞪眼计数）。
type ListImageFindingsRequest struct {
	EvidenceID     string `json:"evidence_id"`
	Namespace      string `json:"namespace,omitempty"`
	Limit          int    `json:"limit,omitempty" description:"最多返回多少条 finding，默认 80，上限 300"`
	Severities     string `json:"severities,omitempty" description:"逗号分隔 CRITICAL,HIGH；空=全部"`
	OnlyFixable    bool   `json:"only_fixable,omitempty" description:"仅返回有 FixedVersion 的项"`
	MaxPackageFixes int   `json:"max_package_fixes,omitempty" description:"包升级建议条数，默认 40，上限 100"`
}

func (r *ListImageFindingsRequest) Normalize() {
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
	if r.MaxPackageFixes <= 0 {
		r.MaxPackageFixes = 40
	}
	if r.MaxPackageFixes > 100 {
		r.MaxPackageFixes = 100
	}
}

func (r *ListImageFindingsRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("request is required")
	}
	r.Normalize()
	if r.EvidenceID == "" {
		return fmt.Errorf("evidence_id is required")
	}
	return nil
}

// ImageFindingView 单条漏洞。
type ImageFindingView struct {
	Severity         string `json:"severity"`
	VulnerabilityID  string `json:"vulnerability_id"`
	Title            string `json:"title,omitempty"`
	PkgName          string `json:"pkg_name"`
	InstalledVersion string `json:"installed_version,omitempty"`
	FixedVersion     string `json:"fixed_version,omitempty"`
	PrimaryURL       string `json:"primary_url,omitempty"`
	Target           string `json:"target,omitempty"`
	FixHint          string `json:"fix_hint"`
}

// PackageFixView 按包聚合的升级建议。
type PackageFixView struct {
	PkgName          string   `json:"pkg_name"`
	InstalledVersion string   `json:"installed_version,omitempty"`
	FixedVersion     string   `json:"fixed_version,omitempty"`
	SeverityMax      string   `json:"severity_max"`
	VulnCount        int      `json:"vuln_count"`
	VulnerabilityIDs []string `json:"vulnerability_ids,omitempty"`
	FixHint          string   `json:"fix_hint"`
}

// ListImageFindingsResponse AI / 产品抽屉可消费。
type ListImageFindingsResponse struct {
	EvidenceID   string            `json:"evidence_id"`
	HasReport    bool              `json:"has_report"`
	TargetImage  string            `json:"target_image,omitempty"`
	Critical     int               `json:"critical"`
	High         int               `json:"high"`
	Medium       int               `json:"medium"`
	Low          int               `json:"low"`
	PackageFixes []PackageFixView  `json:"package_fixes"`
	Findings     []ImageFindingView `json:"findings"`
	Truncated    bool              `json:"truncated"`
	Hint         string            `json:"hint,omitempty"`
	ReportURI    string            `json:"report_uri,omitempty"`
}

var imageScanScriptRe = regexp.MustCompile(`(?is)<script[^>]*id=["']image-scan-data["'][^>]*>([\s\S]*?)</script>`)

// FetchImageFindings 从镜像扫描产品报告解析结构化漏洞清单。
func FetchImageFindings(ctx context.Context, in *ListImageFindingsRequest) (*ListImageFindingsResponse, error) {
	if err := in.Validate(); err != nil {
		return nil, exception.NewBadRequest("%s", err.Error())
	}
	body, _, _, meta, err := artifact.GetService().OpenEvidenceReport(ctx, in.EvidenceID)
	if err != nil {
		if exception.IsNotFoundError(err) && strings.TrimSpace(meta.Id) != "" {
			return &ListImageFindingsResponse{
				EvidenceID: in.EvidenceID,
				HasReport:  false,
				ReportURI:  artifact.StableEvidenceReportPath(in.EvidenceID),
				Hint:       "该证据无报告：请为 image_scan Job 注入 environment_id（环境需 object_storage）后重新扫描",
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
	parsed, ok := parseImageScanPayload(string(raw))
	if !ok {
		return &ListImageFindingsResponse{
			EvidenceID: in.EvidenceID,
			HasReport:  true,
			ReportURI:  firstNonEmpty(strings.TrimSpace(meta.ReportURI), artifact.StableEvidenceReportPath(in.EvidenceID)),
			Hint:       "报告中未找到 image-scan-data；请升级 image_scan 插件后重新扫描",
		}, nil
	}

	out := &ListImageFindingsResponse{
		EvidenceID:  in.EvidenceID,
		HasReport:   true,
		TargetImage: strMap(parsed, "target_image", "TargetImage"),
		ReportURI:   firstNonEmpty(strings.TrimSpace(meta.ReportURI), artifact.StableEvidenceReportPath(in.EvidenceID)),
		Hint:        strMap(parsed, "hint", "Hint"),
	}
	if out.Hint == "" {
		out.Hint = "优先按 package_fixes 升级包并重建镜像；制品页「查看漏洞明细」对照验收"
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
		out.Findings = append(out.Findings, ImageFindingView{
			Severity:         sev,
			VulnerabilityID:  strMap(fm, "vulnerability_id", "VulnerabilityID"),
			Title:            strMap(fm, "title", "Title"),
			PkgName:          strMap(fm, "pkg_name", "PkgName"),
			InstalledVersion: strMap(fm, "installed_version", "InstalledVersion"),
			FixedVersion:     fixed,
			PrimaryURL:       strMap(fm, "primary_url", "PrimaryURL"),
			Target:           strMap(fm, "target", "Target"),
			FixHint:          strMap(fm, "fix_hint", "FixHint"),
		})
	}
	sort.SliceStable(out.Findings, func(i, j int) bool {
		ri, rj := imageSevRank(out.Findings[i].Severity), imageSevRank(out.Findings[j].Severity)
		if ri != rj {
			return ri < rj
		}
		return out.Findings[i].VulnerabilityID < out.Findings[j].VulnerabilityID
	})
	if len(out.Findings) > in.Limit {
		out.Findings = out.Findings[:in.Limit]
		out.Truncated = true
	}

	fixesRaw, _ := parsed["package_fixes"].([]any)
	if fixesRaw == nil {
		fixesRaw, _ = parsed["PackageFixes"].([]any)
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
		ids := stringSliceMap(fm, "vulnerability_ids", "VulnerabilityIDs")
		cnt, _ := intMap(fm, "vuln_count", "VulnCount")
		if cnt == 0 {
			cnt = len(ids)
		}
		out.PackageFixes = append(out.PackageFixes, PackageFixView{
			PkgName:          strMap(fm, "pkg_name", "PkgName"),
			InstalledVersion: strMap(fm, "installed_version", "InstalledVersion"),
			FixedVersion:     fixed,
			SeverityMax:      sev,
			VulnCount:        cnt,
			VulnerabilityIDs: ids,
			FixHint:          strMap(fm, "fix_hint", "FixHint"),
		})
	}
	if len(out.PackageFixes) > in.MaxPackageFixes {
		out.PackageFixes = out.PackageFixes[:in.MaxPackageFixes]
		out.Truncated = true
	}
	return out, nil
}

func imageSevRank(s string) int {
	switch strings.ToUpper(s) {
	case "CRITICAL":
		return 0
	case "HIGH":
		return 1
	case "MEDIUM":
		return 2
	default:
		return 3
	}
}

func parseImageScanPayload(text string) (map[string]any, bool) {
	if m := imageScanScriptRe.FindStringSubmatch(text); len(m) > 1 {
		var obj map[string]any
		if json.Unmarshal([]byte(strings.TrimSpace(m[1])), &obj) == nil && obj != nil {
			return obj, true
		}
	}
	var obj map[string]any
	if json.Unmarshal([]byte(strings.TrimSpace(text)), &obj) == nil && obj != nil {
		if _, ok := obj["findings"]; ok || obj["Findings"] != nil || obj["package_fixes"] != nil {
			return obj, true
		}
	}
	return nil, false
}

func stringSliceMap(m map[string]any, keys ...string) []string {
	for _, k := range keys {
		v, ok := m[k]
		if !ok || v == nil {
			continue
		}
		switch t := v.(type) {
		case []any:
			out := make([]string, 0, len(t))
			for _, x := range t {
				s := strings.TrimSpace(fmt.Sprint(x))
				if s != "" && s != "<nil>" {
					out = append(out, s)
				}
			}
			return out
		case []string:
			return t
		}
	}
	return nil
}
