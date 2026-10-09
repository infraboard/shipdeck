package deployunit

import (
	"strings"

	"sigs.k8s.io/yaml"
)

// renderedServiceDoc 只取我们**回写记录**要用的字段（名字 ✓ + 第一个端口 ✓）。
//
// 刻意**不用** `corev1.Service` ✓：这是领域层的纯计算 ✓，不该把 k8s 类型带进来 ✗。
type renderedServiceDoc struct {
	Metadata struct {
		Name      string `json:"name"`
		Namespace string `json:"namespace"`
	} `json:"metadata"`
	Spec struct {
		Type  string `json:"type"`
		Ports []struct {
			Name       string `json:"name"`
			Port       int    `json:"port"`
			TargetPort int    `json:"targetPort"`
			Protocol   string `json:"protocol"`
		} `json:"ports"`
	} `json:"spec"`
}

// SyncServiceRecordFromRender 把**平台自己渲染出来的 Service** 回写到单元记录
// （`kind_spec.deployment_name` ✓ + `exposure.ports` ✓），返回是否有改动（幂等 ✓）。
//
// 为什么必须有（真实卡点 ✓，见 `docs/APISIX_K8S_MIGRATION.md` §4.1 / `docs/OPEN_ITEMS.md` A33 ✓）：
// 多槽泳道的正式槽（`release_shape=multi_slot` ✓）记录里**没有** `kind_spec.deployment_name` ✗、
// 也没有 `exposure.ports` ✗，而 `UnitServiceEndpoint` 是**保守**判据 ✓（缺一个就 `ok=false` ✓）
// ⇒ 它的 `backend_ref` **永远**推不出来 ✗ ⇒ 网关一直发到**已失效的 NodePort** ✗。
// 更糟的是"重新部署一次就会好"对它们**不成立** ✗ ——
// `kind_spec` 只在**单元声明了清单**时对齐 ✓、`exposure.ports` 只在**创建**时写入 ✓
// ⇒ 记录空则**永远空** ✗（没有任何一处"把渲染结果写回" ✗）。
//
// 为什么**解析渲染产物**而不是重算一遍（关键 ✓）：
// "Service 长什么样"本来就由 `renderServiceYAML` **唯一**决定 ✓
// ⇒ 把它解析回来 ⇒ 记录与渲染**不可能分叉** ✓（曾经分叉过：平台渲染时端口回落 80 ✓，
// 而推导时**拒绝**认这个 80 ✗ ⇒ "Service 是 80、网关发到 30101" ✗）。
// 将来改渲染规则也不会漏改这里 ✓。
//
// 何时**不**回写（保守 ✓）：
//   - `exposure` 没开 ✓ ⇒ 平台**没有**发布 Service ⇒ 一个字都不写 ✗；
//   - 渲染产物解析不出名字/端口 ✓ ⇒ 不写 ✗（宁可留"记录太薄"的显式状态 ✓）。
//
// ⚠️ 只回写**名字 + 端口**，**不动** `exposure.type` ✓（那由网关位置唯一决定 ✓，见 `slot_exposure.go` ✓），
// 也**不记** `node_port` ✓（那是 k8s 分配的 ✓，平台本机拿不到 ✓ ⇒ 集群外网关仍按"推不出"保守处理 ✓）。
//
// 只补**空**的 `deployment_name` ✓、**从不覆盖**已显式记录的名字 ✗ ——
// "清单即真相"（`syncWorkloadNamesFromManifests` ✓）优先级更高 ✓：声明了清单的单元，
// 它的 Deployment 名以清单为准 ✓，平台渲染出的 **Service** 名可能与之不同 ✗
// ⇒ 用 Service 名覆盖会把实例观测带偏 ✗（`k8s_deployment.go` 已为这种不一致打过告警 ✓）。
// 名字**空**时补 `unit.Name` 与旧的兜底语义**完全等价** ✓（`WorkloadName` 的回落 ✓）⇒ 只是把隐式变显式 ✓。
func SyncServiceRecordFromRender(u *DeployUnit) bool {
	if u == nil || u.Platform != PLATFORM_K8S || !u.Exposure.Enabled {
		return false
	}
	doc, err := parseRenderedService(renderServiceYAML(u))
	if err != nil {
		return false
	}
	name := strings.TrimSpace(doc.Metadata.Name)
	if name == "" || len(doc.Spec.Ports) == 0 || doc.Spec.Ports[0].Port <= 0 {
		return false
	}

	changed := false
	if strings.TrimSpace(kindSpecString(u, KindSpecDeploymentName)) == "" {
		SetWorkloadName(u, name)
		changed = true
	}

	port := doc.Spec.Ports[0]
	next := ExposurePort{
		Name:       strings.TrimSpace(port.Name),
		Port:       port.Port,
		TargetPort: port.TargetPort,
		Protocol:   renderedProtocol(port.Protocol),
	}
	if len(u.Exposure.Ports) != 1 || u.Exposure.Ports[0] != next {
		u.Exposure.Ports = []ExposurePort{next}
		changed = true
	}
	return changed
}

// HealServiceRecordsFromRender 对**整组**单元补「渲染真相」✓，返回被补齐的单元 Id ✓（幂等 ✓）。
//
// 网关迁移（`MigrateServiceGateway` ✓）必须在**算计划之前**先补 ✓：
// 记录太薄 ⇒ `ServingBackendRefForUnit` 一个字段都不敢认 ✗ ⇒ 计划只能"保留旧 NodePort" ✗，
// 而"等部署路径顺手补齐"对**卡住的泳道永远不会发生** ✗ —— 实测就是本轮
// 「prod 网关上游一直指向 host.docker.internal:30xxx ⇒ 网关入口不可达」✗（A33 / A40 ✓）。
//
// 为什么放在迁移入口而不是新开一个"重渲染"接口 ✓：
// 迁移的职责本来就是"把记录与网关地址对齐到目标网关所在位置" ✓ ⇒ 补记录是它的**内务** ✓，
// 一职责一入口 ✓（用户重跑一次迁移就收敛 ✓，不需要先"重新部署一次" ✗）。
func HealServiceRecordsFromRender(units []*DeployUnit) []string {
	var healed []string
	for _, u := range units {
		if u == nil {
			continue
		}
		if SyncServiceRecordFromRender(u) {
			healed = append(healed, u.Id)
		}
	}
	return healed
}

func parseRenderedService(yamlText string) (*renderedServiceDoc, error) {
	doc := &renderedServiceDoc{}
	if err := yaml.Unmarshal([]byte(strings.TrimSpace(yamlText)), doc); err != nil {
		return nil, err
	}
	return doc, nil
}

func renderedProtocol(in string) string {
	p := strings.ToUpper(strings.TrimSpace(in))
	if p == "" {
		return "TCP"
	}
	return p
}
