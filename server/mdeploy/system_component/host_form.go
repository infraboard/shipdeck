package systemcomponent

import (
	"fmt"
	"sort"
	"strings"
)

// HostSpec 组件在"主机落点"上的运行形态。
//
// 为什么不直接复用小区的 k8s 清单：清单里大量是 k8s 专有语义
// （Service / PVC / 各类探针 / ConfigMap 挂载），主机上对应的是
// 端口占用、卷目录、进程托管方式 —— **同源但不同形**。
// 所以声明一份不含平台语义的描述，由各自渲染器生成目标形态；
// 主机路径也就不会"读到 k8s 的字段却没人发现"。
type HostSpec struct {
	// Ports 端口名 → 容器内端口（**主机端口由 Placement.Ports 决定**，
	// 因为同一台主机上多个组件必须错开端口，这是落点属性而不是组件属性）。
	Ports map[string]int
	// DataDir 容器内数据目录（会挂到主机的持久化目录）。
	DataDir string
	// ConfigDir 容器内配置文件所在目录（配置文件逐个挂载进去）。
	ConfigDir string
	// Restart 重启策略：compose 用 unless-stopped，systemd 用 always。
	Restart string
}

const (
	// DefaultHostRestart 默认重启策略（主机上进程挂了要能自己起来）。
	DefaultHostRestart = "unless-stopped"
	// DefaultHostSystemdRestart systemd 的重启策略写法。
	DefaultHostSystemdRestart = "always"
)

// HostSpecFor 取组件的主机形态声明。
//
// 未声明时按"可从 k8s 步骤推导"的保守默认生成：
// 端口取组件声明的 admin/data/metrics 端口，数据目录留空（不持久化）。
// 这样已装好的六个组件不需要立刻补声明，也能在主机上跑起来验证链路。
func HostSpecFor(comp Component, params Params) (HostSpec, error) {
	if comp.Host != nil {
		return comp.Host.Normalize(), nil
	}
	spec := HostSpec{Restart: DefaultHostRestart, Ports: map[string]int{}}
	for _, key := range []string{"admin_port", "data_port", "metrics_port"} {
		if v := strings.TrimSpace(params[key]); v != "" {
			var port int
			if _, err := fmt.Sscanf(v, "%d", &port); err == nil && port > 0 {
				spec.Ports[key] = port
			}
		}
	}
	if len(spec.Ports) == 0 {
		return spec, fmt.Errorf("组件 %s 未声明主机形态，且安装参数里没有可用端口", comp.Id)
	}
	return spec.Normalize(), nil
}

// Normalize 补齐缺省值（纯函数）。
func (h HostSpec) Normalize() HostSpec {
	out := h
	out.DataDir = strings.TrimSpace(h.DataDir)
	out.ConfigDir = strings.TrimSpace(h.ConfigDir)
	out.Restart = strings.TrimSpace(h.Restart)
	if out.Restart == "" {
		out.Restart = DefaultHostRestart
	}
	if len(h.Ports) > 0 {
		ports := make(map[string]int, len(h.Ports))
		for k, v := range h.Ports {
			ports[strings.TrimSpace(k)] = v
		}
		out.Ports = ports
	}
	return out
}

// Validate 校验主机形态是否可落地。
func (h HostSpec) Validate() error {
	n := h.Normalize()
	if len(n.Ports) == 0 {
		return fmt.Errorf("主机形态必须声明至少一个端口")
	}
	for name, port := range n.Ports {
		if name == "" {
			return fmt.Errorf("主机形态存在空端口名")
		}
		if port <= 0 || port > 65535 {
			return fmt.Errorf("主机形态端口 %s=%d 不合法", name, port)
		}
	}
	return nil
}

// PortBindings 计算"主机端口 → 容器端口"的映射（纯函数）。
//
// 主机端口必须来自落点（Placement.Ports）而不是组件：
// 同一台主机上跑多个组件时，端口是否冲突只有落点知道。
// 落点没给的端口**直接报错**，不猜一个 —— 猜出来的端口会与主机上别的东西撞车。
func PortBindings(h HostSpec, p Placement) (map[string]PortBinding, error) {
	spec := h.Normalize()
	pl := p.Normalize()
	out := map[string]PortBinding{}
	for name, containerPort := range spec.Ports {
		hostPort, ok := pl.Ports[name]
		if !ok || hostPort <= 0 {
			return nil, fmt.Errorf("落点未分配主机端口 %q（容器端口 %d）：主机落点必须显式声明所有端口", name, containerPort)
		}
		out[name] = PortBinding{Host: hostPort, Container: containerPort}
	}
	return out, nil
}

// PortBinding 一条端口映射。
type PortBinding struct {
	Host      int
	Container int
}

// RenderCompose 把组件渲染成 docker compose 文件（纯函数）。
//
// 为什么纯函数：渲染结果可以被断言、被 `docker compose config` 校验，
// 也就能在没有主机的情况下先把"生成物是否正确"测住 ——
// 等到真机部署时，出问题的一定是环境而不是生成物。
func RenderCompose(comp Component, h HostSpec, p Placement, params Params, files []ConfigFileSpec, rendered map[string]string) (string, error) {
	spec := h.Normalize()
	if err := spec.Validate(); err != nil {
		return "", err
	}
	pl := p.Normalize()
	if pl.Kind != PLACEMENT_HOST {
		return "", fmt.Errorf("RenderCompose 只用于主机落点，当前是 %s", pl.Kind)
	}
	bindings, err := PortBindings(spec, pl)
	if err != nil {
		return "", err
	}
	image := strings.TrimSpace(params[comp.ImageParam])
	if image == "" {
		return "", fmt.Errorf("组件 %s 的主机形态缺少镜像（参数 %s）", comp.Id, comp.ImageParam)
	}

	var b strings.Builder
	serviceName := ComposeServiceName(comp.Id)
	fmt.Fprintf(&b, "# 由 ShipDeck 生成：组件 %s 的主机落点（%s）\n", comp.Id, pl.ServiceManager)
	b.WriteString("services:\n")
	fmt.Fprintf(&b, "  %s:\n", serviceName)
	fmt.Fprintf(&b, "    image: %s\n", quoteYAML(image))
	fmt.Fprintf(&b, "    restart: %s\n", spec.Restart)
	fmt.Fprintf(&b, "    container_name: %s\n", quoteYAML(serviceName))

	// 端口：主机端口来自落点
	names := make([]string, 0, len(bindings))
	for name := range bindings {
		names = append(names, name)
	}
	sort.Strings(names)
	b.WriteString("    ports:\n")
	for _, name := range names {
		bd := bindings[name]
		fmt.Fprintf(&b, "      - %q\n", fmt.Sprintf("%d:%d", bd.Host, bd.Container))
	}

	// 卷：数据目录 + 配置文件（逐个挂载，保持与 k8s 一致的文件形态）
	b.WriteString("    volumes:\n")
	if spec.DataDir != "" {
		fmt.Fprintf(&b, "      - %q\n", "./data:"+spec.DataDir)
	}
	for _, f := range files {
		rel := hostConfigFileName(f)
		if rel == "" {
			continue
		}
		mode := strings.TrimSpace(f.FileMode)
		mount := "./config/" + rel + ":" + f.MountPath
		if mode != "" {
			mount += ":ro"
		} else {
			mount += ":ro"
		}
		fmt.Fprintf(&b, "      - %q\n", mount)
	}

	// 命令（显式给出，避免不同镜像默认 entrypoint 差异）
	if cmd := composeCommand(comp, rendered); len(cmd) > 0 {
		b.WriteString("    command:\n")
		for _, c := range cmd {
			fmt.Fprintf(&b, "      - %s\n", quoteYAML(c))
		}
	}
	return b.String(), nil
}

// RenderSystemdUnit 把组件渲染成 systemd 单元（纯函数）。
//
// systemd 不支持任意文件挂载，所以：
//   - 配置文件由 agent **写到目标路径**（不由 systemd 参与）；
//   - 环境变量走 EnvironmentFile（systemd 原生支持的那一种）。
//
// 这也是 Placement.SupportsConfigFiles 会对 systemd 返回 false 的原因：
// 能力差异必须显式暴露，而不是渲染出一个做不到的单元。
func RenderSystemdUnit(comp Component, h HostSpec, p Placement, params Params) (string, error) {
	spec := h.Normalize()
	if err := spec.Validate(); err != nil {
		return "", err
	}
	pl := p.Normalize()
	if pl.Kind != PLACEMENT_HOST {
		return "", fmt.Errorf("RenderSystemdUnit 只用于主机落点，当前是 %s", pl.Kind)
	}
	if pl.ServiceManager != SERVICE_MANAGER_SYSTEMD {
		return "", fmt.Errorf("服务管理方式是 %s，不应渲染 systemd 单元", pl.ServiceManager)
	}
	image := strings.TrimSpace(params[comp.ImageParam])
	if image == "" {
		return "", fmt.Errorf("组件 %s 缺少镜像（参数 %s）", comp.Id, comp.ImageParam)
	}

	var b strings.Builder
	fmt.Fprintf(&b, "# 由 ShipDeck 生成：组件 %s 的 systemd 单元\n", comp.Id)
	b.WriteString("[Unit]\n")
	fmt.Fprintf(&b, "Description=ShipDeck system component %s\n", comp.Id)
	b.WriteString("After=network-online.target\n\n")
	b.WriteString("[Service]\n")
	fmt.Fprintf(&b, "Restart=%s\n", DefaultHostSystemdRestart)
	fmt.Fprintf(&b, "EnvironmentFile=/etc/shipdeck/%s.env\n", comp.Id)
	// 容器化启动：systemd 只管进程，运行时仍是 docker（主机上最常见的形态）
	fmt.Fprintf(&b, "ExecStartPre=-/usr/bin/docker rm -f %s\n", comp.Id)
	fmt.Fprintf(&b, "ExecStart=/usr/bin/docker run --rm --name %s --env-file /etc/shipdeck/%s.env", comp.Id, comp.Id)
	names := make([]string, 0, len(spec.Ports))
	for name := range spec.Ports {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		hostPort, ok := pl.Ports[name]
		if !ok || hostPort <= 0 {
			return "", fmt.Errorf("落点未分配主机端口 %q：主机落点必须显式声明所有端口", name)
		}
		fmt.Fprintf(&b, " -p %d:%d", hostPort, spec.Ports[name])
	}
	if spec.DataDir != "" {
		fmt.Fprintf(&b, " -v /var/lib/shipdeck/%s:%s", comp.Id, spec.DataDir)
	}
	fmt.Fprintf(&b, " %s\n", image)
	b.WriteString("ExecStop=/usr/bin/docker stop " + comp.Id + "\n\n")
	b.WriteString("[Install]\nWantedBy=multi-user.target\n")
	return b.String(), nil
}

// ComposeServiceName compose 的服务名（也是容器名）：只允许 [a-z0-9_-]。
//
// 导出：主机侧执行初始化步骤时要按同一规则定位容器，两处规则必须唯一。
func ComposeServiceName(id string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(strings.TrimSpace(id)) {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9', r == '-', r == '_':
			b.WriteRune(r)
		default:
			b.WriteRune('-')
		}
	}
	return b.String()
}

// hostConfigFileName 配置文件在主机上的相对路径：由挂载点路径推导，避免重名。
func hostConfigFileName(f ConfigFileSpec) string {
	path := strings.TrimSpace(f.MountPath)
	if path == "" {
		return ""
	}
	path = strings.TrimPrefix(path, "/")
	path = strings.ReplaceAll(path, "/", "_")
	return path
}

// composeCommand 组件的启动命令（与 k8s 步骤保持一致，避免两套行为分叉）。
func composeCommand(comp Component, rendered map[string]string) []string {
	for _, step := range comp.Steps {
		if len(step.Command) > 0 {
			return step.Command
		}
	}
	return nil
}

// quoteYAML YAML 字符串最小转义（含特殊字符时加引号）。
func quoteYAML(in string) string {
	if in == "" {
		return `""`
	}
	if strings.ContainsAny(in, ":#{}[],&*?|-<>=!%@`\"'\\ \t") {
		return `"` + strings.ReplaceAll(strings.ReplaceAll(in, `\`, `\\`), `"`, `\"`) + `"`
	}
	return in
}
