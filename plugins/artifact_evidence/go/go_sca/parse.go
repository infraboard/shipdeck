package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

type scaMetrics struct {
	Critical       int
	High           int
	Medium         int
	Low            int
	ComponentCount int
	Findings       []ScaFinding
}

// ScaFinding 单条可修的依赖漏洞（govulncheck）。
type ScaFinding struct {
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

type osvInfo struct {
	ID       string
	Severity string
	Summary  string
	Aliases  []string
}

// parseGovulncheckJSON 解析 govulncheck -json 流式输出，产出计数 + finding 明细。
func parseGovulncheckJSON(r io.Reader) (scaMetrics, error) {
	osvByID := map[string]osvInfo{}
	components := map[string]struct{}{}
	// 同一 OSV+module 去重，保留第一条带定位的
	seen := map[string]struct{}{}
	var findings []ScaFinding

	sc := bufio.NewScanner(r)
	buf := make([]byte, 0, 64*1024)
	sc.Buffer(buf, 8*1024*1024)

	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		var msg map[string]json.RawMessage
		if err := json.Unmarshal([]byte(line), &msg); err != nil {
			continue
		}
		if raw, ok := firstKey(msg, "OSV", "osv"); ok {
			var osv struct {
				ID               string   `json:"id"`
				Summary          string   `json:"summary"`
				Details          string   `json:"details"`
				Aliases          []string `json:"aliases"`
				DatabaseSpecific struct {
					Severity string `json:"severity"`
				} `json:"database_specific"`
				Severity string `json:"severity"`
			}
			if err := json.Unmarshal(raw, &osv); err != nil || osv.ID == "" {
				continue
			}
			sev := osv.DatabaseSpecific.Severity
			if sev == "" {
				sev = osv.Severity
			}
			title := strings.TrimSpace(osv.Summary)
			if title == "" {
				title = truncateStr(strings.TrimSpace(osv.Details), 160)
			}
			osvByID[osv.ID] = osvInfo{
				ID:       osv.ID,
				Severity: normalizeSCASev(sev),
				Summary:  title,
				Aliases:  filterCVEs(osv.Aliases),
			}
		}
		if raw, ok := firstKey(msg, "Finding", "finding"); ok {
			var finding struct {
				OSV          string `json:"osv"`
				FixedVersion string `json:"fixed_version"`
				Trace        []struct {
					Module   string `json:"module"`
					Version  string `json:"version"`
					Package  string `json:"package"`
					Function string `json:"function"`
					Position struct {
						Filename string `json:"filename"`
						Line     int    `json:"line"`
						Column   int    `json:"column"`
					} `json:"position"`
				} `json:"trace"`
			}
			if err := json.Unmarshal(raw, &finding); err != nil || finding.OSV == "" {
				continue
			}
			module, version, pkg, file, line := "", "", "", "", 0
			for _, t := range finding.Trace {
				if t.Module != "" {
					components[t.Module] = struct{}{}
					if module == "" {
						module = t.Module
						version = t.Version
						pkg = t.Package
					}
				}
				if t.Position.Filename != "" && file == "" {
					file = t.Position.Filename
					line = t.Position.Line
					if t.Package != "" {
						pkg = t.Package
					}
					if t.Module != "" {
						module = t.Module
						version = t.Version
					}
				}
			}
			key := finding.OSV + "|" + module + "|" + file + "|" + fmt.Sprintf("%d", line)
			if _, ok := seen[key]; ok {
				continue
			}
			seen[key] = struct{}{}

			info := osvByID[finding.OSV]
			sev := info.Severity
			if sev == "" {
				sev = "MEDIUM"
			}
			title := info.Summary
			fixed := strings.TrimSpace(finding.FixedVersion)
			findings = append(findings, ScaFinding{
				Severity:         sev,
				OSVID:            finding.OSV,
				CVEIDs:           append([]string(nil), info.Aliases...),
				Title:            title,
				Module:           module,
				InstalledVersion: version,
				FixedVersion:     fixed,
				Package:          pkg,
				File:             file,
				Line:             line,
				PrimaryURL:       osvPrimaryURL(finding.OSV),
				FixHint:          scaFixHint(module, version, fixed, finding.OSV, file, line),
			})
		}
	}
	if err := sc.Err(); err != nil {
		return scaMetrics{}, err
	}

	var m scaMetrics
	m.ComponentCount = len(components)
	m.Findings = findings
	counted := map[string]struct{}{}
	for _, f := range findings {
		if _, ok := counted[f.OSVID]; ok {
			continue
		}
		counted[f.OSVID] = struct{}{}
		bumpSCA(&m, f.Severity)
	}
	return m, nil
}

func filterCVEs(aliases []string) []string {
	out := make([]string, 0, len(aliases))
	for _, a := range aliases {
		a = strings.TrimSpace(a)
		if strings.HasPrefix(strings.ToUpper(a), "CVE-") {
			out = append(out, a)
		}
	}
	return out
}

func osvPrimaryURL(id string) string {
	id = strings.TrimSpace(id)
	if id == "" {
		return ""
	}
	if strings.HasPrefix(id, "GO-") {
		return "https://pkg.go.dev/vuln/" + id
	}
	return "https://osv.dev/vulnerability/" + id
}

func scaFixHint(module, installed, fixed, osv, file string, line int) string {
	mod := firstNonEmptyStr(module, "依赖模块")
	switch {
	case fixed != "" && installed != "":
		base := fmt.Sprintf("升级 %s：%s → %s（%s）", mod, installed, fixed, osv)
		if file != "" && line > 0 {
			return base + fmt.Sprintf("；调用点 %s:%d", file, line)
		}
		return base
	case fixed != "":
		return fmt.Sprintf("升级 %s 至 %s 或更高（%s）", mod, fixed, osv)
	case file != "" && line > 0:
		return fmt.Sprintf("在 %s:%d 排查对 %s 的调用；暂无修复版本时可换依赖或加缓解（%s）", file, line, mod, osv)
	default:
		return fmt.Sprintf("升级或替换 %s；查看 %s 说明（暂无固定修复版本时需评估缓解）", mod, osv)
	}
}

func firstNonEmptyStr(ss ...string) string {
	for _, s := range ss {
		if strings.TrimSpace(s) != "" {
			return strings.TrimSpace(s)
		}
	}
	return ""
}

func truncateStr(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "…"
}

func normalizeSCASev(severity string) string {
	switch strings.ToUpper(strings.TrimSpace(severity)) {
	case "CRITICAL", "CRIT":
		return "CRITICAL"
	case "HIGH", "ERROR":
		return "HIGH"
	case "MEDIUM", "MODERATE", "WARNING", "WARN":
		return "MEDIUM"
	case "LOW", "INFO", "NOTE", "":
		return "LOW"
	default:
		return "LOW"
	}
}

func firstKey(m map[string]json.RawMessage, keys ...string) (json.RawMessage, bool) {
	for _, k := range keys {
		if v, ok := m[k]; ok {
			return v, true
		}
	}
	return nil, false
}

func bumpSCA(m *scaMetrics, severity string) {
	switch normalizeSCASev(severity) {
	case "CRITICAL":
		m.Critical++
	case "HIGH":
		m.High++
	case "MEDIUM":
		m.Medium++
	default:
		m.Low++
	}
}

func (m scaMetrics) summary() string {
	return fmt.Sprintf("sca vulns=%d critical=%d high=%d medium=%d low=%d components=%d",
		m.Critical+m.High+m.Medium+m.Low, m.Critical, m.High, m.Medium, m.Low, m.ComponentCount)
}

func (m scaMetrics) extra() map[string]any {
	return map[string]any{
		"critical":        m.Critical,
		"high":            m.High,
		"medium":          m.Medium,
		"low":             m.Low,
		"component_count": m.ComponentCount,
		"findings_count":  len(m.Findings),
	}
}
