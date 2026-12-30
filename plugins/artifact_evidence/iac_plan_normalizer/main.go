package main

// iac_plan_normalizer — 把 Trivy config（IaC）JSON 和 Terraform plan 归一化为通用 PluginEvidence。
// 它不把 IaC 解析塞进 ShipDeck 核心：核心只消费 schema + metrics，门禁阈值仍由核心规则决定。

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/infraboard/shipdeck/plugins/artifact_evidence/common"
)

const (
	pluginName    = "shipdeck-iac-normalizer"
	pluginVersion = "0.1.0"
	pluginSchema  = "devsecops/iac_plan@v1"
)

type trivyReport struct {
	Results []struct {
		Target           string `json:"Target"`
		Misconfigurations []struct {
			Severity string `json:"Severity"`
		} `json:"Misconfigurations"`
	} `json:"Results"`
}

func main() {
	cfg := common.LoadReportConfigFromEnv()
	if err := cfg.ValidateBase(); err != nil {
		fatal(err)
	}
	reportPath := strings.TrimSpace(cfg.ReportPath)
	if reportPath == "" {
		fatal(fmt.Errorf("report_path is required (Trivy config JSON)"))
	}
	raw, err := os.ReadFile(reportPath)
	if err != nil {
		fatal(err)
	}
	counts, target, err := parseTrivyConfig(raw)
	if err != nil {
		fatal(err)
	}
	planDigest := ""
	planChanges := 0
	if p := strings.TrimSpace(os.Getenv("plan_path")); p != "" {
		planDigest, planChanges, err = planDigestAndChanges(p)
		if err != nil {
			fatal(err)
		}
	}
	metrics := map[string]any{
		"critical": counts["CRITICAL"], "high": counts["HIGH"], "medium": counts["MEDIUM"], "low": counts["LOW"],
		"findings_count": counts["CRITICAL"] + counts["HIGH"] + counts["MEDIUM"] + counts["LOW"],
		"plan_digest": planDigest, "plan_changes": planChanges, "target": target,
	}
	payload := cfg.BasePayload("plugin", "succeeded", fmt.Sprintf("IaC findings=%v", metrics["findings_count"]), map[string]any{
		"plugin_name": pluginName, "plugin_version": pluginVersion, "schema": pluginSchema, "plugin_metrics": metrics,
	})
	if cfg.IdempotencyKey == "" && cfg.PipelineTaskID != "" {
		payload.IdempotencyKey = cfg.PipelineTaskID + ":plugin:" + pluginName + ":" + pluginSchema
	}
	if err := common.PostEvidence(cfg, payload); err != nil {
		fatal(err)
	}
	out, _ := json.Marshal(map[string]any{"status": "succeeded", "kind": "plugin", "schema": pluginSchema, "findings_count": metrics["findings_count"]})
	fmt.Println(string(out))
}

func parseTrivyConfig(raw []byte) (map[string]int, string, error) {
	var rep trivyReport
	if err := json.Unmarshal(raw, &rep); err != nil {
		return nil, "", fmt.Errorf("trivy config JSON: %w", err)
	}
	counts := map[string]int{"CRITICAL": 0, "HIGH": 0, "MEDIUM": 0, "LOW": 0}
	targets := make([]string, 0)
	for _, r := range rep.Results {
		if strings.TrimSpace(r.Target) != "" {
			targets = append(targets, strings.TrimSpace(r.Target))
		}
		for _, m := range r.Misconfigurations {
			s := strings.ToUpper(strings.TrimSpace(m.Severity))
			if _, ok := counts[s]; ok {
				counts[s]++
			}
		}
	}
	if len(rep.Results) == 0 {
		return nil, "", fmt.Errorf("trivy config report has no Results; refusing to emit empty/zero evidence")
	}
	return counts, strings.Join(targets, ","), nil
}

func planDigestAndChanges(path string) (string, int, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", 0, err
	}
	defer f.Close()
	h := sha256.New()
	raw, err := io.ReadAll(io.LimitReader(f, 64<<20))
	if err != nil {
		return "", 0, err
	}
	_, _ = h.Write(raw)
	var plan struct {
		ResourceChanges []json.RawMessage `json:"resource_changes"`
	}
	if err := json.Unmarshal(raw, &plan); err != nil {
		return "", 0, fmt.Errorf("terraform plan JSON: %w", err)
	}
	return "sha256:" + hex.EncodeToString(h.Sum(nil)), len(plan.ResourceChanges), nil
}

func fatal(err error) {
	fmt.Fprintf(os.Stderr, "[error] %v\n", err)
	os.Exit(1)
}
