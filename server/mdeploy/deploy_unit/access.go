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
	// EntryUnreachable 非空时，URL 是**环境内地址**（集群内 DNS / ClusterIP）⇒ 平台进程与用户
	// 浏览器都解析不了它 ✗ ⇒ UI **不得**把它渲染成可点击的入口 ✗（见 §10.0 / A43 ✓）。
	//
	// 为什么只标记、不清空 URL ✓：URL 还要供路由推导与经 agent 的连通测试用 ✓
	//（那是**通道** ✓，与**对外入口**是两件事 ✗）；"打不开"这件事由 UI 说出来 ✓。
	EntryUnreachable string `json:"entry_unreachable,omitempty"`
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

// ComposeEntry 一次算出**展示入口**与**可达性判据入口**——两者必须分开 ✓。
//
// 为什么不能只留一个 ✗（2026-10-08 真实踩到 ✓，A43 / A52 ✓）：
//
//	· 展示入口为了"按 Host 路由"会把主机换成 `Exposure.Hosts[0]` ✓（业务 Host ✓，
//	  见 `RewriteAccessURLHost` ✓）—— 那是**用户/浏览器要带的 Host** ✓，不是"连到哪台网关" ✓；
//	· 而**可达性**（平台与浏览器到不到得了 ✓）只由**地址来源**回答 ✓：
//	  显式 `ExternalURL` 或环境网关的 `dataplane_url` ✓。
//
// 把判据作用在改写之后的展示串上就同时出了两处错 ✗（同一网关、同一数据面，三张卡口径不一 ✗）：
//
//	· `demo-worker-prod.local`（**两段** ⇒ 长得像 `<svc>.<ns>` ✓）⇒ 误判成"环境内 DNS" ✗；
//	· `pre.demo-worker-prod.local`（**三段** ✓）⇒ 漏判 ✗（它同样打不开 ✗）。
//
// ⇒ 判据与被判对象**同源** ✓：判 `judgeURL`（地址来源 ✓），不判换过 host 的展示串 ✗。
// `RewriteAccessURLHost` 本身没错 ✗ —— 它错在**顺手成了判据的输入** ✗。
//
// rewriteHost=false（灰度槽 ✓）时展示串保持数据面地址 ✓：灰度入口 = 共享入口 + 灰度头 ✓，
// 用槽自己（常是从预发克隆来的）域名会把人指向一条**没有对应路由**的地址 ✗。
func ComposeEntry(exp ExposureSpec, dataplaneURL string, serving, rewriteHost bool) (display AccessView, judgeURL string) {
	display = ComposeAccess(exp, dataplaneURL, serving)
	judgeURL = display.URL
	if rewriteHost {
		if host := strings.TrimSpace(display.Host); host != "" && judgeURL != "" {
			display.URL = RewriteAccessURLHost(judgeURL, host)
		}
	}
	return display, judgeURL
}

// ComposeCheckURL 经网关的连通测试**要打哪个地址** —— **唯一入口** ✓（一处实现 ✓）。
//
// ⚠️ `judgeURL` 必须是**地址来源**（`ComposeEntry` 返回的 `judgeURL` ✓），
// **不是**展示串 ✗（2026-10-08 真实踩到 ✓，A52 ✓）：
//
//	· 展示串的 host 是**业务 Host**（`Exposure.Hosts[0]` ✓）—— 它只回答"**发什么 `Host`**" ✓，
//	  不回答"**连到哪台网关**" ✗；把它当 origin 就会变成"先解析业务域名、再连" ✗
//	  ⇒ `http://pre.demo-worker-prod.local:29080/version` 在本机**根本不解析** ✗
//	  ⇒ 联通测试误报"**网关入口不可达**" ✗ —— 而网关完全正常 ✓（实测：换成数据面 origin 后
//	  同一条请求立刻拿到 APISIX 的真实响应 ✓）。这正是用户上报的那句话 ✓，A43/A52 同一根因 ✓。
//	· `checkHost` 只用于决定"根路由要不要回落打 `/`" ✓（见 `SelectGatewayCheckWithHost` ✓），
//	  `Host` 头由调用方按 `GatewayCheckHost` 单独带上 ✓（见 `GatewayCheckCall.Host` ✓）。
func ComposeCheckURL(judgeURL, routeURI, probePath, checkHost string) string {
	target, _ := SelectGatewayCheckWithHost(judgeURL, routeURI, probePath, checkHost)
	if target == "" {
		return ""
	}
	return CallableGatewayURL(target)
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
