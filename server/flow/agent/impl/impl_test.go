package impl_test

import (
	"os"
	"testing"

	"github.com/infraboard/shipdeck/server/flow/agent"
	"github.com/infraboard/shipdeck/test"
)

var svc agent.Service

// 集成测试：无 API_CONFIG_PATH 时整包跳过，避免 init panic 阻断单元测试。
func TestMain(m *testing.M) {
	if os.Getenv("API_CONFIG_PATH") == "" {
		os.Exit(0)
	}
	test.ApiTestSetUp()
	svc = agent.GetService()
	os.Exit(m.Run())
}
