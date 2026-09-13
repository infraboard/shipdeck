package event

import "strings"

// SpaceAuditBizResourceKinds 空间详情「操作记录」聚合的业务侧资源种类。
// 这些事件落在业务 namespace code 下；空间本体/成员仍落在 system + namespace_id。
func SpaceAuditBizResourceKinds() []string {
	return []string{
		ResourceKindSecret,
		ResourceKindAPIKey,
		ResourceKindServiceAccount,
		ResourceKindSpaceBuildPolicy,
		ResourceKindSpaceReleasePolicy,
		ResourceKindSpaceQualityPolicy,
	}
}

// IsSpaceAuditBizKind 是否为空间治理类业务资源。
func IsSpaceAuditBizKind(kind string) bool {
	kind = strings.TrimSpace(kind)
	for _, k := range SpaceAuditBizResourceKinds() {
		if k == kind {
			return true
		}
	}
	return false
}
