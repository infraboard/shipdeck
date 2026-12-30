package assistant

import (
	"encoding/json"
	"regexp"
	"strings"
)

var sastFindingsScriptRe = regexp.MustCompile(`(?is)<script[^>]*id=["']sast-findings-data["'][^>]*>([\s\S]*?)</script>`)
var scaFindingsScriptRe = regexp.MustCompile(`(?is)<script[^>]*id=["']sca-findings-data["'][^>]*>([\s\S]*?)</script>`)
var imageScanScriptRe = regexp.MustCompile(`(?is)<script[^>]*id=["']image-scan-data["'][^>]*>([\s\S]*?)</script>`)

func parseAssistantReportPayload(text string, anchor *regexp.Regexp, extraKey string) (map[string]any, bool) {
	if m := anchor.FindStringSubmatch(text); len(m) > 1 {
		var obj map[string]any
		if json.Unmarshal([]byte(strings.TrimSpace(m[1])), &obj) == nil && obj != nil {
			return obj, true
		}
	}
	var obj map[string]any
	if json.Unmarshal([]byte(strings.TrimSpace(text)), &obj) == nil && obj != nil {
		if _, ok := obj["findings"]; ok || obj["Findings"] != nil || obj[extraKey] != nil {
			return obj, true
		}
	}
	return nil, false
}

func parseSastFindingsPayload(text string) (map[string]any, bool) {
	return parseAssistantReportPayload(text, sastFindingsScriptRe, "rule_fixes")
}

func parseScaFindingsPayload(text string) (map[string]any, bool) {
	return parseAssistantReportPayload(text, scaFindingsScriptRe, "module_fixes")
}

func parseImageScanPayload(text string) (map[string]any, bool) {
	return parseAssistantReportPayload(text, imageScanScriptRe, "package_fixes")
}
