package systemcomponent

import (
	"strings"
	"testing"
)

func hostPlacement() Placement {
	return Placement{Kind: PLACEMENT_HOST, HostPool: "vm-pool-1",
		ServiceManager: SERVICE_MANAGER_DOCKER_COMPOSE,
		Ports:          map[string]int{"api": 38200, "metrics": 39100}}
}

// 生成物必须**用落点给的主机端口**（主机端口是落点属性：同机多组件要错开），
// 且落点没给端口时要报错 —— 猜一个端口一定会和主机上别的东西撞车。
func TestRenderComposeUsesPlacementPorts(t *testing.T) {
	comp := Component{Id: "vault", ImageParam: "vault_image",
		Steps: []StepSpec{{Name: "vault", Command: []string{"vault", "server", "-config=/vault/config/vault.hcl"}}}}
	spec := HostSpec{Ports: map[string]int{"api": 8200}, DataDir: "/vault/data"}
	params := Params{"vault_image": "hashicorp/vault:latest"}
	files := []ConfigFileSpec{{MountPath: "/vault/config/vault.hcl", Content: "x"}}

	out, err := RenderCompose(comp, spec, hostPlacement(), params, files, nil)
	if err != nil {
		t.Fatalf("渲染失败: %v", err)
	}
	for _, want := range []string{
		"image: \"hashicorp/vault:latest\"",
		"restart: unless-stopped",
		`- "38200:8200"`, // 主机端口来自落点，容器端口来自组件
		`- "./data:/vault/data"`,
		`- "./config/vault_config_vault.hcl:/vault/config/vault.hcl:ro"`,
		"- vault",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("生成物缺少 %q\n---\n%s", want, out)
		}
	}
	// 多余的端口（落点有、组件没有）不应出现
	if strings.Contains(out, "39100") {
		t.Fatalf("不应把落点上无关的端口写进该服务:\n%s", out)
	}

	// 落点没有分配端口 ⇒ 必须报错
	noPorts := hostPlacement()
	noPorts.Ports = map[string]int{"other": 1}
	if _, err := RenderCompose(comp, spec, noPorts, params, files, nil); err == nil {
		t.Fatal("落点未分配该端口时必须报错（不能猜端口）")
	}
	// 非主机落点不得走 compose 渲染
	k8s := Placement{Kind: PLACEMENT_K8S, Namespace: "system"}
	if _, err := RenderCompose(comp, spec, k8s, params, files, nil); err == nil {
		t.Fatal("k8s 落点不应渲染 compose")
	}
	// 镜像缺失必须报错
	if _, err := RenderCompose(comp, spec, hostPlacement(), Params{}, files, nil); err == nil {
		t.Fatal("缺镜像时必须报错")
	}
}

func TestRenderSystemdUnit(t *testing.T) {
	comp := Component{Id: "redis", ImageParam: "redis_image"}
	spec := HostSpec{Ports: map[string]int{"api": 6379}, DataDir: "/data"}
	sd := hostPlacement()
	sd.ServiceManager = SERVICE_MANAGER_SYSTEMD

	out, err := RenderSystemdUnit(comp, spec, sd, Params{"redis_image": "redis:7.4"})
	if err != nil {
		t.Fatalf("渲染失败: %v", err)
	}
	for _, want := range []string{"Restart=always", "EnvironmentFile=/etc/shipdeck/redis.env",
		"-p 38200:6379", "-v /var/lib/shipdeck/redis:/data", "redis:7.4", "WantedBy=multi-user.target"} {
		if !strings.Contains(out, want) {
			t.Fatalf("单元缺少 %q\n---\n%s", want, out)
		}
	}
	// 服务管理方式不匹配时不得渲染（能力差异必须显式暴露）
	sd.ServiceManager = SERVICE_MANAGER_DOCKER_COMPOSE
	if _, err := RenderSystemdUnit(comp, spec, sd, Params{"redis_image": "redis:7.4"}); err == nil {
		t.Fatal("docker_compose 落点不应渲染 systemd 单元")
	}
}

// 主机形态可从未声明 Host 的组件推导（既有六个组件无需立刻补声明）。
func TestHostSpecForFallback(t *testing.T) {
	comp := Component{Id: "minio", ImageParam: "minio_image"}
	spec, err := HostSpecFor(comp, Params{"admin_port": "9001", "data_port": "9000"})
	if err != nil {
		t.Fatalf("应能推导: %v", err)
	}
	if spec.Ports["admin_port"] != 9001 || spec.Ports["data_port"] != 9000 {
		t.Fatalf("推导端口不对: %+v", spec.Ports)
	}
	if spec.Restart != DefaultHostRestart {
		t.Fatalf("默认重启策略应为 %s，got %s", DefaultHostRestart, spec.Restart)
	}
	// 完全没有端口 ⇒ 必须报错（否则不知道服务开在哪）
	if _, err := HostSpecFor(comp, Params{}); err == nil {
		t.Fatal("没有任何端口时必须报错")
	}
}
