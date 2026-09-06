package test

import (
	"os"

	"github.com/infraboard/mcube/v2/ioc"

	// 任务模块, rabbitmq总线
	_ "github.com/infraboard/mcube/v2/ioc/config/bus/rabbitmq"

	_ "github.com/infraboard/shipdeck/server/flow"
)

func ApiTestSetUp() {
	ioc.DevelopmentSetupWithPath(os.Getenv("API_CONFIG_PATH"))
}

func AgentTestSetUp() {
	ioc.DevelopmentSetupWithPath(os.Getenv("AGENT_CONFIG_PATH"))
}

func ProxyTestSetUp() {
	ioc.DevelopmentSetupWithPath(os.Getenv("PROXY_CONFIG_PATH"))
}
