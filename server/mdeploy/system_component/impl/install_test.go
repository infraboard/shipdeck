package impl

import (
	"context"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	servicedeploy "github.com/infraboard/shipdeck/server/mdeploy/service_deploy"
	systemcomponent "github.com/infraboard/shipdeck/server/mdeploy/system_component"
	"github.com/infraboard/shipdeck/server/pkg/kube"
)

func TestInstallOptionsDefaults(t *testing.T) {
	got := InstallOptions{}.withDefaults()
	if got.Strategy != servicedeploy.STRATEGY_ROLLING {
		t.Fatalf("系统组件默认应滚动，got %s", got.Strategy)
	}
	if got.Timeout != 5*time.Minute || got.PollInterval != 3*time.Second {
		t.Fatalf("默认超时/间隔不对: %s / %s", got.Timeout, got.PollInterval)
	}
	// 总时限必须有默认值：没有它，集群卡顿时安装会无限期挂着
	if got.TotalTimeout <= 0 {
		t.Fatalf("总时限必须有默认值，got %s", got.TotalTimeout)
	}
}

func TestInstallOptionsKeepsExplicitValues(t *testing.T) {
	in := InstallOptions{
		Strategy:     servicedeploy.STRATEGY_RECREATE,
		Timeout:      time.Minute,
		PollInterval: time.Second,
		TotalTimeout: 3 * time.Minute,
	}
	got := in.withDefaults()
	if got != in {
		t.Fatalf("显式参数被覆盖: %+v", got)
	}
}

// 健康门禁报错要能看懂：超时/失败信息不能被截断成一片空白，也不能长到刷屏。
func TestShortMsg(t *testing.T) {
	if got := shortMsg("   "); got != "无更多信息" {
		t.Fatalf("空信息应有兜底，got %q", got)
	}
	if got := shortMsg(" waiting "); got != "waiting" {
		t.Fatalf("应去掉首尾空白，got %q", got)
	}
	long := strings.Repeat("x", 500)
	got := shortMsg(long)
	// 注意 "…" 是多字节，这里按字符数断言而不是字节数
	if utf8.RuneCountInString(got) != 301 {
		t.Fatalf("超长信息应截断为 300 字符 + 省略号，got %d", utf8.RuneCountInString(got))
	}
	if !strings.HasSuffix(got, "…") || !strings.HasPrefix(got, strings.Repeat("x", 300)) {
		t.Fatalf("截断结果不对: %q", got)
	}
}

// 安装编排的入参校验必须在碰数据库之前拦下（与单元物化同一批守卫）。
func TestInstallComponentRejectsBadInputBeforeDatabase(t *testing.T) {
	_, err := InstallComponent(context.Background(), InstallTarget{
		ComponentId: systemcomponent.ComponentApisixGateway,
	}, InstallOptions{})
	if err == nil {
		t.Fatal("缺少平台空间/环境应当报错")
	}
	// 断言"意图"而不是某个具体参数名：缺必填参数时必须**指出缺的是哪个**
	// （namespace 的必填性现已由落点决定，缺它时先说出来的会是下一个必填参数）
	if !strings.Contains(err.Error(), "必填") && !strings.Contains(err.Error(), "required") {
		t.Fatalf("错误信息应指出缺少哪个必填参数，got: %v", err)
	}
}

// namespace 的必填性由**落点**强制：k8s 落点缺它必须被拦（不能悄悄装到默认空间去）。
func TestK8sPlacementRequiresNamespace(t *testing.T) {
	if _, err := systemcomponent.PlacementFromParams(systemcomponent.Params{
		systemcomponent.ParamPlacementKind: "k8s",
	}); err == nil {
		t.Fatal("k8s 落点缺 namespace 必须被拦")
	}
	// 主机落点反过来：给了 namespace 必须被拦（主机上没有命名空间）
	if _, err := systemcomponent.PlacementFromParams(systemcomponent.Params{
		systemcomponent.ParamPlacementKind: "host",
		systemcomponent.ParamHostPool:      "vm-1",
		"host_port_api":                    "8200",
		"namespace":                        "system",
	}); err == nil {
		t.Fatal("主机落点带 namespace 必须被拦")
	}
}

// 这组用例钉住健康门禁的两类误判：
//  1. **0 副本不能算成功**（k8s 里 0/0 也是 Complete）——"报告装好了、实际没实例在跑"
//  2. **卡死要提前失败**（crashloop 既不 Complete 也不 Failed，只看副本数会白等满超时）
func TestEvaluateWorkloadState(t *testing.T) {
	const timeout = 5 * time.Minute
	cases := []struct {
		name    string
		st      WorkloadState
		want    ReadinessVerdict
		wantErr bool
		errHas  string
	}{
		{"nil 状态 → 继续等", WorkloadState{Timeout: timeout}, ReadinessPending, false, ""},
		{"0 副本（k8s 视为 Complete）→ 必须报错", WorkloadState{Rollout: &kube.DeploymentRolloutStatus{Complete: true, DesiredReplicas: 0}, Timeout: timeout}, "", true, "副本数为 0"},
		{"滚动失败 → 报错", WorkloadState{Rollout: &kube.DeploymentRolloutStatus{Failed: true, DesiredReplicas: 2, Message: "boom"}, Timeout: timeout}, "", true, "就绪失败"},
		{"就绪且镜像已同步 → ready", WorkloadState{Rollout: &kube.DeploymentRolloutStatus{Complete: true, ImageSynced: true, DesiredReplicas: 2, ReadyReplicas: 2}, Timeout: timeout}, ReadinessReady, false, ""},
		{"副本够但镜像未同步 → 继续等（升级还没真正上线）", WorkloadState{Rollout: &kube.DeploymentRolloutStatus{Complete: true, ImageSynced: false, DesiredReplicas: 1, ReadyReplicas: 1, Message: "副本数已满足，但运行中的 Pod 尚未更新到期望镜像"}, Timeout: timeout}, ReadinessPending, false, ""},
		{"副本够但镜像未同步且已超时 → 报超时并说明原因", WorkloadState{Rollout: &kube.DeploymentRolloutStatus{Complete: true, ImageSynced: false, DesiredReplicas: 1, ReadyReplicas: 1, Message: "尚未更新到期望镜像"}, Elapsed: timeout, Timeout: timeout}, "", true, "尚未更新到期望镜像"},
		{"滚动中 → 继续等", WorkloadState{Rollout: &kube.DeploymentRolloutStatus{DesiredReplicas: 2, ReadyReplicas: 1}, Timeout: timeout}, ReadinessPending, false, ""},
		{"卡死（crashloop）→ 提前失败，不等满超时", WorkloadState{
			Rollout:       &kube.DeploymentRolloutStatus{DesiredReplicas: 1, ReadyReplicas: 0},
			BlockedReason: "Pod x 容器 y 反复崩溃重启(CrashLoopBackOff): exec: no such file",
			Elapsed:       5 * time.Second, Timeout: timeout,
		}, "", true, "无法自愈"},
		{"卡死优先于就绪判断", WorkloadState{
			Rollout:       &kube.DeploymentRolloutStatus{Complete: true, DesiredReplicas: 1},
			BlockedReason: "ImagePullBackOff", Timeout: timeout,
		}, "", true, "无法自愈"},
		{"滚动中但已超时 → 报超时", WorkloadState{
			Rollout: &kube.DeploymentRolloutStatus{DesiredReplicas: 1, Message: "still rolling"},
			Elapsed: timeout, Timeout: timeout,
		}, "", true, "超时"},
		{"探测不到对象且已超时 → 报超时", WorkloadState{Elapsed: timeout, Timeout: timeout}, "", true, "超时"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := EvaluateWorkloadState(c.st)
			if c.wantErr {
				if err == nil {
					t.Fatalf("应当报错，got verdict=%q", got)
				}
				if !strings.Contains(err.Error(), c.errHas) {
					t.Fatalf("错误信息应包含 %q，got: %v", c.errHas, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("不应报错: %v", err)
			}
			if got != c.want {
				t.Fatalf("verdict=%q want %q", got, c.want)
			}
		})
	}
}

// 落点必须在安装入口就被判定。
//
// 没有这条守卫时，请求里带 placement_kind=host 会被**静默忽略**：
// 组件照旧装进 k8s，而调用方以为自己装到了集群外 ——
// 这正是落点模型要防的"装错地方还不自知"。
func TestInstallRejectsInvalidPlacement(t *testing.T) {
	// 主机落点已经接通（见 install_host.go），所以这里验的是**非法落点仍必须被拦**：
	//  1) 未知落点类型；
	//  2) 主机落点缺 host_pool；
	//  3) 主机落点缺端口分配。
	// 共同要求：**在碰数据库/集群之前**就拦下，并且理由可读。
	comp, cerr := systemcomponent.Describe(systemcomponent.ComponentNATS)
	if cerr != nil {
		t.Fatalf("读取组件目录失败: %v", cerr)
	}
	base := systemcomponent.Params{}
	for _, p := range comp.Params {
		base[p.Name] = p.Default
	}
	base["token"] = "Placement-Guard-Token"

	cases := []struct {
		name   string
		mutate func(systemcomponent.Params)
	}{
		{"未知落点类型", func(p systemcomponent.Params) {
			p[systemcomponent.ParamPlacementKind] = "nomad"
			p["namespace"] = "system"
		}},
		{"主机落点缺 host_pool", func(p systemcomponent.Params) {
			p[systemcomponent.ParamPlacementKind] = "host"
			p["host_port_admin_port"] = "34222"
		}},
		{"主机落点缺端口分配", func(p systemcomponent.Params) {
			p[systemcomponent.ParamPlacementKind] = "host"
			p[systemcomponent.ParamHostPool] = "vm-1"
		}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			params := systemcomponent.Params{}
			for k, v := range base {
				params[k] = v
			}
			c.mutate(params)
			_, err := InstallComponent(context.Background(), InstallTarget{
				ComponentId:   systemcomponent.ComponentNATS,
				Namespace:     "system",
				EnvironmentId: "env-1",
				Params:        params,
			}, InstallOptions{})
			if err == nil {
				t.Fatal("非法落点必须被拦下（不能静默按别的落点安装）")
			}
		})
	}
}
