package main

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

type sbomMetrics struct {
	Format         string
	ComponentCount int
}

func parseSbomJSON(r io.Reader, hintFormat string) (sbomMetrics, error) {
	raw, err := io.ReadAll(r)
	if err != nil {
		return sbomMetrics{}, err
	}
	hint := strings.ToLower(strings.TrimSpace(hintFormat))

	// CycloneDX
	var cdx struct {
		BOMFormat    string `json:"bomFormat"`
		SpecVersion  string `json:"specVersion"`
		Components   []any  `json:"components"`
		Metadata     any    `json:"metadata"`
	}
	if err := json.Unmarshal(raw, &cdx); err == nil && (strings.EqualFold(cdx.BOMFormat, "CycloneDX") || len(cdx.Components) > 0 && cdx.SpecVersion != "") {
		return sbomMetrics{Format: "cyclonedx", ComponentCount: len(cdx.Components)}, nil
	}

	// SPDX
	var spdx struct {
		SPDXVersion string `json:"spdxVersion"`
		Packages    []any  `json:"packages"`
	}
	if err := json.Unmarshal(raw, &spdx); err == nil && (spdx.SPDXVersion != "" || len(spdx.Packages) > 0) {
		return sbomMetrics{Format: "spdx", ComponentCount: len(spdx.Packages)}, nil
	}

	if hint == "cyclonedx" || hint == "spdx" {
		return sbomMetrics{}, fmt.Errorf("unable to parse as %s", hint)
	}
	return sbomMetrics{}, fmt.Errorf("unrecognized SBOM JSON (expect CycloneDX or SPDX)")
}

func (m sbomMetrics) summary() string {
	return fmt.Sprintf("%s components=%d", m.Format, m.ComponentCount)
}

func (m sbomMetrics) extra() map[string]any {
	return map[string]any{
		"format":          m.Format,
		"component_count": m.ComponentCount,
	}
}
