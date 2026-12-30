package main

// plugin_sample — 通用 PluginEvidence Job 的最小样板。
// 它不跑扫描器：只证明外部 Job 可以按 manifest 声明上报 plugin 证据，核心不新增 Go 类型。

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/infraboard/shipdeck/plugins/artifact_evidence/common"
)

func main() {
	cfg := common.LoadReportConfigFromEnv()
	if err := cfg.ValidateBase(); err != nil {
		fatal(err)
	}
	name := envOr("plugin_name", "plugin_sample")
	schema := envOr("plugin_schema", "devsecops/plugin_sample@v1")
	version := envOr("plugin_version", "0.1.0")
	metrics, err := pluginMetrics(envOr("plugin_metrics", `{"items":0}`))
	if err != nil {
		fatal(err)
	}
	extra := map[string]any{
		"plugin_name":    name,
		"plugin_version": version,
		"schema":         schema,
		"plugin_metrics": metrics,
	}
	if ref := strings.TrimSpace(os.Getenv("findings_ref")); ref != "" {
		extra["findings_ref"] = ref
	}
	payload := cfg.BasePayload("plugin", "succeeded", "plugin sample: "+name, extra)
	if cfg.IdempotencyKey == "" && cfg.PipelineTaskID != "" {
		payload.IdempotencyKey = cfg.PipelineTaskID + ":plugin:" + name + ":" + schema
	}
	if err := common.PostEvidence(cfg, payload); err != nil {
		fatal(err)
	}
	out := map[string]string{"status": "succeeded", "kind": "plugin", "plugin_name": name, "schema": schema}
	raw, _ := json.Marshal(out)
	fmt.Println(string(raw))
}

func pluginMetrics(raw string) (map[string]any, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		raw = "{}"
	}
	var out map[string]any
	if err := json.Unmarshal([]byte(raw), &out); err != nil {
		return nil, fmt.Errorf("plugin_metrics must be a JSON object: %w", err)
	}
	if out == nil {
		out = map[string]any{}
	}
	return out, nil
}

func envOr(key, def string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return def
}

func fatal(err error) {
	fmt.Fprintf(os.Stderr, "[error] %v\n", err)
	os.Exit(1)
}
