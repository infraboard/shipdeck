package test

import (
	"os"

	"github.com/infraboard/mcube/v2/ioc"
)

// Setup 用于设置测试环境（日志/配置等）。配置文件缺失时跳过，便于纯单元测试。
func Setup() {
	path := os.Getenv("workspaceFolder") + "/agent/etc/application.toml"
	if _, err := os.Stat(path); err != nil {
		return
	}
	ioc.DevelopmentSetupWithPaths(path)
}
