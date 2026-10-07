package impl

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/infraboard/shipdeck/server/flow/application"
	systemcomponent "github.com/infraboard/shipdeck/server/mdeploy/system_component"
)

// EnsureSystemApp 幂等地确保「平台系统组件」内置应用存在，返回**库中那一行**。
//
// 为什么需要它：部署单元强制要求 app_id/service_id，而系统组件没有业务应用。
// 与其放宽业务模型校验，不如给组件一个内置归属应用 —— 复用现成的单元/部署/回滚/审计。
func EnsureSystemApp(ctx context.Context, namespace string) (*application.Application, error) {
	ns := strings.TrimSpace(namespace)
	if ns == "" {
		return nil, fmt.Errorf("namespace is required")
	}
	db := datasource.DBFromCtx(ctx)
	if app, err := findSystemApp(ctx, db, ns); err != nil {
		return nil, err
	} else if app != nil {
		return app, nil
	}

	row := systemcomponent.MaterializeSystemApp(ns)
	// 并发 Ensure 时忽略唯一键冲突（namespace + name），避免 Error 1062 打断安装
	if err := db.Clauses(clause.OnConflict{DoNothing: true}).Create(row).Error; err != nil {
		return nil, fmt.Errorf("create system app: %w", err)
	}
	// 冲突被忽略时，上面生成的 id 并不在库中 —— 必须以库中那行为准
	app, err := findSystemApp(ctx, db, ns)
	if err != nil {
		return nil, err
	}
	if app == nil {
		return nil, fmt.Errorf("system app %s 创建后仍查不到", systemcomponent.SystemAppName)
	}
	return app, nil
}

// EnsureComponentServices 幂等地确保组件每个步骤都有归属服务，返回 serviceName → serviceId。
func EnsureComponentServices(ctx context.Context, namespace, appID string, c *systemcomponent.Component) (map[string]string, error) {
	if c == nil {
		return nil, fmt.Errorf("component is nil")
	}
	appID = strings.TrimSpace(appID)
	if appID == "" {
		return nil, fmt.Errorf("application id is required")
	}
	db := datasource.DBFromCtx(ctx)
	desired := systemcomponent.MaterializeComponentServices(namespace, appID, c)
	out := make(map[string]string, len(desired))
	for _, svc := range desired {
		existing, err := findAppService(ctx, db, appID, svc.Name)
		if err != nil {
			return nil, err
		}
		if existing != nil {
			out[svc.Name] = existing.Id
			continue
		}
		if err := db.Clauses(clause.OnConflict{DoNothing: true}).Create(svc).Error; err != nil {
			return nil, fmt.Errorf("create service %s: %w", svc.Name, err)
		}
		again, err := findAppService(ctx, db, appID, svc.Name)
		if err != nil {
			return nil, err
		}
		if again == nil {
			return nil, fmt.Errorf("服务 %s 创建后仍查不到", svc.Name)
		}
		out[svc.Name] = again.Id
	}
	return out, nil
}

func findSystemApp(ctx context.Context, db *gorm.DB, namespace string) (*application.Application, error) {
	out := &application.Application{}
	err := db.WithContext(ctx).
		Where("namespace = ? AND name = ?", namespace, systemcomponent.SystemAppName).
		First(out).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return out, nil
}

func findAppService(ctx context.Context, db *gorm.DB, appID, name string) (*application.AppService, error) {
	out := &application.AppService{}
	err := db.WithContext(ctx).
		Where("application_id = ? AND name = ?", appID, name).
		First(out).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return out, nil
}
