package deployunit

import (
	"net/url"
	"strings"
)

const DefaultProbePath = "/healthz"

const (
	ProbeSourceDefault = "default"
	ProbeSourceService = "service"
	ProbeSourceUnit    = "unit"
)

// ProbeResolution 探测路径。给人打开的业务 URL 不在这里。
// 优先级：本单元已开启的探针路径 > 服务健康检查 > 默认 /healthz。
// GatewayCheck 仅在前两档成立时为 true，避免默认路径把未实现该接口的节点摘掉。
type ProbeResolution struct {
	Path         string
	Source       string
	AbsoluteURL  string
	GatewayCheck bool
}

// ResolveProbePath 解析探测路径。空串、带空白的自由文本忽略，继续向下回落。
func ResolveProbePath(unitPath, servicePath string) ProbeResolution {
	if path, abs := normalizeProbe(unitPath); path != "" || abs != "" {
		return ProbeResolution{Path: path, Source: ProbeSourceUnit, AbsoluteURL: abs, GatewayCheck: true}
	}
	if path, abs := normalizeProbe(servicePath); path != "" || abs != "" {
		return ProbeResolution{Path: path, Source: ProbeSourceService, AbsoluteURL: abs, GatewayCheck: true}
	}
	return ProbeResolution{Path: DefaultProbePath, Source: ProbeSourceDefault}
}

// UnitExplicitProbePath 本单元显式打开的 HTTP 探测路径。未开启探针时返回空，不把表单占位当配置。
func UnitExplicitProbePath(unit *DeployUnit) string {
	if unit == nil {
		return ""
	}
	ks := unit.WorkloadSpec.KindSpec
	if probes, ok := ks["probes"].(map[string]any); ok {
		if p := enabledProbePath(probes, "readiness"); p != "" {
			return p
		}
		if p := enabledProbePath(probes, "liveness"); p != "" {
			return p
		}
	}
	if hc, ok := ks["healthcheck"].(map[string]any); ok {
		if !strings.EqualFold(strings.TrimSpace(stringFromAny(hc["type"])), "http") {
			return ""
		}
		return strings.TrimSpace(stringFromAny(hc["path"]))
	}
	return ""
}

func enabledProbePath(probes map[string]any, key string) string {
	sub, ok := probes[key].(map[string]any)
	if !ok {
		return ""
	}
	on, _ := sub["enabled"].(bool)
	if !on {
		return ""
	}
	return strings.TrimSpace(stringFromAny(sub["path"]))
}

// AttachProbe 把解析结果写进访问视图。
// ProbeURL 只在探测路径落在业务入口的同一路径下时给出，避免 /routes 的服务被链到另一条 /healthz 路由。
func AttachProbe(acc *AccessView, probe ProbeResolution) {
	if acc == nil {
		return
	}
	acc.ProbePath = probe.Path
	acc.ProbeSource = probe.Source
	acc.ProbeEnforced = probe.GatewayCheck
	if probe.AbsoluteURL != "" {
		acc.ProbeURL = probe.AbsoluteURL
		return
	}
	if acc.Blocker == AccessBlockerNotApplicable || strings.TrimSpace(acc.URL) == "" || probe.Path == "" {
		return
	}
	acc.ProbeURL = probeVisibleURL(acc.URL, probe.Path)
}

func normalizeProbe(raw string) (path, absolute string) {
	raw = strings.TrimSpace(raw)
	if raw == "" || strings.ContainsAny(raw, " \t\r\n") {
		return "", ""
	}
	lower := strings.ToLower(raw)
	if strings.HasPrefix(lower, "http://") || strings.HasPrefix(lower, "https://") {
		u, err := url.Parse(raw)
		if err != nil || u.Scheme == "" || u.Host == "" {
			return "", ""
		}
		p := u.Path
		if p == "" {
			p = "/"
		}
		return p, raw
	}
	if strings.ContainsAny(raw, "?#") {
		return "", ""
	}
	if !strings.HasPrefix(raw, "/") {
		raw = "/" + raw
	}
	return raw, ""
}

func probeVisibleURL(accessURL, probePath string) string {
	raw := strings.TrimSpace(accessURL)
	if raw == "" {
		return ""
	}
	if !strings.Contains(raw, "://") {
		raw = "http://" + raw
	}
	u, err := url.Parse(raw)
	if err != nil || u.Scheme == "" || u.Host == "" {
		return ""
	}
	ap := u.Path
	if ap == "" || ap == "/" || ap == probePath || strings.HasPrefix(probePath, strings.TrimRight(ap, "/")+"/") {
		u.Path = probePath
		u.RawQuery = ""
		u.Fragment = ""
		return u.String()
	}
	return ""
}
