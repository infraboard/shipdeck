package artifact

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
	"strings"
)

// FindingFingerprintVersion 标识指纹规则。规则变化时必须升版本，旧 baseline 不能直接匹配新指纹。
const FindingFingerprintVersion = "v1"

// Finding 是从 SAST / SCA 报告提取的归一化发现。
//
// 它不是门禁数字：原始计数仍由证据专有列提供；Finding 只用来按 fingerprint
// 判断一个发现是否被 baseline 接受。Code 仅用于计算 Fingerprint，不写入快照。
type Finding struct {
	Fingerprint        string        `json:"fingerprint"`
	FingerprintVersion string        `json:"fingerprint_version"`
	Kind               EVIDENCE_KIND `json:"kind"`
	Tool               string        `json:"tool,omitempty"`
	Severity           string        `json:"severity"`
	RuleId             string        `json:"rule_id,omitempty"`
	Title              string        `json:"title,omitempty"`
	File               string        `json:"file,omitempty"`
	Line               int           `json:"line,omitempty"`
	Column             int           `json:"column,omitempty"`
	Package            string        `json:"package,omitempty"`
	Module             string        `json:"module,omitempty"`
	Target             string        `json:"target,omitempty"`
	InstalledVersion   string        `json:"installed_version,omitempty"`
	FixedVersion       string        `json:"fixed_version,omitempty"`
	CveIds             []string      `json:"cve_ids,omitempty"`
	// Code 只在解析时用于指纹，不参与 JSON 持久化 / API 输出。
	Code string `json:"-"`
}

var sastFindingScriptRe = regexp.MustCompile(`(?is)<script[^>]*id=["']sast-findings-data["'][^>]*>([\s\S]*?)</script>`)
var scaFindingScriptRe = regexp.MustCompile(`(?is)<script[^>]*id=["']sca-findings-data["'][^>]*>([\s\S]*?)</script>`)
var imageScanFindingScriptRe = regexp.MustCompile(`(?is)<script[^>]*id=["']image-scan-data["'][^>]*>([\s\S]*?)</script>`)

// ParseSastFindingsPayload 从 SAST 报告正文读取结构化 JSON（HTML 内嵌锚点或纯 JSON）。
func ParseSastFindingsPayload(text string) (map[string]any, bool) {
	return parseFindingPayload(text, sastFindingScriptRe, "rule_fixes")
}

// ParseScaFindingsPayload 从 SCA 报告正文读取结构化 JSON（HTML 内嵌锚点或纯 JSON）。
func ParseScaFindingsPayload(text string) (map[string]any, bool) {
	return parseFindingPayload(text, scaFindingScriptRe, "module_fixes")
}

// ParseImageScanFindingsPayload 从镜像扫描报告正文读取结构化 JSON。
func ParseImageScanFindingsPayload(text string) (map[string]any, bool) {
	return parseFindingPayload(text, imageScanFindingScriptRe, "package_fixes")
}

func parseFindingPayload(text string, anchor *regexp.Regexp, extraKey string) (map[string]any, bool) {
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

// ParseFindingsReport 从报告正文解析出 Finding；ok=false 表示未找到结构化锚点或 JSON 非法。
func ParseFindingsReport(kind EVIDENCE_KIND, tool, text string) ([]Finding, bool) {
	switch kind {
	case EVIDENCE_SAST:
		obj, ok := ParseSastFindingsPayload(text)
		if !ok {
			return nil, false
		}
		return FindingsFromSastPayload(obj, tool), true
	case EVIDENCE_SCA:
		obj, ok := ParseScaFindingsPayload(text)
		if !ok {
			return nil, false
		}
		return FindingsFromScaPayload(obj, tool), true
	case EVIDENCE_IMAGE_SCAN:
		obj, ok := ParseImageScanFindingsPayload(text)
		if !ok {
			return nil, false
		}
		return FindingsFromImageScanPayload(obj, tool), true
	default:
		return nil, false
	}
}

func FindingsFromSastPayload(obj map[string]any, tool string) []Finding {
	out := make([]Finding, 0)
	for _, row := range findingRows(obj, "findings", "Findings") {
		rawFile := findingStr(row, "file", "File")
		code := findingStr(row, "code", "Code")
		ruleID := findingStr(row, "rule_id", "RuleID")
		out = append(out, Finding{
			Fingerprint:        SastFindingFingerprint(tool, ruleID, rawFile, code),
			FingerprintVersion: FindingFingerprintVersion,
			Kind:               EVIDENCE_SAST,
			Tool:               strings.TrimSpace(tool),
			Severity:           strings.ToUpper(findingStr(row, "severity", "Severity")),
			RuleId:             ruleID,
			Title:              findingStr(row, "title", "Title"),
			File:               rawFile,
			Line:               findingInt(row, "line", "Line"),
			Column:             findingInt(row, "column", "Column"),
			Code:               code,
		})
	}
	sortFindings(out)
	return out
}

func FindingsFromScaPayload(obj map[string]any, tool string) []Finding {
	out := make([]Finding, 0)
	for _, row := range findingRows(obj, "findings", "Findings") {
		osvID := findingStr(row, "osv_id", "OSVID")
		cveIDs := findingStrings(row, "cve_ids", "CVEIDs")
		module := findingStr(row, "module", "Module")
		pkg := findingStr(row, "package", "Package")
		installed := findingStr(row, "installed_version", "InstalledVersion")
		identity := osvID
		if identity == "" {
			ids := append([]string(nil), cveIDs...)
			for i := range ids {
				ids[i] = strings.ToUpper(strings.TrimSpace(ids[i]))
			}
			sort.Strings(ids)
			identity = strings.Join(ids, ",")
		}
		if identity == "" {
			identity = strings.TrimSpace(findingStr(row, "title", "Title"))
		}
		ruleID := osvID
		if ruleID == "" {
			ruleID = identity
		}
		out = append(out, Finding{
			Fingerprint:        ScaFindingFingerprint(tool, identity, module, pkg, installed),
			FingerprintVersion: FindingFingerprintVersion,
			Kind:               EVIDENCE_SCA,
			Tool:               strings.TrimSpace(tool),
			Severity:           strings.ToUpper(findingStr(row, "severity", "Severity")),
			RuleId:             ruleID,
			Title:              findingStr(row, "title", "Title"),
			File:               findingStr(row, "file", "File"),
			Line:               findingInt(row, "line", "Line"),
			Package:            pkg,
			Module:             module,
			InstalledVersion:   installed,
			FixedVersion:       findingStr(row, "fixed_version", "FixedVersion"),
			CveIds:             cveIDs,
		})
	}
	sortFindings(out)
	return out
}

func FindingsFromImageScanPayload(obj map[string]any, tool string) []Finding {
	out := make([]Finding, 0)
	for _, row := range findingRows(obj, "findings", "Findings") {
		vulnerabilityID := findingStr(row, "vulnerability_id", "VulnerabilityID")
		identity := vulnerabilityID
		if identity == "" {
			identity = strings.TrimSpace(findingStr(row, "title", "Title"))
		}
		pkg := findingStr(row, "pkg_name", "PkgName")
		installed := findingStr(row, "installed_version", "InstalledVersion")
		target := findingStr(row, "target", "Target")
		ruleID := vulnerabilityID
		if ruleID == "" {
			ruleID = identity
		}
		out = append(out, Finding{
			Fingerprint:        ImageScanFindingFingerprint(tool, identity, pkg, installed, target),
			FingerprintVersion: FindingFingerprintVersion,
			Kind:               EVIDENCE_IMAGE_SCAN,
			Tool:               strings.TrimSpace(tool),
			Severity:           strings.ToUpper(findingStr(row, "severity", "Severity")),
			RuleId:             ruleID,
			Title:              findingStr(row, "title", "Title"),
			Package:            pkg,
			Target:             target,
			InstalledVersion:   installed,
			FixedVersion:       findingStr(row, "fixed_version", "FixedVersion"),
		})
	}
	sortFindings(out)
	return out
}

func findingRows(obj map[string]any, keys ...string) []map[string]any {
	var raw []any
	for _, k := range keys {
		if v, ok := obj[k].([]any); ok {
			raw = v
			break
		}
	}
	out := make([]map[string]any, 0, len(raw))
	for _, row := range raw {
		if m, ok := row.(map[string]any); ok {
			out = append(out, m)
		}
	}
	return out
}

func findingStr(m map[string]any, keys ...string) string {
	for _, k := range keys {
		if v, ok := m[k]; ok && v != nil {
			return strings.TrimSpace(strings.TrimSpace(strings.ReplaceAll(toString(v), "\r", "")))
		}
	}
	return ""
}

func toString(v any) string {
	if s, ok := v.(string); ok {
		return s
	}
	return fmt.Sprint(v)
}

func findingInt(m map[string]any, keys ...string) int {
	for _, k := range keys {
		if v, ok := m[k]; ok && v != nil {
			if n, ok := v.(float64); ok {
				return int(n)
			}
			var n int
			_, _ = fmt.Sscanf(fmt.Sprint(v), "%d", &n)
			return n
		}
	}
	return 0
}

func findingStrings(m map[string]any, keys ...string) []string {
	for _, k := range keys {
		if v, ok := m[k]; ok && v != nil {
			out := make([]string, 0)
			switch t := v.(type) {
			case []any:
				for _, x := range t {
					if s := strings.TrimSpace(toString(x)); s != "" {
						out = append(out, s)
					}
				}
			case []string:
				out = append(out, t...)
			}
			return out
		}
	}
	return nil
}

func sortFindings(items []Finding) {
	sort.SliceStable(items, func(i, j int) bool {
		ri, rj := findingSeverityRank(items[i].Severity), findingSeverityRank(items[j].Severity)
		if ri != rj {
			return ri < rj
		}
		if items[i].Fingerprint != items[j].Fingerprint {
			return items[i].Fingerprint < items[j].Fingerprint
		}
		return items[i].Line < items[j].Line
	})
}

func findingSeverityRank(sev string) int {
	switch strings.ToUpper(strings.TrimSpace(sev)) {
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

// SastFindingFingerprint 使用 tool + rule_id + 归一化文件 + 归一化代码片段。
// 不包含 line / column，所以代码上下移动不会产生新 finding。
func SastFindingFingerprint(tool, ruleID, file, code string) string {
	return sha256Hex(strings.Join([]string{
		"sast/v1", strings.TrimSpace(tool), strings.TrimSpace(ruleID),
		normalizeFindingFile(file), normalizeFindingCode(code),
	}, "\x00"))
}

// ScaFindingFingerprint 使用 tool + 漏洞标识 + module + package + installed_version。
// 不包含报告中的 file / line。
func ScaFindingFingerprint(tool, identity, module, pkg, installedVersion string) string {
	return sha256Hex(strings.Join([]string{
		"sca/v1", strings.TrimSpace(tool), strings.TrimSpace(identity),
		strings.TrimSpace(module), strings.TrimSpace(pkg), strings.TrimSpace(installedVersion),
	}, "\x00"))
}

// ImageScanFindingFingerprint 使用镜像扫描工具 + 漏洞标识 + 包 + 安装版本 + target。
func ImageScanFindingFingerprint(tool, identity, pkg, installedVersion, target string) string {
	return sha256Hex(strings.Join([]string{
		"image_scan/v1", strings.TrimSpace(tool), strings.TrimSpace(identity),
		strings.TrimSpace(pkg), strings.TrimSpace(installedVersion), strings.TrimSpace(target),
	}, "\x00"))
}

func sha256Hex(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}

func normalizeFindingFile(file string) string {
	s := strings.TrimSpace(strings.ReplaceAll(file, "\\", "/"))
	for strings.HasPrefix(s, "./") {
		s = strings.TrimPrefix(s, "./")
	}
	return strings.TrimPrefix(s, "/")
}

func normalizeFindingCode(code string) string {
	s := strings.ReplaceAll(code, "\r\n", "\n")
	s = strings.ReplaceAll(s, "\r", "\n")
	return strings.Join(strings.Fields(s), " ")
}

// FindingsSchemaForKind 返回外部 finding normalizer Job 的插件 schema。
func FindingsSchemaForKind(kind EVIDENCE_KIND) string {
	switch kind {
	case EVIDENCE_SAST:
		return "devsecops/sast_findings@v1"
	case EVIDENCE_SCA:
		return "devsecops/sca_findings@v1"
	case EVIDENCE_IMAGE_SCAN:
		return "devsecops/image_scan_findings@v1"
	default:
		return ""
	}
}

// FindingsFromPluginMetrics 读取 finding normalizer Job 回传的结构化 findings，再在核心计算指纹。
// 插件提交归一化事实；fingerprint 规则仍由核心拥有，避免每个插件各自实现哈希口径。
func FindingsFromPluginMetrics(kind EVIDENCE_KIND, metrics map[string]any) ([]Finding, bool) {
	if metrics == nil {
		return nil, false
	}
	if _, ok := metrics["findings"]; !ok {
		return nil, false
	}
	tool, _ := metrics["tool"].(string)
	switch kind {
	case EVIDENCE_SAST:
		return FindingsFromSastPayload(metrics, tool), true
	case EVIDENCE_SCA:
		return FindingsFromScaPayload(metrics, tool), true
	case EVIDENCE_IMAGE_SCAN:
		return FindingsFromImageScanPayload(metrics, tool), true
	default:
		return nil, false
	}
}
