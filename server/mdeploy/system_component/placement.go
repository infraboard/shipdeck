package systemcomponent

import (
	"fmt"
	"sort"
	"strings"
)

// PLACEMENT_KIND 组件（部署单元）落在哪里。
//
// 背景（决策 D1）：平台自身**先跑在集群外**，也要能装进 k8s。
// 因此"落点"不能等同于 k8s 的 namespace —— 那只是落点的一种。
type PLACEMENT_KIND string

const (
	// PLACEMENT_K8S 落在 k8s 集群（现状；namespace + 集群设施）。
	PLACEMENT_K8S PLACEMENT_KIND = "k8s"
	// PLACEMENT_HOST 落在主机池（集群外的 VM / 物理机）。
	PLACEMENT_HOST PLACEMENT_KIND = "host"
)

// 主机落点上"由谁托管进程"。
const (
	// SERVICE_MANAGER_SYSTEMD 由 systemd 托管（单元文件 + 重启策略）。
	SERVICE_MANAGER_SYSTEMD = "systemd"
	// SERVICE_MANAGER_DOCKER_COMPOSE 由 docker compose 托管（容器化，但不在 k8s 里）。
	SERVICE_MANAGER_DOCKER_COMPOSE = "docker_compose"
)

// 落点参数名（安装参数里显式声明落点的键）。
const (
	ParamPlacementKind = "placement_kind"
	ParamHostPool      = "host_pool"
	ParamServiceMgr    = "service_manager"
)

// Placement 落点：组件"跑在哪"的完整描述。
//
// 为什么值得单独建模：k8s 与主机的**能力集不同** ——
// k8s 有 namespace/Service/ConfigMap 挂载/SPDY 端口转发；
// 主机上没有这些，取而代之的是主机池、进程托管方式、端口占用。
// 把这些差异塞进一个 map[string]string 的参数袋子里，
// 就会出现"k8s 的字段被主机路径读到""两边都填了却没人报错"这类问题。
type Placement struct {
	Kind PLACEMENT_KIND

	// ---- k8s ----
	// Namespace 落在哪个命名空间。
	Namespace string
	// ClusterRef 落在哪套集群设施（一套环境可挂多套同构集群）。
	ClusterRef string

	// ---- host ----
	// HostPool 主机池：一个池 = 一组同构主机（组件在池内选一台或全量分发）。
	HostPool string
	// ServiceManager 主机上由谁托管进程（systemd / docker_compose）。
	ServiceManager string
	// Ports 主机落点的端口分配（同一台主机上多个组件必须错开端口）。
	Ports map[string]int
}

// Normalize 补齐缺省值（纯函数，不改原值）。
func (p Placement) Normalize() Placement {
	out := p
	out.Kind = PLACEMENT_KIND(strings.TrimSpace(string(p.Kind)))
	out.Namespace = strings.TrimSpace(p.Namespace)
	out.ClusterRef = strings.TrimSpace(p.ClusterRef)
	out.HostPool = strings.TrimSpace(p.HostPool)
	out.ServiceManager = strings.TrimSpace(p.ServiceManager)

	if out.Kind == "" {
		// 未声明落点 ⇒ 维持现状语义：按 k8s 处理（历史行为不变）
		out.Kind = PLACEMENT_K8S
	}
	if out.Kind == PLACEMENT_HOST && out.ServiceManager == "" {
		out.ServiceManager = SERVICE_MANAGER_DOCKER_COMPOSE
	}
	if len(p.Ports) > 0 {
		ports := make(map[string]int, len(p.Ports))
		for k, v := range p.Ports {
			ports[strings.TrimSpace(k)] = v
		}
		out.Ports = ports
	}
	return out
}

// Validate 校验落点声明是否自洽（纯函数）。
//
// 关键规则：**两种落点的字段不能混填**。
// 混填时必须报错而不是"挑一个用"—— 静默挑一个会让"我以为装到主机上了，
// 其实装进了集群"这种事发生，而这类误解要到很久以后才被发现。
func (p Placement) Validate() error {
	n := p.Normalize()
	switch n.Kind {
	case PLACEMENT_K8S:
		if n.Namespace == "" {
			return fmt.Errorf("k8s 落点必须指定 namespace")
		}
		if n.HostPool != "" {
			return fmt.Errorf("落点类型是 k8s，但填了 host_pool（%s）：两种落点的字段不能混用", n.HostPool)
		}
		if n.ServiceManager != "" {
			return fmt.Errorf("落点类型是 k8s，但填了 service_manager（%s）：该字段只用于主机落点", n.ServiceManager)
		}
		return nil
	case PLACEMENT_HOST:
		if n.HostPool == "" {
			return fmt.Errorf("主机落点必须指定 host_pool")
		}
		if n.Namespace != "" {
			return fmt.Errorf("落点类型是 host，但填了 namespace（%s）：主机上没有命名空间", n.Namespace)
		}
		if n.ClusterRef != "" {
			return fmt.Errorf("落点类型是 host，但填了 cluster_ref（%s）：该字段只用于 k8s 落点", n.ClusterRef)
		}
		switch n.ServiceManager {
		case SERVICE_MANAGER_SYSTEMD, SERVICE_MANAGER_DOCKER_COMPOSE:
		default:
			return fmt.Errorf("主机落点的 service_manager 不合法：%q（可选 %s / %s）",
				n.ServiceManager, SERVICE_MANAGER_SYSTEMD, SERVICE_MANAGER_DOCKER_COMPOSE)
		}
		if err := validatePorts(n.Ports); err != nil {
			return err
		}
		return nil
	default:
		return fmt.Errorf("未知落点类型 %q（可选 %s / %s）", n.Kind, PLACEMENT_K8S, PLACEMENT_HOST)
	}
}

// validatePorts 主机落点的端口分配必须明确且不冲突。
func validatePorts(ports map[string]int) error {
	if len(ports) == 0 {
		return fmt.Errorf("主机落点必须声明端口分配（ports），否则无法确定服务开在哪个端口")
	}
	used := map[int]string{}
	keys := make([]string, 0, len(ports))
	for k := range ports {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		v := ports[k]
		if k == "" {
			return fmt.Errorf("主机落点存在空的端口名")
		}
		if v <= 0 || v > 65535 {
			return fmt.Errorf("主机落点端口 %s=%d 不合法", k, v)
		}
		if prev, dup := used[v]; dup {
			return fmt.Errorf("主机落点端口冲突：%s 与 %s 都用了 %d", prev, k, v)
		}
		used[v] = k
	}
	return nil
}

// PlacementFromParams 从安装参数推导落点。
//
// 兼容性约定：**未声明落点参数时一律按 k8s 处理**，
// 于是已经装好的组件（apisix/minio/mysql/redis/nats/vault）行为完全不变。
func PlacementFromParams(params Params) (Placement, error) {
	p := Placement{
		Kind:           PLACEMENT_KIND(params[ParamPlacementKind]),
		Namespace:      params["namespace"],
		ClusterRef:     params["k8s_facility_ref"],
		HostPool:       params[ParamHostPool],
		ServiceManager: params[ParamServiceMgr],
	}
	if ports := hostPortsFromParams(params); len(ports) > 0 {
		p.Ports = ports
	}
	if err := p.Validate(); err != nil {
		return p.Normalize(), err
	}
	return p.Normalize(), nil
}

// hostPortsFromParams 收集主机落点用到的端口（约定：以 host_port_ 开头）。
//
// 用前缀而不是固定键名：不同组件的端口语义不同
// （网关 api/admin、数据库 db、缓存 cache…），前缀既通用又不必改组件目录。
func hostPortsFromParams(params Params) map[string]int {
	out := map[string]int{}
	for k, v := range params {
		name := strings.TrimSpace(k)
		if !strings.HasPrefix(name, "host_port_") {
			continue
		}
		field := strings.TrimPrefix(name, "host_port_")
		if field == "" {
			continue
		}
		var port int
		if _, err := fmt.Sscanf(strings.TrimSpace(v), "%d", &port); err != nil {
			continue
		}
		out[field] = port
	}
	return out
}

// SupportsConfigFiles 该落点是否支持"应用配置以文件形态下发"。
//
// k8s 走 ConfigMap/Secret 挂载；主机落点由服务管理方式决定：
// docker compose 支持挂载文件，systemd 只支持 EnvironmentFile（不支持任意文件）。
// 把这个差异显式暴露出来，组件目录才能在安装前提示"该组件不适合这种落点"。
func (p Placement) SupportsConfigFiles() bool {
	n := p.Normalize()
	switch n.Kind {
	case PLACEMENT_K8S:
		return true
	case PLACEMENT_HOST:
		return n.ServiceManager != SERVICE_MANAGER_SYSTEMD
	default:
		return false
	}
}
