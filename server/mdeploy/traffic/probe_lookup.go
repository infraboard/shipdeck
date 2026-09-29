package traffic

import (
	"context"
	"strings"

	"github.com/infraboard/shipdeck/server/flow/application"

	"github.com/infraboard/mcube/v2/ioc/config/datasource"
)

// LookupServiceHealth 读取服务上配置的探测路径。单测可替换。查不到或未初始化数据库时返回空。
var LookupServiceHealth = func(ctx context.Context, serviceID string) string {
	defer func() { _ = recover() }()
	serviceID = strings.TrimSpace(serviceID)
	if serviceID == "" {
		return ""
	}
	db := datasource.DBFromCtx(ctx)
	if db == nil {
		return ""
	}
	var row application.AppService
	if err := db.Select("health_check").Where("id = ?", serviceID).Take(&row).Error; err != nil {
		return ""
	}
	return strings.TrimSpace(row.HealthCheck)
}
