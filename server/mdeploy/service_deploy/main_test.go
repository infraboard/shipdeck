// ioc 前置（**只影响单测** ✓）。
//
// 为什么需要 ✓：`CreateServiceDeploySpec.Validate` 走平台统一的 `validator.Validate` ✓，
// 它依赖 ioc 配置对象的 `Init()` —— 生产由 ioc 启动流程调用 ✓，
// 单测里没人调 ⇒ 一律报 `validator not init` ✗（长期把这一包的单测染红 ✗，
// 真实缺陷会淹在噪声里 ✗）。这里按 ioc 的既有入口补齐前置 ✓，不是改断言凑绿 ✓。
package servicedeploy_test

import (
	"fmt"
	"os"
	"testing"

	"github.com/infraboard/mcube/v2/ioc/config/validator"
)

func TestMain(m *testing.M) {
	if err := validator.Get().Init(); err != nil {
		fmt.Fprintf(os.Stderr, "初始化 validator 失败: %v\n", err)
		os.Exit(1)
	}
	os.Exit(m.Run())
}
