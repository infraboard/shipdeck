package systemcomponent

import (
	"fmt"
	"sort"
	"strconv"
	"strings"

	"sigs.k8s.io/yaml"

	"github.com/infraboard/shipdeck/server/pkg/kube"
)

// PortMapping 一条端口转发映射（本地监听端口 → 集群内容器端口）。
type PortMapping struct {
	// Name 用途名（admin/data/metrics），用于日志与排障。
	Name       string `json:"name"`
	LocalPort  int    `json:"local_port"`
	RemotePort int    `json:"remote_port"`
}

// PortForwardPlan 让 port_forward 暴露方式真正可用的隧道计划。
//
// 为什么需要它：port_forward 登记的地址是 127.0.0.1:<本地端口>，
// 没有隧道时**探活必然失败** —— 表现为"组件装好了，设施却登记不上"。
type PortForwardPlan struct {
	Namespace   string            `json:"namespace"`    // 组件所在的 k8s 命名空间
	ServiceName string            `json:"service_name"` // 入口 Service 名
	Selector    map[string]string `json:"selector"`     // 选 Pod 的标签（取自该 Service 的 selector）
	Mappings    []PortMapping     `json:"mappings"`
}

// Key 隧道身份：同一环境 + 命名空间 + 入口 Service 只应有一条隧道组。
func (p PortForwardPlan) Key(environmentId string) string {
	return strings.Join([]string{
		strings.TrimSpace(environmentId),
		strings.TrimSpace(p.Namespace),
		strings.TrimSpace(p.ServiceName),
	}, "|")
}

// LocalPorts 按名字取本地端口（缺失返回 0）。
func (p PortForwardPlan) LocalPorts() map[string]int {
	out := map[string]int{}
	for _, m := range p.Mappings {
		out[m.Name] = m.LocalPort
	}
	return out
}

// PlanPortForwards 从安装记录推导需要哪些隧道（纯函数，便于单测）。
//
// 返回 nil 表示**该安装不需要隧道**（不是错误）：
// 只有 port_forward 模式才需要；其它模式自己有可达地址。
//
// 入口 Service 的判定标准是「端口里含 Admin 端口」—— 与 node_port 模式下
// 挑入口单元用的是同一条判据（否则会把 etcd 这类内部 Service 当成入口）。
func PlanPortForwards(rec *InstallRecord) (*PortForwardPlan, error) {
	if rec == nil {
		return nil, nil
	}
	params := Params(rec.Params)
	if EXPOSURE_MODE(strings.TrimSpace(params["exposure_mode"])) != EXPOSURE_PORT_FORWARD {
		return nil, nil
	}
	ns := strings.TrimSpace(params["namespace"])
	if ns == "" {
		return nil, fmt.Errorf("安装记录 %s 缺少 namespace，无法规划端口转发", rec.Id)
	}

	adminPort := paramPort(params, "admin_port", DefaultAdminPort)
	entry, err := findEntryServiceDoc(rec.Snapshot, adminPort)
	if err != nil {
		return nil, fmt.Errorf("安装记录 %s: %w", rec.Id, err)
	}

	mappings := make([]PortMapping, 0, 3)
	for _, item := range []struct {
		name       string
		localParam string
		remote     int
	}{
		{"admin", "local_admin_port", adminPort},
		{"data", "local_data_port", paramPort(params, "data_port", DefaultDataPort)},
		{"metrics", "local_metrics_port", paramPort(params, "metrics_port", DefaultMetricsPort)},
	} {
		local := parseIntDefault(params[item.localParam], defaultLocalPort(item.name))
		if local <= 0 || item.remote <= 0 {
			continue
		}
		// 远端端口必须真实存在于入口 Service：否则会建出一条指向没人监听的端口的多余隧道
		// （网关有三个端口、对象存储只有两个，不能按同一套默认值臆造）
		if !entry.ports[item.remote] {
			continue
		}
		mappings = append(mappings, PortMapping{Name: item.name, LocalPort: local, RemotePort: item.remote})
	}
	if len(mappings) == 0 {
		return nil, fmt.Errorf("安装记录 %s 没有可用的本地端口参数，无法建立端口转发", rec.Id)
	}
	sort.Slice(mappings, func(i, j int) bool { return mappings[i].LocalPort < mappings[j].LocalPort })

	return &PortForwardPlan{
		Namespace:   ns,
		ServiceName: entry.name,
		Selector:    entry.selector,
		Mappings:    mappings,
	}, nil
}

func defaultLocalPort(name string) int {
	switch name {
	case "admin":
		return 29180
	case "data":
		return 29080
	case "metrics":
		return 29091
	}
	return 0
}

func paramPort(params Params, key string, fallback int) int {
	if v := parseIntDefault(params[key], fallback); v > 0 {
		return v
	}
	return fallback
}

func parseIntDefault(raw string, fallback int) int {
	v, err := strconv.Atoi(strings.TrimSpace(raw))
	if err != nil || v <= 0 {
		return fallback
	}
	return v
}

type serviceDoc struct {
	name     string
	selector map[string]string
	// ports 该 Service 真实暴露的端口集合（远端端口只允许取自这里）
	ports map[int]bool
}

// findEntryServiceDoc 在安装快照里找出「对外入口」Service（端口含 Admin 端口）。
func findEntryServiceDoc(specs []UnitSpec, adminPort int) (*serviceDoc, error) {
	candidates := []*serviceDoc{}
	for _, spec := range specs {
		for _, doc := range spec.Manifests {
			if kube.NormalizeManifestKind(doc.Kind) != kube.ManifestKindService {
				continue
			}
			var parsed struct {
				Metadata struct {
					Name string `json:"name"`
				} `json:"metadata"`
				Spec struct {
					Selector map[string]string `json:"selector"`
					Ports    []struct {
						Port       int `json:"port"`
						TargetPort any `json:"targetPort"`
					} `json:"ports"`
				} `json:"spec"`
			}
			if err := yaml.Unmarshal([]byte(doc.YAML), &parsed); err != nil {
				return nil, fmt.Errorf("解析 Service 清单失败: %w", err)
			}
			name := strings.TrimSpace(parsed.Metadata.Name)
			if name == "" {
				continue
			}
			hasAdmin := false
			for _, p := range parsed.Spec.Ports {
				if p.Port == adminPort {
					hasAdmin = true
				}
				// targetPort 可能是数字或名字，这里只认数字形式
				if tp, ok := p.TargetPort.(float64); ok && int(tp) == adminPort {
					hasAdmin = true
				}
			}
			if !hasAdmin {
				continue
			}
			portSet := map[int]bool{}
			for _, p := range parsed.Spec.Ports {
				if p.Port > 0 {
					portSet[p.Port] = true
				}
				if tp, ok := p.TargetPort.(float64); ok && int(tp) > 0 {
					portSet[int(tp)] = true
				}
			}
			candidates = append(candidates, &serviceDoc{name: name, selector: parsed.Spec.Selector, ports: portSet})
		}
	}
	if len(candidates) == 0 {
		return nil, fmt.Errorf("快照里没有找到端口含 %d 的 Service（无法确定入口）", adminPort)
	}
	if len(candidates) > 1 {
		names := make([]string, 0, len(candidates))
		for _, c := range candidates {
			names = append(names, c.name)
		}
		sort.Strings(names)
		return nil, fmt.Errorf("快照里有多个 Service 含端口 %d（%s），无法唯一定位入口", adminPort, strings.Join(names, ", "))
	}
	return candidates[0], nil
}
