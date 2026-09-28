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

type pipVuln struct {
	ID      string `json:"id"`
	Aliases []string `json:"aliases"`
	FixVersions []string `json:"fix_versions"`
}

func parsePipAuditJSON(r io.Reader) (scaMetrics, error) {
	raw, err := io.ReadAll(r)
	if err != nil {
		return scaMetrics{}, err
	}
	trimmed := strings.TrimSpace(string(raw))
	// pip-audit >=2 object form
	var obj struct {
		Dependencies []struct {
			Name    string    `json:"name"`
			Version string    `json:"version"`
			Vulns   []pipVuln `json:"vulns"`
		} `json:"dependencies"`
	}
	if err := json.Unmarshal(raw, &obj); err == nil && (len(obj.Dependencies) > 0 || strings.Contains(trimmed, `"dependencies"`)) {
		comps := map[string]struct{}{}
		var m scaMetrics
		for _, d := range obj.Dependencies {
			if d.Name != "" {
				comps[d.Name] = struct{}{}
			}
			for _, v := range d.Vulns {
				m.Medium++
				m.Findings = append(m.Findings, pipFinding(d.Name, d.Version, v))
			}
		}
		m.ComponentCount = len(comps)
		return m, nil
	}
	// array form: [{name,version,vulns:[{id,...}]}]
	var arr []struct {
		Name    string    `json:"name"`
		Version string    `json:"version"`
		Vulns   []pipVuln `json:"vulns"`
	}
	if err := json.Unmarshal(raw, &arr); err != nil {
		return scaMetrics{}, fmt.Errorf("pip-audit json: %w", err)
	}
	comps := map[string]struct{}{}
	var m scaMetrics
	for _, d := range arr {
		if d.Name != "" {
			comps[d.Name] = struct{}{}
		}
		for _, v := range d.Vulns {
			m.Medium++
			m.Findings = append(m.Findings, pipFinding(d.Name, d.Version, v))
		}
	}
	m.ComponentCount = len(comps)
	return m, nil
}

func pipFinding(name, version string, v pipVuln) common.ScaFinding {
	fixed := ""
	if len(v.FixVersions) > 0 {
		fixed = v.FixVersions[0]
	}
	hint := "升级 " + name
	if fixed != "" {
		hint += " 到 " + fixed
	}
	osv := strings.TrimSpace(v.ID)
	if osv == "" && len(v.Aliases) > 0 {
		osv = v.Aliases[0]
	}
	return common.ScaFinding{
		Severity:         "MEDIUM",
		Package:          name,
		Module:           name,
		InstalledVersion: version,
		FixedVersion:     fixed,
		OSVID:            osv,
		FixHint:          hint,
	}
}

func findPipAuditReport(workspace string) (string, error) {
	for _, p := range []string{
		filepath.Join(workspace, "pip-audit.json"),
		filepath.Join(workspace, "reports", "pip-audit.json"),
	} {
		if st, err := os.Stat(p); err == nil && !st.IsDir() {
			return p, nil
		}
	}
	return "", fmt.Errorf("pip-audit.json not found")
}

func runPipAudit(workspace string) (string, error) {
	out := filepath.Join(os.TempDir(), "pip-audit.json")
	cmd := exec.Command("pip-audit", "-f", "json", "-o", out)
	cmd.Dir = workspace
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	_ = cmd.Run()
	if _, err := os.Stat(out); err != nil {
		// older pip-audit prints to stdout
		cmd2 := exec.Command("pip-audit", "-f", "json")
		cmd2.Dir = workspace
		f, err := os.Create(out)
		if err != nil {
			return "", err
		}
		cmd2.Stdout = f
		cmd2.Stderr = os.Stderr
		_ = cmd2.Run()
		f.Close()
	}
	return out, nil
}

func (m scaMetrics) summary() string {
	return fmt.Sprintf("sca vulns=%d critical=%d high=%d medium=%d low=%d components=%d",
		m.Critical+m.High+m.Medium+m.Low, m.Critical, m.High, m.Medium, m.Low, m.ComponentCount)
}
func (m scaMetrics) extra() map[string]any {
	return map[string]any{"critical": m.Critical, "high": m.High, "medium": m.Medium, "low": m.Low, "component_count": m.ComponentCount}
}
