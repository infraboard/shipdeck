package deployunit

import (
	"net"
	"regexp"
	"strings"

	"github.com/infraboard/mcube/v2/exception"
)

// ReservedPreReleasePathPrefix 历史平台路径前缀。正式禁止占用；预发不再用它做默认隔离。
const ReservedPreReleasePathPrefix = "/_pre/"

var serviceSlugRe = regexp.MustCompile(`[^a-z0-9]+`)

// ServiceSlug 服务名 / 单元名的 URL 安全片段：小写、数字、连字符。
func ServiceSlug(name string) string {
	s := strings.ToLower(strings.TrimSpace(name))
	if s == "" {
		return "service"
	}
	s = serviceSlugRe.ReplaceAllString(s, "-")
	s = strings.Trim(s, "-")
	if s == "" {
		return "service"
	}
	return s
}

// IsReservedPreReleasePath 是否占用已废止的默认前缀 /_pre/。
func IsReservedPreReleasePath(path string) bool {
	p := strings.ToLower(strings.TrimSpace(path))
	if p == "" {
		return false
	}
	if !strings.HasPrefix(p, "/") {
		p = "/" + p
	}
	if p == "/_pre" || p == "/_pre/" || p == "/_pre*" {
		return true
	}
	return strings.HasPrefix(p, ReservedPreReleasePathPrefix)
}

// PreReleaseNeedsNodePort 只有**网关在集群外**时，预发 Service 才必须是 NodePort；
// 网关在集群内 ⇒ 用 ClusterIP + Service DNS 即可 ✓（判据由 `gatewayInCluster` 统一给出 ✓）。
func PreReleaseNeedsNodePort(servingBackend string, gatewayInCluster bool) bool {
	if gatewayInCluster {
		return false
	}
	return backendHostLooksOffCluster(servingBackend)
}

func backendHostLooksOffCluster(ref string) bool {
	host := strings.ToLower(strings.TrimSpace(ref))
	if host == "" {
		return false
	}
	if i := strings.LastIndex(host, ":"); i > 0 {
		host = host[:i]
	}
	host = strings.Trim(host, "[]")
	switch host {
	case "127.0.0.1", "localhost", "host.docker.internal", "::1", "0.0.0.0":
		return true
	default:
		return false
	}
}

// expectedExposureType 由**网关位置**决定的暴露方式（唯一判据 ✓）。
//
// 网关在集群内 ⇒ ClusterIP + Service DNS ✓；网关在集群外 ⇒ NodePort ✓
// （`gatewayInCluster` 由 `clusterproxy.GatewayInCluster` 按设施 Admin 地址形态判定 ✓）。
func expectedExposureType(gatewayInCluster bool) EXPOSURE_TYPE {
	if gatewayInCluster {
		return EXPOSURE_CLUSTER_IP
	}
	return EXPOSURE_NODE_PORT
}

func preReleaseExposureType(serving *DeployUnit, gatewayInCluster bool) EXPOSURE_TYPE {
	if gatewayInCluster {
		return EXPOSURE_CLUSTER_IP
	}
	if serving == nil {
		return EXPOSURE_CLUSTER_IP
	}
	switch serving.Exposure.Type {
	case EXPOSURE_NODE_PORT, EXPOSURE_LOAD_BALANCER:
		return serving.Exposure.Type
	}
	if serving.TrafficBinding != nil && backendHostLooksOffCluster(serving.TrafficBinding.BackendRef) {
		return EXPOSURE_NODE_PORT
	}
	return EXPOSURE_CLUSTER_IP
}

func copyPreReleasePorts(src []ExposurePort) []ExposurePort {
	if len(src) == 0 {
		return nil
	}
	out := make([]ExposurePort, len(src))
	copy(out, src)
	for i := range out {
		out[i].NodePort = 0
	}
	return out
}

func firstServingHost(serving *DeployUnit) string {
	if serving == nil {
		return ""
	}
	for _, h := range serving.Exposure.Hosts {
		h = strings.TrimSpace(h)
		if h == "" {
			continue
		}
		if host, _, err := net.SplitHostPort(h); err == nil {
			h = host
		}
		return strings.ToLower(h)
	}
	return ""
}

func servingSlug(serving *DeployUnit, fallback string) string {
	if serving != nil {
		if n := strings.TrimSpace(serving.Name); n != "" {
			return n
		}
		if n := strings.TrimSpace(serving.ServiceId); n != "" {
			return n
		}
	}
	return fallback
}

// PreReleaseHost 预发 Host：pre. + 正式第一个 Host；已是 pre. 不再叠；正式未填则 pre.{slug}.local。
func PreReleaseHost(servingHost, slug string) string {
	h := strings.ToLower(strings.TrimSpace(servingHost))
	if h != "" {
		if host, _, err := net.SplitHostPort(h); err == nil {
			h = strings.ToLower(host)
		}
	}
	if h == "" {
		return "pre." + ServiceSlug(slug) + ".local"
	}
	if strings.HasPrefix(h, "pre.") {
		return h
	}
	return "pre." + h
}

// CopyServingPathPrefix 预发 uri 与正式相同；空或根路径 / 视为 /*。
func CopyServingPathPrefix(serving *DeployUnit) string {
	if serving == nil {
		return "/*"
	}
	return PublishedRouteURI(serving.Exposure, "")
}

// applyPreReleaseExposure Host 隔离：路径抄正式，Host 为 pre. 前缀。
func applyPreReleaseExposure(spec *CreateDeployUnitSpec, serving *DeployUnit, gatewayInCluster bool) {
	if spec == nil {
		return
	}
	ports := spec.Exposure.Ports
	if serving != nil && len(serving.Exposure.Ports) > 0 {
		ports = serving.Exposure.Ports
	}
	spec.Exposure.Enabled = true
	spec.Exposure.Type = preReleaseExposureType(serving, gatewayInCluster)
	spec.Exposure.Ports = copyPreReleasePorts(ports)
	spec.Exposure.PathPrefix = CopyServingPathPrefix(serving)
	spec.Exposure.Hosts = []string{PreReleaseHost(firstServingHost(serving), servingSlug(serving, spec.Name))}
	spec.Exposure.ExternalURL = ""
}

// PreReleaseExposureNeedsHeal 已有预发槽还没独立 Host，或仍占用 /_pre/。
func PreReleaseExposureNeedsHeal(u *DeployUnit) bool {
	if u == nil || !IsPreReleaseUnit(u) {
		return false
	}
	if !u.Exposure.Enabled || len(u.Exposure.Hosts) == 0 {
		return true
	}
	if IsReservedPreReleasePath(u.Exposure.PathPrefix) {
		return true
	}
	if p := strings.TrimSpace(u.Exposure.PathPrefix); p == "/" {
		return true
	}
	tb := u.TrafficBinding
	if tb == nil {
		return true
	}
	if tb.Provider != TRAFFIC_PROVIDER_APISIX {
		return true
	}
	if strings.TrimSpace(tb.GatewayRef) != "" {
		return true
	}
	return !tb.IsActive
}

// ApplyPreReleaseExposureToUnit 给已有预发槽补独立 Host（再次初始化时）。
func ApplyPreReleaseExposureToUnit(u, serving *DeployUnit, gatewayInCluster bool) {
	if u == nil {
		return
	}
	spec := u.CreateDeployUnitSpec
	applyPreReleaseExposure(&spec, serving, gatewayInCluster)
	u.CreateDeployUnitSpec = spec
	tb := DefaultTrafficBinding(CAPACITY_VALIDATION, SHAPE_PRE_RELEASE, SLOT_PRE_RELEASE)
	if u.TrafficBinding != nil {
		tb = *u.TrafficBinding
	}
	if serving != nil && serving.TrafficBinding != nil && strings.TrimSpace(tb.GatewayFacilityRef) == "" {
		tb.GatewayFacilityRef = serving.TrafficBinding.GatewayFacilityRef
	}
	tb.Provider = TRAFFIC_PROVIDER_APISIX
	tb.IsActive = true
	tb.GatewayRef = ""
	u.TrafficBinding = &tb
}

// ValidateExposureForShape 正式禁止 /_pre/；预发必须有独立 Host。
func ValidateExposureForShape(shape RELEASE_SHAPE, exp ExposureSpec) error {
	prefix := strings.TrimSpace(exp.PathPrefix)
	if shape != SHAPE_PRE_RELEASE {
		if IsReservedPreReleasePath(prefix) {
			return exception.NewBadRequest("正式 Exposure 禁止使用平台保留前缀 /_pre/")
		}
		return nil
	}
	if len(exp.Hosts) == 0 {
		return exception.NewBadRequest("预发必须设置独立 Host（pre. + 正式 Host）")
	}
	if IsReservedPreReleasePath(prefix) {
		return exception.NewBadRequest("预发不要再用 /_pre/ 路径前缀，请用独立 Host、路径与正式相同")
	}
	return nil
}
