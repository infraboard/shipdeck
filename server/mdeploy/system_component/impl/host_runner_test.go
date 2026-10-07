package impl

import (
	"context"
	"net/http"
	"os/exec"
	"strings"
	"testing"
	"time"

	systemcomponent "github.com/infraboard/shipdeck/server/mdeploy/system_component"
)

// 真实端到端：把一个系统组件**部署到 k8s 之外**（本机 Docker 作为主机落点），
// 验证它真的起来并对外可用，然后拆除。
//
// 这条测试证明的是"平台生成期望状态 → 主机执行器落地 → 组件在集群外可用"整条链路，
// 而不是渲染函数返回了某个字符串。
func TestHostDeployEndToEndOutsideK8s(t *testing.T) {
	if testing.Short() {
		t.Skip("short 模式跳过真实部署")
	}
	if _, err := exec.LookPath("docker"); err != nil {
		t.Skip("本机没有 docker，跳过")
	}

	comp, err := systemcomponent.Describe(systemcomponent.ComponentNATS)
	if err != nil || comp == nil {
		t.Fatalf("读取组件目录失败: %v", err)
	}

	// 参数取组件默认值（与界面安装一致），仅覆盖命名/端口
	params := systemcomponent.Params{}
	for _, p := range comp.Params {
		params[p.Name] = p.Default
	}
	params["token"] = "HostTest-Token-2026"
	params["client_port"] = "4222"
	params["monitor_port"] = "8222"
	// **必须走参数派生**：admin_port/metrics_port 这类平台通用端口语义由 DeriveParams 产出，
	// 安装流程本来就会做（这里用同一入口，避免测试走一条与真实安装不同的路径）
	derived, derr := comp.ResolveParams(params)
	if derr != nil {
		t.Fatalf("参数派生失败: %v", derr)
	}
	params = derived

	// 主机落点：端口必须由落点显式分配（同机多组件要错开）
	placement := systemcomponent.Placement{
		Kind:           systemcomponent.PLACEMENT_HOST,
		HostPool:       "127.0.0.1",
		ServiceManager: systemcomponent.SERVICE_MANAGER_DOCKER_COMPOSE,
		Ports: map[string]int{
			"admin_port":   34222, // 客户端
			"metrics_port": 38222, // 监控（健康端点）
		},
	}

	plan, err := systemcomponent.BuildHostDeployPlan(*comp, params, placement, "shipdeck-hosttest-nats")
	if err != nil {
		t.Fatalf("生成主机部署计划失败: %v", err)
	}
	t.Logf("计划：项目=%s 端口=%v 文件=%d 个\n%s", plan.Project, plan.Ports, len(plan.Files), plan.Compose)

	runner := &LocalDockerHostRunner{BaseDir: t.TempDir()}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	defer func() {
		_ = runner.Remove(context.Background(), plan.Project)
	}()

	if err := runner.Apply(ctx, plan); err != nil {
		t.Fatalf("落地失败: %v", err)
	}

	// 等健康端点可用（证明组件真的在集群外跑起来了）
	deadline := time.Now().Add(90 * time.Second)
	var lastErr error
	for time.Now().Before(deadline) {
		resp, err := (&http.Client{Timeout: 3 * time.Second}).Get("http://127.0.0.1:38222/healthz")
		if err == nil {
			_ = resp.Body.Close()
			if resp.StatusCode == 200 {
				n, serr := runner.Status(ctx, plan.Project)
				if serr != nil || n < 1 {
					t.Fatalf("健康端点通了但容器数=%d err=%v", n, serr)
				}
				t.Logf("✅ 组件已在 k8s 之外运行：/healthz=200，容器数=%d", n)
				return
			}
			lastErr = err
		} else {
			lastErr = err
		}
		time.Sleep(3 * time.Second)
	}
	t.Fatalf("主机落点部署后健康端点始终不可用: %v", lastErr)
}

// 主机落点的**初始化步骤**要有地方执行：k8s 走 ExecPod，主机上走 docker exec。
// 这条测试证明"组件已在集群外运行"之后，平台还能进它的容器里执行命令 ——
// 这是主机侧初始化（建库/建账号/解封…）的前置能力。
func TestHostExecInsideDeployedComponent(t *testing.T) {
	if testing.Short() {
		t.Skip("short 模式跳过真实部署")
	}
	if _, err := exec.LookPath("docker"); err != nil {
		t.Skip("本机没有 docker，跳过")
	}

	comp, err := systemcomponent.Describe(systemcomponent.ComponentNATS)
	if err != nil || comp == nil {
		t.Fatalf("读取组件目录失败: %v", err)
	}
	params := systemcomponent.Params{}
	for _, p := range comp.Params {
		params[p.Name] = p.Default
	}
	params["token"] = "HostExec-Token-2026"
	params["client_port"] = "4222"
	params["monitor_port"] = "8222"
	derived, derr := comp.ResolveParams(params)
	if derr != nil {
		t.Fatalf("参数派生失败: %v", derr)
	}
	placement := systemcomponent.Placement{
		Kind: systemcomponent.PLACEMENT_HOST, HostPool: "127.0.0.1",
		ServiceManager: systemcomponent.SERVICE_MANAGER_DOCKER_COMPOSE,
		Ports:          map[string]int{"admin_port": 34223, "metrics_port": 38223},
	}
	plan, err := systemcomponent.BuildHostDeployPlan(*comp, derived, placement, "shipdeck-hosttest-exec")
	if err != nil {
		t.Fatalf("生成计划失败: %v", err)
	}

	runner := &LocalDockerHostRunner{BaseDir: t.TempDir()}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	defer func() { _ = runner.Remove(context.Background(), plan.Project) }()

	if err := runner.Apply(ctx, plan); err != nil {
		t.Fatalf("落地失败: %v", err)
	}
	// 等容器起来（健康端点）
	deadline := time.Now().Add(60 * time.Second)
	for time.Now().Before(deadline) {
		resp, gerr := (&http.Client{Timeout: 3 * time.Second}).Get("http://127.0.0.1:38223/healthz")
		if gerr == nil {
			_ = resp.Body.Close()
			if resp.StatusCode == 200 {
				break
			}
		}
		time.Sleep(2 * time.Second)
	}

	out, err := runner.Exec(ctx, plan.Project, "nats", []string{"nats-server", "--version"})
	if err != nil {
		t.Fatalf("主机执行失败: %v", err)
	}
	if !strings.Contains(out, "nats-server") {
		t.Fatalf("主机执行输出不含预期内容: %q", out)
	}
	t.Logf("✅ 主机落点上可执行命令（初始化步骤的前置能力）：%s", strings.TrimSpace(out))

	// 不存在的服务必须报错（不能静默成功）
	if _, err := runner.Exec(ctx, plan.Project, "not-a-service", []string{"true"}); err == nil {
		t.Fatal("对不存在的服务执行必须报错")
	}
}
