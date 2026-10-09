package facility

import "strings"

// 系统组件「受管设施」标签 —— **唯一来源** ✓。
//
// 由系统组件安装流程在登记设施时写入（写入方见 `server/mdeploy/system_component/impl` ✓），
// 平台其余地方一律从这里引用 ✓ —— 不再各写一份字面量 ✗（值一旦漂移一次，
// "受管"识别会**静默失效** ✗：既丢接管语义，也会让"网关是否在集群内"判错 ✗）。
const (
	// LabelManagedComponent 标记该设施由哪个系统组件管理（例：apisix-gateway）。
	// 重新安装时的「接管语义」也靠它：标签在且等于组件 id ⇒ 平台管理、可更新；
	// 否则视为人工登记/已接管，**只报告不覆盖**（决策 D2）。
	LabelManagedComponent = "shipdeck.io/managed-component"
	// LabelManagedByInstall 记录最近一次创建它的安装记录 Id。
	LabelManagedByInstall = "shipdeck.io/managed-by-install"
	// LabelManagedAddressDigest 记录**平台自己上次写入的地址摘要**（标签值限 63 字符，故用摘要）。
	// 靠它才能准确判断"地址被人改过"：单看地址变化无法区分
	// 「人工接管」与「这次安装确实换了暴露方式」。
	LabelManagedAddressDigest = "shipdeck.io/managed-address-digest"
)

// ManagedByComponent 设施是否由**系统组件安装流程**登记（纯函数 ✓，便于单测 ✓）。
//
// 它的用途不止"接管判断" ✓：`deployunit.GatewayPlacementInCluster` 用它回答
// "该环境的网关是否与业务负载同集群" ✓ —— 因为系统组件**只能装到某个环境的集群里** ✓，
// 安装流程据此打标签 ✓ ⇒ 带标签的网关**必然**运行在该环境的集群内 ✓，
// 与平台**用什么通道**访问它（port_forward 隧道 / cluster_ip / node_port ✓）无关 ✗。
func ManagedByComponent(f *Facility) bool {
	if f == nil {
		return false
	}
	return strings.TrimSpace(f.Labels[LabelManagedComponent]) != ""
}
