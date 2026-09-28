package deployunit

import "strings"

const (
	AccessBlockerNone           = ""
	AccessBlockerNotApplicable  = "not_applicable"
	AccessBlockerExposureOff    = "exposure_off"
	AccessBlockerGatewayMissing = "gateway_missing"
)

// AccessView 单元访问入口（Describe 水合，不落库）
type AccessView struct {
	URL               string `json:"url,omitempty"`
	Host              string `json:"host,omitempty"`
	Blocker           string `json:"blocker,omitempty"`
	GatewayFacilityID string `json:"gateway_facility_id,omitempty"`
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
			url += prefix
		}
		return AccessView{URL: url, Host: host}
	}
	if exp.Enabled {
		return AccessView{Blocker: AccessBlockerGatewayMissing}
	}
	return AccessView{Blocker: AccessBlockerExposureOff}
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
