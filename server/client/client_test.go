// 这一包是**对着活的平台**跑的联调用例 ✓（不是单测 ✓）：
// 每个用例都要求 `127.0.0.1:8080` 上真的起着一个平台 ✓，并依赖**已存在的**任务 Id ✓。
//
// 所以这里跟仓库既有做法一致（见 `server/flow/agent/impl/impl_test.go` ✓）：
// 没有明确指定目标地址就**整体跳过** ✓ —— 否则 `make test` 会因为"本机没起服务"
// 长期染红 ✗，真实缺陷会淹在噪声里 ✗（真实教训 ✓）。
//
// 用法（需要联调时）：
//
//	SHIPDECK_TEST_BASE_URL=http://127.0.0.1:8080 go test ./server/client/ -count=1
package client_test

import (
	"os"
	"strings"
	"testing"

	"github.com/infraboard/shipdeck/server/client"
)

var c *client.ServerClient

func TestMain(m *testing.M) {
	base := strings.TrimSpace(os.Getenv("SHIPDECK_TEST_BASE_URL"))
	if base == "" {
		os.Exit(0)
	}
	c = client.NewServerClient(base)
	os.Exit(m.Run())
}
