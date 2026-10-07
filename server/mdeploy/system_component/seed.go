package systemcomponent

import (
	"strings"

	"github.com/infraboard/shipdeck/server/flow/application"
)

const (
	// SystemAppDisplayName 内置应用展示名。
	SystemAppDisplayName = "平台系统组件"
	// SystemAppDescription 内置应用说明。
	SystemAppDescription = "承载 shipdeck 自身依赖的组件（网关等），由平台安装流程自动维护，请勿手工删除"
	// SystemAppRepoURL 系统组件没有自己的代码仓库；这里给模块自身地址做占位，
	// 以便完全复用既有的应用/服务模型（CreateApplicationSpec 要求 repo_url 必填）。
	SystemAppRepoURL = "https://github.com/infraboard/shipdeck"
	// CreatedBySystem 系统内置对象的创建者标识。
	CreatedBySystem = "system"
	// LabelSystemComponent 标记：这是平台系统组件，不是业务应用/服务。
	// 后续 UI 过滤、清理保护、统计口径都靠它把系统组件摘出去。
	LabelSystemComponent = "shipdeck.io/system-component"
	// LabelComponentID 记录归属的组件 id。
	LabelComponentID = "shipdeck.io/component-id"
)

func systemLabels(componentID string) map[string]string {
	out := map[string]string{LabelSystemComponent: "true"}
	if id := strings.TrimSpace(componentID); id != "" {
		out[LabelComponentID] = id
	}
	return out
}

// MaterializeSystemApp 生成内置应用记录（纯函数，不落库，便于单测与审计）。
func MaterializeSystemApp(namespace string) *application.Application {
	return application.NewApplication(application.CreateApplicationSpec{
		Namespace:   strings.TrimSpace(namespace),
		CreateBy:    CreatedBySystem,
		Name:        SystemAppName,
		DisplayName: SystemAppDisplayName,
		Description: SystemAppDescription,
		RepoURL:     SystemAppRepoURL,
		Labels:      map[string]string{LabelSystemComponent: "true"},
	})
}

// MaterializeComponentServices 生成组件各步骤的归属服务（纯函数，不落库）。
//
// 为什么每个步骤要有自己的服务：部署单元**强制要求** service_id，
// 用「一个工作负载 = 一个服务」既满足约束，也让网关在业务侧可见、可审计。
func MaterializeComponentServices(namespace, appID string, c *Component) []*application.AppService {
	if c == nil {
		return nil
	}
	ns := strings.TrimSpace(namespace)
	appID = strings.TrimSpace(appID)
	out := make([]*application.AppService, 0, len(c.Steps))
	seen := map[string]bool{}
	for _, step := range c.Steps {
		name := strings.TrimSpace(step.ServiceName)
		if name == "" || seen[name] {
			continue
		}
		seen[name] = true
		out = append(out, application.NewAppService(application.CreateAppServiceSpec{
			Namespace:     ns,
			CreateBy:      CreatedBySystem,
			ApplicationId: appID,
			Name:          name,
			DisplayName:   displayNameOr(step.DisplayName, name),
			Description:   "系统组件「" + c.Name + "」的步骤：" + name,
			// path 在 (application_id, path) 上唯一，用服务名做区分。
			Path: "/" + name,
			// 系统组件不是构建产物，语言/技术栈标成 system，避免被构建流程当成业务服务。
			Language:    "system",
			Criticality: application.CRITICALITY_CRITICAL,
			Labels:      systemLabels(c.Id),
		}))
	}
	return out
}

func displayNameOr(v, fallback string) string {
	if s := strings.TrimSpace(v); s != "" {
		return s
	}
	return fallback
}
