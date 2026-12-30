package main

// sbom_components — 把 SBOM 报告解析成通用 PluginEvidence 的第一个真实 Job 插件样板。
// Job 只回传组件事实；ShipDeck 核心不再读报告解析组件。

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/infraboard/shipdeck/plugins/artifact_evidence/common"
)

const (
	pluginName   = "shipdeck-sbom-components"
	pluginSchema = "devsecops/sbom_components@v1"
	pluginVersion = "0.1.0"
)

func main() {
	cfg := common.LoadReportConfigFromEnv()
	if err := cfg.ValidateBase(); err != nil {
		fatal(err)
	}
	path := strings.TrimSpace(cfg.ReportPath)
	if path == "" {
		fatal(fmt.Errorf("report_path is required: pass a CycloneDX / SPDX / sbom-data HTML report"))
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
	components, ok := parseSBOMComponents(string(raw))
	if !ok {
		fatal(fmt.Errorf("report has no parseable SBOM components"))
	}
	metrics := map[string]any{"component_count": len(components), "components": components}
	payload := cfg.BasePayload("plugin", "succeeded", fmt.Sprintf("SBOM components=%d", len(components)), map[string]any{
		"plugin_name": pluginName, "plugin_version": pluginVersion, "schema": pluginSchema, "plugin_metrics": metrics,
	})
	if cfg.IdempotencyKey == "" && cfg.PipelineTaskID != "" {
		payload.IdempotencyKey = cfg.PipelineTaskID + ":plugin:" + pluginName + ":" + pluginSchema
	}
	if err := common.PostEvidence(cfg, payload); err != nil {
		fatal(err)
	}
	out, _ := json.Marshal(map[string]any{"status": "succeeded", "kind": "plugin", "schema": pluginSchema, "component_count": len(components)})
	fmt.Println(string(out))
}

func fatal(err error) {
	fmt.Fprintf(os.Stderr, "[error] %v\n", err)
	os.Exit(1)
}
