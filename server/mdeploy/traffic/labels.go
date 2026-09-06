package traffic

import "strings"

// APISIX label 仅允许字母数字、下划线、连字符。点号形式只读兼容手工/旧资源。
const (
	LabelManagedBy    = "managed-by"
	LabelManagedValue = "mdeploy"
	LabelLaneID       = "mdeploy-lane-id"
	LabelLaneIDDot    = "mdeploy.lane-id"
	LabelServiceID    = "mdeploy-service-id"
	LabelServiceIDDot = "mdeploy.service-id"
)

func ManagedLabels(laneID, serviceID string) map[string]string {
	return map[string]string{
		LabelManagedBy: LabelManagedValue,
		LabelLaneID:    strings.TrimSpace(laneID),
		LabelServiceID: strings.TrimSpace(serviceID),
	}
}

func IsManagedLabels(labels map[string]string) bool {
	return labelValue(labels, LabelManagedBy) == LabelManagedValue
}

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
