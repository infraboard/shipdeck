package main

import (
	// 非功能性模块
	_ "github.com/infraboard/mcube/v2/ioc/apps/apidoc/restful"
	_ "github.com/infraboard/mcube/v2/ioc/apps/health/restful"
	_ "github.com/infraboard/mcube/v2/ioc/apps/metric/restful"

	// API Doc Tag 导读（Markdown embed）
	_ "github.com/infraboard/shipdeck/server/docs/apidoc"

	// 功能性模块
	_ "github.com/infraboard/shipdeck/server/ai"
	_ "github.com/infraboard/shipdeck/server/artifact/bootstrap"
	_ "github.com/infraboard/shipdeck/server/cmd"
	_ "github.com/infraboard/shipdeck/server/cmdb"
	_ "github.com/infraboard/shipdeck/server/flow"
	_ "github.com/infraboard/shipdeck/server/mcenter"
	_ "github.com/infraboard/shipdeck/server/mdeploy"

	// 任务模块
	_ "github.com/infraboard/mcube/v2/ioc/config/bus/nats"

	"github.com/infraboard/mcube/v2/ioc/server/cmd"
)

func main() {
	// 启动
	cmd.Start()
}
