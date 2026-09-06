package traffic

import (
	"net"
	"regexp"
	"strconv"
	"strings"

	"github.com/infraboard/mcube/v2/exception"
)

var apisixIDRe = regexp.MustCompile(`^[A-Za-z0-9._-]+$`)

const maxWhitelistEntries = 200

// ParseBackendNodes 将 backend_ref 拆成 host:port 列表。禁止 http(s) URL。
func ParseBackendNodes(ref string) ([]string, error) {
	ref = strings.TrimSpace(ref)
	if ref == "" {
		return nil, exception.NewBadRequest("backend_ref is required（host:port，多个用逗号分隔）")
	}
	if isHTTPURL(ref) {
		return nil, exception.NewBadRequest("backend_ref 须为 host:port，不能是 URL")
	}
	parts := strings.Split(ref, ",")
	out := make([]string, 0, len(parts))
	seen := map[string]struct{}{}
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		if !isHostPort(p) {
			return nil, exception.NewBadRequest("invalid backend node %q, want host:port", p)
		}
		if _, ok := seen[p]; ok {
			continue
		}
		seen[p] = struct{}{}
		out = append(out, p)
	}
	if len(out) == 0 {
		return nil, exception.NewBadRequest("backend_ref has no nodes")
	}
	return out, nil
}

func isHostPort(s string) bool {
	host, port, err := net.SplitHostPort(s)
	if err != nil || strings.TrimSpace(host) == "" {
		return false
	}
	n, err := strconv.Atoi(port)
	return err == nil && n > 0 && n < 65536
}

// RouteID APISIX serving route/upstream id：gateway_ref 优先，否则 lane_id。非法不哈希。
func RouteID(route *RouteContext) (string, error) {
	if route == nil {
		return "", exception.NewBadRequest("route context is required")
	}
	id := strings.TrimSpace(route.GatewayRef)
	if id == "" {
		id = strings.TrimSpace(route.LaneId)
	}
	if id == "" {
		return "", exception.NewBadRequest("APISIX route id is empty（填写 gateway_ref 或合法 lane_id）")
	}
	if !apisixIDRe.MatchString(id) {
		return "", exception.NewBadRequest("APISIX route id %q 非法（仅字母数字 . _ -）", id)
	}
	return id, nil
}

func GrayRouteID(routeID string) string {
	return routeID + "--gray"
}

func distributeNodeWeights(addrs []string, slotWeight int) map[string]int {
	out := make(map[string]int, len(addrs))
	n := len(addrs)
	if n == 0 {
		return out
	}
	if slotWeight <= 0 {
		for _, a := range addrs {
			out[a] = 0
		}
		return out
	}
	base := slotWeight / n
	rem := slotWeight % n
	for i, a := range addrs {
		w := base
		if i == 0 {
			w += rem
		}
		out[a] = w
	}
	return out
}

func httpVarName(header string) string {
	h := strings.ToLower(strings.TrimSpace(header))
	h = strings.ReplaceAll(h, "-", "_")
	if h == "" {
		return ""
	}
	if strings.HasPrefix(h, "http_") {
		return h
	}
	return "http_" + h
}
