package domain

import (
	"net"
	"net/url"
	"strings"
)

// NormalizeApex 规范化根域名（小写、去尾点）。
func NormalizeApex(apex string) string {
	s := strings.ToLower(strings.TrimSpace(apex))
	s = strings.TrimSuffix(s, ".")
	return s
}

// NormalizeHostname 规范化完整主机名。
func NormalizeHostname(host string) string {
	s := strings.ToLower(strings.TrimSpace(host))
	s = strings.TrimSuffix(s, ".")
	// 允许误传 URL
	if strings.Contains(s, "://") {
		if u, err := url.Parse(s); err == nil && u.Hostname() != "" {
			s = strings.ToLower(u.Hostname())
		}
	}
	return s
}

// RecordFQDN 由主机记录 + apex 拼完整名。
func RecordFQDN(name, apex string) string {
	apex = NormalizeApex(apex)
	name = strings.TrimSpace(name)
	if name == "" || name == "@" {
		return apex
	}
	name = strings.TrimSuffix(strings.ToLower(name), ".")
	if strings.HasSuffix(name, "."+apex) || name == apex {
		return name
	}
	return name + "." + apex
}

// MatchZoneForHost 在已纳管 Zone 中找最长后缀匹配。
func MatchZoneForHost(host string, zones []*DomainZone) *DomainZone {
	host = NormalizeHostname(host)
	if host == "" || len(zones) == 0 {
		return nil
	}
	var best *DomainZone
	bestLen := -1
	for _, z := range zones {
		if z == nil {
			continue
		}
		apex := NormalizeApex(z.Apex)
		if apex == "" {
			continue
		}
		if host == apex || strings.HasSuffix(host, "."+apex) {
			if len(apex) > bestLen {
				best = z
				bestLen = len(apex)
			}
		}
	}
	return best
}

// HostRecordName 相对 Zone 的主机记录名（apex → @）。
func HostRecordName(host, apex string) string {
	host = NormalizeHostname(host)
	apex = NormalizeApex(apex)
	if host == "" || apex == "" {
		return ""
	}
	if host == apex {
		return "@"
	}
	suffix := "." + apex
	if strings.HasSuffix(host, suffix) {
		return strings.TrimSuffix(host, suffix)
	}
	return ""
}

// DataplaneTargets 从网关 dataplane_url / host 提取期望解析目标（hostname 或 IP）。
func DataplaneTargets(dataplaneURL, host string, port int) []string {
	seen := map[string]struct{}{}
	var out []string
	add := func(v string) {
		v = strings.ToLower(strings.TrimSpace(v))
		v = strings.TrimSuffix(v, ".")
		if v == "" {
			return
		}
		if _, ok := seen[v]; ok {
			return
		}
		seen[v] = struct{}{}
		out = append(out, v)
	}
	if u, err := url.Parse(strings.TrimSpace(dataplaneURL)); err == nil && u != nil {
		if h := u.Hostname(); h != "" {
			add(h)
		}
	}
	add(host)
	// 纯 IP 字面量
	if ip := net.ParseIP(strings.TrimSpace(host)); ip != nil {
		add(ip.String())
	}
	_ = port
	return out
}

// ValuesMatchTarget 判断记录值是否命中任一期望目标。
// 规则：精确相等；或记录值是期望目标的子域（CNAME → target，如 a.gw.example.com 命中 gw.example.com）。
// 禁止反向后缀（避免 example.com 误命中期望 gw.example.com）。
func ValuesMatchTarget(values, targets []string) bool {
	if len(values) == 0 || len(targets) == 0 {
		return false
	}
	normTargets := make([]string, 0, len(targets))
	for _, t := range targets {
		t = NormalizeHostname(t)
		if t != "" {
			normTargets = append(normTargets, t)
		}
	}
	for _, v := range values {
		v = NormalizeHostname(v)
		if v == "" {
			continue
		}
		for _, t := range normTargets {
			if v == t || strings.HasSuffix(v, "."+t) {
				return true
			}
		}
	}
	return false
}

// EvaluateHostCheck 纯函数：根据 Zone/记录/期望目标判定状态（便于单测）。
func EvaluateHostCheck(host string, zone *DomainZone, records []*DnsRecord, expected []string) HostCheckItem {
	item := HostCheckItem{
		Host:            NormalizeHostname(host),
		ExpectedTargets: expected,
	}
	if item.Host == "" {
		item.Status = HOST_UNKNOWN
		item.Message = "空主机名"
		return item
	}
	if zone == nil {
		item.Status = HOST_NO_ZONE
		item.Message = "未纳管包含该主机的 Zone"
		return item
	}
	item.ZoneId = zone.Id
	item.ZoneApex = zone.Apex

	var values []string
	ttl := 0
	for _, r := range records {
		if r == nil || r.Phase == PHASE_MISSING {
			continue
		}
		if !r.Enabled {
			continue
		}
		t := strings.ToUpper(strings.TrimSpace(r.Type))
		if t != RR_A && t != RR_AAAA && t != RR_CNAME {
			continue
		}
		fqdn := r.FQDN
		if fqdn == "" {
			fqdn = RecordFQDN(r.Name, zone.Apex)
		}
		if NormalizeHostname(fqdn) != item.Host {
			continue
		}
		values = append(values, strings.TrimSpace(r.Value))
		if r.TTL > ttl {
			ttl = r.TTL
		}
	}
	item.RecordValues = values
	item.TTL = ttl

	if len(values) == 0 {
		item.Status = HOST_MISSING
		item.Message = "Zone 内无 A/AAAA/CNAME 记录"
		return item
	}
	if len(expected) == 0 {
		item.Status = HOST_UNKNOWN
		item.Message = "网关未配置 dataplane_url/host，无法判定是否指向本网关"
		return item
	}
	if ValuesMatchTarget(values, expected) {
		item.Status = HOST_OK
		item.Message = "解析指向本网关 dataplane"
		return item
	}
	item.Status = HOST_DRIFT
	item.Drift = true
	item.Message = "解析值与网关 dataplane 不一致"
	return item
}
