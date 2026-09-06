package role

import (
	"context"
	"fmt"
	"strings"

	"github.com/infraboard/mcube/v2/exception"
)

// ResolveIDByName 按角色 name 解析启用中的角色 ID（内置/自定义均可用）。
func ResolveIDByName(ctx context.Context, name string) (uint64, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return 0, exception.NewBadRequest("role name is required")
	}
	req := NewQueryRoleRequest()
	req.PageSize = 500
	set, err := GetService().QueryRole(ctx, req)
	if err != nil {
		return 0, err
	}
	for _, item := range set.Items {
		if item != nil && item.Name == name && item.IsEnabled() {
			return item.Id, nil
		}
	}
	return 0, exception.NewNotFound("role %s not found", name)
}

// MustResolveIDByName 同 ResolveIDByName，找不到时返回带上下文的错误。
func MustResolveIDByName(ctx context.Context, name string) (uint64, error) {
	id, err := ResolveIDByName(ctx, name)
	if err != nil {
		return 0, fmt.Errorf("resolve role %s: %w", name, err)
	}
	return id, nil
}
