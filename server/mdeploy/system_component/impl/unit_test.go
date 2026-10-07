package impl

import (
	"context"
	"strings"
	"testing"

	systemcomponent "github.com/infraboard/shipdeck/server/mdeploy/system_component"
)

// 这些校验必须在碰数据库之前就拦下 —— 参数没给全就去建单元，会留下半成品。
func TestEnsureComponentUnitsRejectsBadInput(t *testing.T) {
	cases := []struct {
		name string
		in   InstallTarget
		want string
	}{
		{
			name: "缺少平台空间",
			in:   InstallTarget{ComponentId: systemcomponent.ComponentApisixGateway, EnvironmentId: "env-1"},
			want: "namespace",
		},
		{
			name: "缺少环境",
			in:   InstallTarget{ComponentId: systemcomponent.ComponentApisixGateway, Namespace: "system"},
			want: "environment",
		},
		{
			name: "未知组件",
			in:   InstallTarget{ComponentId: "nope", Namespace: "system", EnvironmentId: "env-1"},
			want: "未知系统组件",
		},
		{
			name: "缺少组件必填参数 admin_key",
			in: InstallTarget{
				ComponentId:   systemcomponent.ComponentApisixGateway,
				Namespace:     "system",
				EnvironmentId: "env-1",
			},
			// 缺必填参数时必须指出缺的是哪个（namespace 的必填性已由落点决定，
			// 所以这里验的是"下一个必填参数"依然会被拦住并点名）
			want: "必填",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := EnsureComponentUnits(context.Background(), tc.in)
			if err == nil {
				t.Fatal("应当报错")
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("错误信息应包含 %q，got: %v", tc.want, err)
			}
		})
	}
}
