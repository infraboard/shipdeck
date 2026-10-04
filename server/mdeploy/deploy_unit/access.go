package deployunit

import (
	"net"
	"net/url"
	"strings"
)

const (
	AccessBlockerNone           = ""
	AccessBlockerNotApplicable  = "not_applicable"
	AccessBlockerExposureOff    = "exposure_off"
	AccessBlockerGatewayMissing = "gateway_missing"
	AccessBlockerBackendMissing = "backend_missing"
)

// AccessView 单元访问入口（Describe / 列表水合，不落库）。
// URL 是给人打开的业务入口。ProbePath 是打到节点上的探测路径。
// GatewayCheckURL 是经网关连通测试的默认入口（平台约定 /<service>/version）。
type AccessView struct {
	URL               string `json:"url,omitempty"`
	Host              string `json:"host,omitempty"`
	Blocker           string `json:"blocker,omitempty"`
	GatewayFacilityID string `json:"gateway_facility_id,omitempty"`
	ProbePath         string `json:"probe_path,omitempty"`
	ProbeURL          string `json:"probe_url,omitempty"`
	ProbeSource       string `json:"probe_source,omitempty"`
	// ProbeEnforced 为 true 时，网关主动检查与已开启的工作负载探针使用 ProbePath。
	// 默认路径只展示，不把没有该接口的节点摘出流量。
	ProbeEnforced bool `json:"probe_enforced,omitempty"`
	// GatewayCheckURL 连通测试默认打这里：前缀路由用 /<service>/version，根路由用 /version。
	GatewayCheckURL string `json:"gateway_check_url,omitempty"`
	// CheckBlocked 入口可展示，但入口测试不可用时的原因（例如预发还没有 upstream）。
	CheckBlocked string `json:"check_blocked,omitempty"`
}

// ComposeAccess 拼访问地址。serving=false（无南北向）→ not_applicable。
func ComposeAccess(exp ExposureSpec, dataplaneURL string, serving bool) AccessView {
	if !serving {
		return AccessView{Blocker: AccessBlockerNotApplicable}
	}
	ext := strings.TrimSpace(exp.ExternalURL)
	if ext != "" {
		return AccessView{URL: ext}
	}
	dp := strings.TrimSpace(dataplaneURL)
	prefix := strings.TrimSpace(exp.PathPrefix)
	host := ""
	if len(exp.Hosts) > 0 {
		host = strings.TrimSpace(exp.Hosts[0])
	}
	if dp != "" {
		url := strings.TrimRight(dp, "/")
		if prefix != "" {
			if !strings.HasPrefix(prefix, "/") {
				prefix = "/" + prefix
			}
			prefix = strings.TrimSuffix(prefix, "*")
			if prefix == "" || prefix == "/" {
				url += "/"
			} else {
				url += prefix
			}
		}
		return AccessView{URL: url, Host: host}
	}
	if exp.Enabled {
		return AccessView{Blocker: AccessBlockerGatewayMissing}
	}
	return AccessView{Blocker: AccessBlockerExposureOff}
}

// RewriteAccessURLHost 把展示 URL 的主机改成 Exposure Host，保留数据面端口。
func RewriteAccessURLHost(raw, host string) string {
	host = strings.TrimSpace(host)
	raw = strings.TrimSpace(raw)
	if host == "" || raw == "" {
		return raw
	}
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return raw
	}
	port := ""
	if _, p, err := net.SplitHostPort(u.Host); err == nil {
		port = p
	}
	if port != "" {
		u.Host = net.JoinHostPort(host, port)
	} else {
		u.Host = host
	}
	return u.String()
}

// LooksLikeServing 有 Exposure 声明或切流绑定时视为对外服务。
func LooksLikeServing(exp ExposureSpec, tb *TrafficBinding) bool {
	if exp.Enabled || strings.TrimSpace(exp.ExternalURL) != "" || strings.TrimSpace(exp.PathPrefix) != "" || len(exp.Hosts) > 0 || len(exp.Ports) > 0 {
		return true
	}
	if tb != nil && tb.Provider != "" && tb.Provider != TRAFFIC_PROVIDER_MANUAL {
		return true
	}
	return false
}
