package main

// finding_normalizer — 从 SAST / SCA / image_scan 报告提取结构化 findings，作为 PluginEvidence 上报。
// 核心不再读这些报告来算 baseline；fingerprint 仍由核心计算。

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"regexp"
	"strings"

	"github.com/infraboard/shipdeck/plugins/artifact_evidence/common"
)

const (
	pluginName    = "shipdeck-findings"
	pluginVersion = "0.1.0"
)

func main() {
	cfg := common.LoadReportConfigFromEnv()
	if err := cfg.ValidateBase(); err != nil {
		fatal(err)
	}
	kind := strings.ToLower(strings.TrimSpace(os.Getenv("finding_kind")))
	schema, anchor, ok := schemaForKind(kind)
	if !ok {
		fatal(fmt.Errorf("finding_kind must be sast|sca|image_scan"))
	}
	path := strings.TrimSpace(cfg.ReportPath)
	if path == "" {
		fatal(fmt.Errorf("report_path is required"))
	}
	f, err := os.Open(path)
	if err != nil {
		fatal(err)
	}
	defer f.Close()
	raw, err := io.ReadAll(io.LimitReader(f, 12<<20))
	if err != nil {
		fatal(err)
	}
	findings, tool, ok := extractFindings(kind, anchor, string(raw))
	if !ok {
		fatal(fmt.Errorf("report has no parseable %s findings data", kind))
	}
	if tool == "" {
		tool = cfg.Tool
	}
	metrics := map[string]any{
		"finding_kind": kind,
		"tool":         tool,
		"findings":     findings,
		"findings_count": len(findings),
	}
	payload := cfg.BasePayload("plugin", "succeeded", fmt.Sprintf("%s findings=%d", kind, len(findings)), map[string]any{
		"plugin_name": pluginName, "plugin_version": pluginVersion, "schema": schema, "plugin_metrics": metrics,
	})
	if cfg.IdempotencyKey == "" && cfg.PipelineTaskID != "" {
		payload.IdempotencyKey = cfg.PipelineTaskID + ":plugin:" + pluginName + ":" + schema
	}
	if err := common.PostEvidence(cfg, payload); err != nil {
		fatal(err)
	}
	out, _ := json.Marshal(map[string]any{"status": "succeeded", "kind": "plugin", "schema": schema, "findings_count": len(findings)})
	fmt.Println(string(out))
}

func schemaForKind(kind string) (schema, anchor string, ok bool) {
	switch kind {
	case "sast":
		return "devsecops/sast_findings@v1", "sast-findings-data", true
	case "sca":
		return "devsecops/sca_findings@v1", "sca-findings-data", true
	case "image_scan":
		return "devsecops/image_scan_findings@v1", "image-scan-data", true
	default:
		return "", "", false
	}
}

func extractFindings(kind, anchor, text string) ([]any, string, bool) {
	re := regexp.MustCompile(`(?is)<script[^>]*id=["']` + regexp.QuoteMeta(anchor) + `["'][^>]*>([\s\S]*?)</script>`)
	body := strings.TrimSpace(text)
	if m := re.FindStringSubmatch(text); len(m) > 1 {
		body = strings.TrimSpace(m[1])
	}
	var obj map[string]any
	if err := json.Unmarshal([]byte(body), &obj); err != nil || obj == nil {
		return nil, "", false
	}
	raw, ok := obj["findings"].([]any)
	if !ok {
		raw, ok = obj["Findings"].([]any)
	}
	if !ok {
		return nil, "", false
	}
	tool, _ := obj["tool"].(string)
	if tool == "" {
		tool, _ = obj["Tool"].(string)
	}
	return raw, tool, true
}

func fatal(err error) {
	fmt.Fprintf(os.Stderr, "[error] %v\n", err)
	os.Exit(1)
}
