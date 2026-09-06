package gateway

import "strings"

func labelValue(labels map[string]string, keys ...string) string {
	if labels == nil {
		return ""
	}
	for _, k := range keys {
		if v := strings.TrimSpace(labels[k]); v != "" {
			return v
		}
	}
	return ""
}

func IsManaged(labels map[string]string) bool {
	return labelValue(labels, LabelManagedBy) == LabelManagedValue
}

func LaneIDFromLabels(labels map[string]string) string {
	return labelValue(labels, LabelLaneID, LabelLaneIDDot, "lane-id")
}

func ServiceIDFromLabels(labels map[string]string) string {
	return labelValue(labels, LabelServiceID, LabelServiceIDDot, "service-id")
}

func RouteURI(uri string, uris []string) string {
	if strings.TrimSpace(uri) != "" {
		return uri
	}
	if len(uris) > 0 {
		return strings.Join(uris, ",")
	}
	return ""
}

func RouteHosts(host string, hosts []string) []string {
	if len(hosts) > 0 {
		return hosts
	}
	if strings.TrimSpace(host) != "" {
		return []string{host}
	}
	return []string{}
}
