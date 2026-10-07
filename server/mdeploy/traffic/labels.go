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

// ManagedLabels 打 mdeploy 接管标记。空值必须省略：APISIX 校验 label 值至少 1 个字符，
// 带空值的 mdeploy-lane-id 会让创建 upstream/route 直接 400。无泳道的正式入口就是这种情况。
func ManagedLabels(laneID, serviceID string) map[string]string {
	labels := map[string]string{LabelManagedBy: LabelManagedValue}
	if v := strings.TrimSpace(laneID); v != "" {
		labels[LabelLaneID] = v
	}
	if v := strings.TrimSpace(serviceID); v != "" {
		labels[LabelServiceID] = v
	}
	return labels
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
