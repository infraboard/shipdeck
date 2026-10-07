package main

import (
	"github.com/infraboard/mcube/v2/ioc/server/cmd"

	// 工程引用到的一些通用工具(API)
	// 这些接口 不是用来做功能实现, 提供健康检查，性能，等额外信息
	// 健康检查
	_ "github.com/infraboard/mcube/v2/ioc/apps/health/restful"

	// 非业务模块
	_ "github.com/infraboard/mcube/v2/ioc/apps/metric/restful"

	// 开启API Doc
	_ "github.com/infraboard/mcube/v2/ioc/apps/apidoc/restful"

	// Task 执行API
	_ "github.com/infraboard/shipdeck/agent/api"

	// 注册 Connect
	_ "github.com/infraboard/shipdeck/agent/connect"

	// 注册 TaskRunner
	_ "github.com/infraboard/shipdeck/agent/tasks/debug_task"
	_ "github.com/infraboard/shipdeck/agent/tasks/docker_runner"
	// 集群内探测（集群任务执行架构 ✓，见 docs/CLUSTER_AGENT_ARCHITECTURE.md）
	_ "github.com/infraboard/shipdeck/agent/tasks/probe_runner"
	// 集群内 HTTP 调用（平台经 agent 访问网关 Admin API ✓，见 §10）
	_ "github.com/infraboard/shipdeck/agent/tasks/http_call"
)

func main() {
	// 启动服务(ioc)
	cmd.Start()
}
