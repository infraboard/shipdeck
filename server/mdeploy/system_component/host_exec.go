package systemcomponent

import (
	"fmt"
	"path"
	"strings"
)

// HostDeployPlan 一次"主机落点部署"的完整内容物。
//
// 它是**可传输的期望状态**：平台生成它，目标机上的执行器（agent）照着落地。
// 之所以把内容全部内联（而不是让目标机去拉清单），是为了让"下发什么"可断言、可审计 ——
// 主机上没有 k8s 那种服务端渲染能力，内容必须在平台侧确定。
type HostDeployPlan struct {
	// Project compose 项目名（也是容器名前缀、工作目录名）。
	Project string
	// Compose 渲染好的 compose 内容。
	Compose string
	// Files 需要写到工作目录下的文件（相对路径 → 内容）。
	Files map[string]string
	// WorkDir 目标机上的工作目录。
	WorkDir string
	// Ports 主机端口（用于回传地址、登记设施）。
	Ports map[string]int
	// ServiceManager 目标机上的托管方式。
	ServiceManager string
}

// BuildHostDeployPlan 生成主机落点的部署计划（纯函数）。
func BuildHostDeployPlan(comp Component, params Params, placement Placement, projectOverride string) (HostDeployPlan, error) {
	pl := placement.Normalize()
	if err := pl.Validate(); err != nil {
		return HostDeployPlan{}, err
	}
	if pl.Kind != PLACEMENT_HOST {
		return HostDeployPlan{}, fmt.Errorf("BuildHostDeployPlan 只用于主机落点，当前是 %s", pl.Kind)
	}

	spec, err := HostSpecFor(comp, params)
	if err != nil {
		return HostDeployPlan{}, err
	}
	if err := spec.Validate(); err != nil {
		return HostDeployPlan{}, err
	}

	project := strings.TrimSpace(projectOverride)
	if project == "" {
		project = ComposeServiceName(comp.Id)
	}

	// 配置文件：按步骤渲染后落到工作目录的 config/ 下（与 compose 的挂载路径一致）
	files := map[string]string{}
	var mountFiles []ConfigFileSpec
	for _, step := range comp.Steps {
		rendered, rerr := comp.RenderConfigFiles(step, params)
		if rerr != nil {
			return HostDeployPlan{}, fmt.Errorf("渲染步骤 %s 的配置失败: %w", step.Name, rerr)
		}
		for _, f := range rendered {
			if strings.TrimSpace(f.MountPath) == "" {
				// 环境变量形态的条目在主机上走 EnvironmentFile（由执行器写），不进 config/
				continue
			}
			content, cerr := f.ResolveContent()
			if cerr != nil {
				return HostDeployPlan{}, fmt.Errorf("解析配置 %s 失败: %w", f.MountPath, cerr)
			}
			name := hostConfigFileName(f)
			if name == "" {
				continue
			}
			files[path.Join("config", name)] = content
			mountFiles = append(mountFiles, f)
		}
	}

	compose, err := RenderCompose(comp, spec, pl, params, mountFiles, nil)
	if err != nil {
		return HostDeployPlan{}, err
	}

	return HostDeployPlan{
		Project:        ComposeServiceName(project),
		Compose:        compose,
		Files:          files,
		WorkDir:        path.Join("/var/lib/shipdeck", ComposeServiceName(project)),
		Ports:          clonePorts(pl.Ports),
		ServiceManager: pl.ServiceManager,
	}, nil
}

func clonePorts(in map[string]int) map[string]int {
	out := make(map[string]int, len(in))
	for k, v := range in {
		out[k] = v
	}
	return out
}

// HostAddress 主机落点上"平台怎么到达这个组件"（纯函数）。
//
// 注意与 k8s 的区别：没有 Service/NodePort，地址就是 **主机 + 端口**；
// 端口选择也必须在落点里显式声明（同机多组件要错开）。
func HostAddress(pl Placement, ports map[string]int, primaryPort string) (string, error) {
	p := pl.Normalize()
	if p.Kind != PLACEMENT_HOST {
		return "", fmt.Errorf("HostAddress 只用于主机落点")
	}
	host := strings.TrimSpace(p.HostPool)
	port := ports[primaryPort]
	if port <= 0 {
		return "", fmt.Errorf("主机落点缺少主端口 %q 的分配", primaryPort)
	}
	return fmt.Sprintf("%s:%d", host, port), nil
}
