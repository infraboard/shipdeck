package impl

import (
	"context"
	"os/exec"
	"strings"
	"testing"
	"time"

	systemcomponent "github.com/infraboard/shipdeck/server/mdeploy/system_component"
)

// 接缝 3 的真实验收：**同一份初始化动作声明，在主机落点上也能执行**。
//
// k8s 上初始化步骤走 ExecPod（进 Pod 执行、收回输出）；主机上没有 Pod 概念，
// 走 docker exec。这条测试真的把组件部署到 k8s 之外，
// 再通过主机后端执行命令并把输出收回来 —— 这是"主机侧初始化"的前置能力。
func TestHostInitBackendExecutesOnDeployedComponent(t *testing.T) {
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
	params["token"] = "HostInit-Token-2026"
	derived, derr := comp.ResolveParams(params)
	if derr != nil {
		t.Fatalf("参数派生失败: %v", derr)
	}
	placement := systemcomponent.Placement{
		Kind: systemcomponent.PLACEMENT_HOST, HostPool: "127.0.0.1",
		ServiceManager: systemcomponent.SERVICE_MANAGER_DOCKER_COMPOSE,
		Ports:          map[string]int{"admin_port": 34224, "metrics_port": 38224},
	}
	plan, err := systemcomponent.BuildHostDeployPlan(*comp, derived, placement, "shipdeck-hosttest-init")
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

	// 与 RunInitStepsAs 内部完全一致的构造方式
	backend := &hostExecBackend{
		runner:  runner,
		project: plan.Project,
		service: systemcomponent.ComposeServiceName(comp.Id),
	}

	// FindReadyPodForDeployment 在主机上返回服务名占位（让调用路径与 k8s 一致）
	name, err := backend.FindReadyPodForDeployment(ctx, "", "")
	if err != nil || name == "" {
		t.Fatalf("主机后端应返回服务名占位: %v %q", err, name)
	}

	out, err := backend.ExecInPod(ctx, "", "", []string{"nats-server", "--version"})
	if err != nil {
		t.Fatalf("主机侧执行失败: %v", err)
	}
	if !strings.Contains(out, "nats-server") {
		t.Fatalf("输出不含预期内容: %q", out)
	}
	t.Logf("✅ 初始化动作在主机落点上执行成功：%s", strings.TrimSpace(out))
}

// 落点决定初始化执行后端（纯派发，不需要数据库/集群）。
func TestNewInitBackendPicksByPlacement(t *testing.T) {
	comp := systemcomponent.Component{Id: "nats", ImageParam: "nats_image"}

	hostPlacement := systemcomponent.Placement{
		Kind: systemcomponent.PLACEMENT_HOST, HostPool: "vm-1",
		ServiceManager: systemcomponent.SERVICE_MANAGER_DOCKER_COMPOSE,
		Ports:          map[string]int{"admin_port": 4222},
	}
	backend, err := newInitBackend(context.Background(), hostPlacement, &comp, nil, "", nil)
	if err != nil {
		t.Fatalf("主机落点应能构造后端: %v", err)
	}
	if _, ok := backend.(*hostExecBackend); !ok {
		t.Fatalf("主机落点必须用主机后端，got %T", backend)
	}

	// k8s 落点缺目标单元 ⇒ 明确报错（而不是悄悄用主机后端）
	k8sPlacement := systemcomponent.Placement{Kind: systemcomponent.PLACEMENT_K8S, Namespace: "system"}
	if _, err := newInitBackend(context.Background(), k8sPlacement, &comp, nil, "system", nil); err == nil {
		t.Fatal("k8s 落点缺目标单元时必须报错")
	}
}
