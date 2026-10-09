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

// Key 隧道身份 = **同一条本机监听地址 + 同一批网关 Pod**。
//
// 作用域（scope）取的是**物理集群身份**（`clusterproxy.ResolveClusterID` ⇒ `k8s:<host:port>` ✓），
// **不是**环境 id ✗。为什么（2026-10-08 实测 ✓）：一套物理网关会被**多个环境各登记一条**设施
// （平台把设施绑在环境上 ✓，`samePhysicalGatewayFacility` 记的就是这件事 ✓）——
// 若按环境 id 作作用域，同一套网关会被要求建**多条**隧道并抢同一组本机端口 ✗
// ⇒ 第二条必然 `address already in use` ⇒ 后装的那个环境**设施登记不上** ✗
//（表现为"设施还停在环境内 DNS、入口不可达"✓，真实踩到 dev/test ✓）。
// 按集群身份作作用域后，共集群的多个环境**复用同一条**隧道 ✓；
// 不同集群仍然是不同键 ✓（撞同一组本机端口时照样在 `verifyLocalAddressAvailable` 被拦下 ✓，
// 不会静默连到别的集群 ✗）。
//
// 选择器与本地端口也进身份：换一批 Pod / 换一组本机端口都是**另一条隧道**，
// 直接复用会得到"连得通、但连错 Pod/连错端口"的假象
// （真实踩到：启动对账先按旧记录建了 19180 的隧道，随后安装的新计划 29180 被静默忽略 ✗）。
func (p PortForwardPlan) Key(scope string) string {
	parts := []string{
		strings.TrimSpace(scope),
		strings.TrimSpace(p.Namespace),
		strings.TrimSpace(p.ServiceName),
		selectorKey(p.Selector),
	}
	for _, m := range p.Mappings {
		parts = append(parts, fmt.Sprintf("%s=%d>%d", strings.TrimSpace(m.Name), m.LocalPort, m.RemotePort))
	}
	return strings.Join(parts, "|")
}

// selectorKey 选择器的稳定串。
//
// map 遍历无序 ⇒ 直接拼 map 会让**同一个计划**算出不同键（每轮都重建隧道 ✗）。
func selectorKey(sel map[string]string) string {
	if len(sel) == 0 {
		return ""
	}
	keys := make([]string, 0, len(sel))
	for k := range sel {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	out := make([]string, 0, len(keys))
	for _, k := range keys {
		out = append(out, k+"="+sel[k])
	}
	return strings.Join(out, ",")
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
