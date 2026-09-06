package impl_test

import (
	"os"
	"testing"

	"github.com/infraboard/shipdeck/server/flow/agent_metric"
	"github.com/infraboard/shipdeck/test"
)

var svc agent_metric.Service

func TestMain(m *testing.M) {
	if os.Getenv("API_CONFIG_PATH") == "" {
		os.Exit(0)
	}
	test.ApiTestSetUp()
	svc = agent_metric.GetService()
	os.Exit(m.Run())
}
