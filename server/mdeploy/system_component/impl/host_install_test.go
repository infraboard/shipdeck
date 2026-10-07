package impl

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/infraboard/shipdeck/server/flow/secret"
	systemcomponent "github.com/infraboard/shipdeck/server/mdeploy/system_component"
)

// 接缝 2 的核心真实验收：**把组件部署到 k8s 之外并确认真的可用**。
//
// 这条测试覆盖的是安装编排里"与落点无关的那一段"：
// 生成计划 → 落地 → 按**组件自己声明的探活方式**等待就绪 → 收回地址。
// 数据库记录、设施登记、隧道跳过属于编排层（接缝 2/4），
// 先把这一段钉住，接线时才有可信的地基。
func TestRunHostInstallCoreDeploysOutsideK8s(t *testing.T) {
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
	params["token"] = "HostInstallCore-Token"
	derived, derr := comp.ResolveParams(params)
	if derr != nil {
		t.Fatalf("参数派生失败: %v", derr)
	}
	placement := systemcomponent.Placement{
		Kind: systemcomponent.PLACEMENT_HOST, HostPool: "127.0.0.1",
		ServiceManager: systemcomponent.SERVICE_MANAGER_DOCKER_COMPOSE,
		Ports:          map[string]int{"admin_port": 34225, "metrics_port": 38225},
	}
	baseDir := t.TempDir()
	// **主机落点也要走密钥引用** ✓：主机上没有「应用配置」那一层，
	// 所以由落地前的装饰器解析（见 host_secret.go ✓）；这里用假取密器把值钉死 ✓。
	hostToken := "HostInstallCore-Token"
	runner := &resolvingHostRunner{
		inner: &LocalDockerHostRunner{BaseDir: baseDir},
		load: func(_ context.Context, name string) (*secret.Secret, error) {
			ins := &secret.Secret{}
			ins.SecretName = name
			ins.SecretValue = hostToken
			return ins, nil
		},
	}
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Minute)
	defer cancel()
	defer func() { _ = runner.Remove(context.Background(), "shipdeck-hosttest-core") }()

	res, err := RunHostInstallCore(ctx, comp, derived, placement, runner, "shipdeck-hosttest-core", 90*time.Second)
	if err != nil {
		t.Fatalf("主机落点安装失败: %v", err)
	}
	if res.Project != "shipdeck-hosttest-core" {
		t.Fatalf("项目名不对: %s", res.Project)
	}
	// 地址必须是"主机+端口"，且端口来自落点分配
	if res.Address != "127.0.0.1:34225" {
		t.Fatalf("地址应为落点分配的主机端口，got %s", res.Address)
	}
	if res.Plan.Files["config/etc_nats_nats-server.conf"] == "" {
		t.Fatal("配置文件应被渲染进计划（含口令的配置文件由执行器写盘）")
	}
	// 落盘内容必须是**解析后的明文** ✓：字面量占位符意味着"容器起来了、口令是占位符"✗
	written, ferr := os.ReadFile(filepath.Join(baseDir, "shipdeck-hosttest-core", "config", "etc_nats_nats-server.conf"))
	if ferr != nil {
		t.Fatalf("读取落盘配置失败: %v", ferr)
	}
	if strings.Contains(string(written), "${secret:") {
		t.Fatalf("主机配置文件里残留了密钥占位符（未被解析）:\n%s", written)
	}
	if !strings.Contains(string(written), hostToken) {
		t.Fatalf("主机配置文件里没有解析后的口令:\n%s", written)
	}
	t.Logf("✅ 组件已在 k8s 之外就绪：project=%s address=%s deploy=%dms ready=%dms",
		res.Project, res.Address, res.DeployMs, res.ReadyMs)

	// 幂等：再执行一次应成功且不报错（Apply 幂等）
	res2, err := RunHostInstallCore(ctx, comp, derived, placement, runner, "shipdeck-hosttest-core", 90*time.Second)
	if err != nil {
		t.Fatalf("重复安装必须幂等成功: %v", err)
	}
	if res2.Address != res.Address {
		t.Fatalf("重复安装地址应一致，got %s", res2.Address)
	}
	t.Logf("✅ 重复安装幂等（地址一致，未重建出第二个实例）")
}

// 探活判据必须取自组件声明（缓存/消息走 TCP，网关/对象存储/密钥库走 HTTP）。
func TestHostReadyProbeFollowsComponentDeclaration(t *testing.T) {
	tcpComp := &systemcomponent.Component{Id: "nats", ProbeKind: "tcp"}
	tcpProbe := hostReadyProbe(tcpComp, "127.0.0.1:1") // 无人监听
	if err := tcpProbe(context.Background()); err == nil {
		t.Fatal("TCP 探活对未监听端口必须失败")
	}
	httpComp := &systemcomponent.Component{Id: "minio", ProbeKind: "http", ProbePath: "/minio/health/live"}
	httpProbe := hostReadyProbe(httpComp, "127.0.0.1:1")
	if err := httpProbe(context.Background()); err == nil {
		t.Fatal("HTTP 探活对未监听端口必须失败")
	}
	// 非法地址必须给出可读错误，而不是 panic
	bad := hostReadyProbe(tcpComp, "no-port")
	if err := bad(context.Background()); err == nil {
		t.Fatal("非法地址必须报错")
	}
}
