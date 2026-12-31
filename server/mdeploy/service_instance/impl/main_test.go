package impl

import (
	"fmt"
	"os"
	"testing"

	"github.com/infraboard/mcube/v2/ioc/config/validator"
)

// ioc 前置只影响单测：UpsertServiceInstance 的 Validate 依赖平台的 validator 已 Init。
func TestMain(m *testing.M) {
	if err := validator.Get().Init(); err != nil {
		fmt.Fprintf(os.Stderr, "初始化 validator 失败: %v\n", err)
		os.Exit(1)
	}
	os.Exit(m.Run())
}
