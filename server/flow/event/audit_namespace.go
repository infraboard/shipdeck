package event

import (
	"github.com/infraboard/shipdeck/server/mcenter/namespace"
	"strings"
)

// GlobalAuditNamespace 平台级（全局）资源操作审计写入的空间：系统空间。
// 环境、公共设施等不按业务归属空间落审计，统一进 system，便于平台运维集中查看。
func GlobalAuditNamespace() string {
	return namespace.SYSTEM_NS_CODE
}

// IsGlobalResourceKind 是否为平台级资源（审计应落在系统空间）。
func IsGlobalResourceKind(kind string) bool {
	switch strings.TrimSpace(kind) {
	case ResourceKindEnvironment, ResourceKindFacility, ResourceKindResource, ResourceKindCluster, ResourceKindNamespace, ResourceKindStorageRetention:
		return true
	default:
		return false
	}
}

// UsesGlobalAuditNamespace 查询是否应按系统空间过滤（全局资源审计）。
func (r *QueryEventRequest) UsesGlobalAuditNamespace() bool {
	if r == nil {
		return false
	}
	// 空间治理聚合查询自行拼 OR，不强制整页落 system。
	if strings.TrimSpace(r.SpaceCode) != "" {
		return false
	}
	if strings.TrimSpace(r.EnvironmentID) != "" ||
		strings.TrimSpace(r.FacilityID) != "" ||
		strings.TrimSpace(r.ResourceID) != "" ||
		strings.TrimSpace(r.NamespaceID) != "" {
		return true
	}
	return IsGlobalResourceKind(r.ResourceKind)
}

// EnsureAuditNamespace 若查询目标为全局资源，将 Namespace 纠正为系统空间。
func (r *QueryEventRequest) EnsureAuditNamespace() {
	if r == nil {
		return
	}
	if r.UsesGlobalAuditNamespace() {
		r.Namespace = GlobalAuditNamespace()
	}
}
