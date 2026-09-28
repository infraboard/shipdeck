package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/infraboard/shipdeck/plugins/artifact_evidence/common"
)

type scaMetrics struct {
	Critical, High, Medium, Low, ComponentCount int
	Findings                                    []common.ScaFinding
}

func parseNpmAuditJSON(r io.Reader) (scaMetrics, error) {
	raw, err := io.ReadAll(r)
	if err != nil {
		return scaMetrics{}, err
	}
	// npm audit --json：v1 的 metadata.dependencies 是 int；
	// auditReportVersion=2 起变为对象（含 total / prod / …）。
	var report struct {
		Metadata struct {
			Vulnerabilities struct {
				Info     int `json:"info"`
				Low      int `json:"low"`
				Moderate int `json:"moderate"`
				High     int `json:"high"`
				Critical int `json:"critical"`
			} `json:"vulnerabilities"`
			Dependencies json.RawMessage `json:"dependencies"`
			TotalDeps    int             `json:"totalDependencies"`
		} `json:"metadata"`
		Vulnerabilities map[string]struct {
			Name     string `json:"name"`
			Severity string `json:"severity"`
			Via      any    `json:"via"`
			Range    string `json:"range"`
			FixAvailable any `json:"fixAvailable"`
		} `json:"vulnerabilities"`
	}
	if err := json.Unmarshal(raw, &report); err != nil {
		return scaMetrics{}, fmt.Errorf("npm audit json: %w", err)
	}
	m := scaMetrics{
		Critical: report.Metadata.Vulnerabilities.Critical,
		High:     report.Metadata.Vulnerabilities.High,
		Medium:   report.Metadata.Vulnerabilities.Moderate,
		Low:      report.Metadata.Vulnerabilities.Low + report.Metadata.Vulnerabilities.Info,
	}
	m.ComponentCount = parseNpmDependencyCount(report.Metadata.Dependencies)
	if m.ComponentCount == 0 {
		m.ComponentCount = report.Metadata.TotalDeps
	}
	if m.ComponentCount == 0 {
		m.ComponentCount = len(report.Vulnerabilities)
	}
	for name, v := range report.Vulnerabilities {
		pkg := strings.TrimSpace(v.Name)
		if pkg == "" {
			pkg = name
		}
		sev := strings.ToUpper(strings.TrimSpace(v.Severity))
		if sev == "" {
			sev = "MEDIUM"
		}
		if sev == "MODERATE" {
			sev = "MEDIUM"
		}
		fix := "升级依赖 " + pkg
		if v.Range != "" {
			fix += "（受影响范围 " + v.Range + "）"
		}
		switch t := v.FixAvailable.(type) {
		case bool:
			if t {
				fix += "；npm audit fix 可能可用"
			}
		case map[string]any:
			if ver, _ := t["version"].(string); ver != "" {
				fix += "；建议版本 " + ver
			}
		}
		osv := ""
		switch via := v.Via.(type) {
		case []any:
			for _, item := range via {
				if s, ok := item.(string); ok && osv == "" {
					osv = s
				}
				if obj, ok := item.(map[string]any); ok {
					if url, _ := obj["url"].(string); url != "" && osv == "" {
						osv = url
					}
					if title, _ := obj["title"].(string); title != "" && osv == "" {
						osv = title
					}
				}
			}
		}
		m.Findings = append(m.Findings, common.ScaFinding{
			Severity: sev,
			Package:  pkg,
			Module:   pkg,
			OSVID:    osv,
			FixHint:  fix,
		})
	}
	return m, nil
}

// parseNpmDependencyCount 兼容 npm audit metadata.dependencies 的 int / object 两种形态。
func parseNpmDependencyCount(raw json.RawMessage) int {
	raw = json.RawMessage(strings.TrimSpace(string(raw)))
	if len(raw) == 0 || string(raw) == "null" {
		return 0
	}
	var asInt int
	if err := json.Unmarshal(raw, &asInt); err == nil {
		return asInt
	}
	var asObj struct {
		Total int `json:"total"`
		Prod  int `json:"prod"`
		Dev   int `json:"dev"`
	}
	if err := json.Unmarshal(raw, &asObj); err != nil {
		return 0
	}
	if asObj.Total > 0 {
		return asObj.Total
	}
	return asObj.Prod + asObj.Dev
}

func findNpmAuditReport(workspace string) (string, error) {
	for _, p := range []string{
		filepath.Join(workspace, "npm-audit.json"),
		filepath.Join(workspace, "reports", "npm-audit.json"),
	} {
		if st, err := os.Stat(p); err == nil && !st.IsDir() {
			return p, nil
		}
	}
	return "", fmt.Errorf("npm-audit.json not found")
}

func runNpmAudit(workspace string) (string, error) {
	if err := ensureNpmInstall(workspace); err != nil {
		return "", fmt.Errorf("npm install: %w", err)
	}
	out := filepath.Join(os.TempDir(), "npm-audit.json")
	cmd := exec.Command("npm", "audit", "--json")
	cmd.Dir = workspace
	f, err := os.Create(out)
	if err != nil {
		return "", err
	}
	cmd.Stdout = f
	cmd.Stderr = os.Stderr
	_ = cmd.Run() // npm audit exits non-zero when vulns found
	f.Close()
	return out, nil
}

func (m scaMetrics) summary() string {
	return fmt.Sprintf("sca vulns=%d critical=%d high=%d medium=%d low=%d components=%d",
		m.Critical+m.High+m.Medium+m.Low, m.Critical, m.High, m.Medium, m.Low, m.ComponentCount)
}
func (m scaMetrics) extra() map[string]any {
	return map[string]any{"critical": m.Critical, "high": m.High, "medium": m.Medium, "low": m.Low, "component_count": m.ComponentCount}
}

var _ = strings.TrimSpace
