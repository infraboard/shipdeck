package gateway

import (
	"strings"

	"github.com/infraboard/mcube/v2/exception"
)

// VisibleInNamespace 列表可见性：公共网关全可见；空间独占仅登记空间可见。
func VisibleInNamespace(items []*Gateway, namespace string) []*Gateway {
	ns := strings.TrimSpace(namespace)
	if len(items) == 0 {
		return items
	}
	out := make([]*Gateway, 0, len(items))
	for _, g := range items {
		if g == nil {
			continue
		}
		if GatewayVisibleInNamespace(g, ns) {
			out = append(out, g)
		}
	}
	return out
}

// GatewayVisibleInNamespace 单条是否对当前工作空间可见。
func GatewayVisibleInNamespace(g *Gateway, namespace string) bool {
	if g == nil {
		return false
	}
	mode := strings.TrimSpace(g.ShareMode)
	if mode == "" || mode == ShareShared {
		return true
	}
	if mode == ShareNamespace || mode == ShareDedicated {
		ns := strings.TrimSpace(namespace)
		owner := strings.TrimSpace(g.Namespace)
		return ns != "" && owner != "" && ns == owner
	}
	return true
}

// AssertVisibleInNamespace 空间独占网关仅对登记空间可见；ns 空则跳过（内部调用）。
func AssertVisibleInNamespace(g *Gateway, namespace string) error {
	ns := strings.TrimSpace(namespace)
	if ns == "" || GatewayVisibleInNamespace(g, ns) {
		return nil
	}
	id := ""
	if g != nil {
		id = g.FacilityId
	}
	return exception.NewNotFound("gateway %s not found", id)
}
