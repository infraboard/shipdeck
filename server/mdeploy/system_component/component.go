// Package systemcomponent 定义「系统组件」：shipdeck 自身依赖的组件（网关等），
// 用平台现成的部署能力安装、升级、回滚。
//
// 形态（见 docs/SYSTEM_COMPONENT_INSTALL.md §8）：
//
//	内置应用 shipdeck-system
//	  └─ 每个工作负载一个服务 + 一个部署单元
//
// 本包只做两件事里的第一件：**参数 → 单元清单/镜像** 的模板化。
// 安装编排（顺序 / 健康门禁 / 失败回滚）与 facility 自动登记不在这里。
package systemcomponent

import (
	"embed"
	"fmt"
	"regexp"
	"sort"
	"strings"

	"github.com/infraboard/shipdeck/server/pkg/kube"
)

// 整个 catalog 目录一起嵌入：新增组件时只需放文件，不必再改这一行
// （真实踩到：只嵌了 catalog/apisix，新组件报"file does not exist"）。
//
//go:embed catalog
var catalogFS embed.FS

// ParamSpec 安装时需要填的一个参数。
type ParamSpec struct {
	Name        string `json:"name" description:"参数名（清单里用 ${大写} 引用）"`
	DisplayName string `json:"display_name,omitempty"`
	Description string `json:"description,omitempty"`
	Default     string `json:"default,omitempty"`
	Required    bool   `json:"required,omitempty" description:"没有默认值且必须由安装方提供"`
	// Options 可选值：非空表示这是个枚举参数，界面应渲染成下拉选择。
	//
	// 为什么放进参数元数据而不是让界面特判：界面特判意味着"新增一个枚举参数
	// 就得改一次前端"；放这里则安装方看到的表单永远和平台能力一致。
	Options []string `json:"options,omitempty" description:"可选值（非空表示枚举）"`
}

// Params 安装参数。
type Params map[string]string

// StepSpec 组件的一个安装步骤，对应一个部署单元。
// EnvSpec 步骤的环境变量条目 ✓。
//
// 为什么需要它（用户指出的问题 ✓）：敏感值**不该当"文件"下发** ✗，而应作为
// **环境变量条目 + 密钥引用**（value_mode=secret ✓ + secret_name ✓）下发 ✓，
// 密钥本身在**密钥管理（/ops/secrets）**里维护 ✓ ⇒ 配置块里只有 1 个配置文件 ✓✓。
type EnvSpec struct {
	// Key 环境变量名 ✓
	Key string
	// SecretName 引用的密钥名（在密钥管理里 ✓）；非空即 value_mode=secret ✓
	SecretName string
	// Remark 用途说明 ✓
	Remark string
}

type StepSpec struct {
	// Command 容器启动命令（主机形态渲染 compose/systemd 时使用；
	// k8s 形态的命令已经写在清单里，这里保持同一份语义以免两套行为分叉）。
	Command     []string `json:"command,omitempty" description:"容器启动命令"`
	Name        string   `json:"name" description:"单元名（组件内唯一，也是集群里的工作负载名前缀）"`
	DisplayName string   `json:"display_name,omitempty"`
	ServiceName string   `json:"service_name" description:"归属的内置服务名（部署单元强制要求 service_id）"`
	// Order 越小越先安装。etcd 这种存储依赖必须排在网关之前。
	Order int `json:"order"`
	// ManifestFile catalog 内的相对路径（相对本包目录）。
	ManifestFile string `json:"manifest_file"`
	// ImageParam 该步骤的镜像来自哪个参数；空则用组件级的 ImageParam。
	// 必须支持按步骤指定：一个组件里不同工作负载用不同镜像是常态
	// （网关 = apisix 镜像 + etcd 镜像），组件级一个镜像会把 etcd 跑成 apisix。
	ImageParam string `json:"image_param,omitempty"`
	// ConfigFiles 该步骤要下发的配置文件（走「应用配置」，不是清单里的 ConfigMap）。
	ConfigFiles []ConfigFileSpec `json:"config_files,omitempty"`
	// EnvEntries 该步骤的环境变量条目 ✓（敏感值走**密钥引用** ✓，
	// 密钥在 /ops/secrets 管理 ✓）⇒ 配置块只含**配置文件** ✓。
	EnvEntries []EnvSpec `json:"env_entries,omitempty" description:"环境变量条目（可引用密钥）"`
	// HealthGate 该步骤的就绪判据（如 Deployment 就绪），交给安装编排执行。
	HealthGate string `json:"health_gate,omitempty"`
	// Entry 是否本组件的**对外入口**步骤 ✓（决定设施地址用哪个 Service ✓）。
	//
	// 为什么必须显式声明（真实缺陷 ✓，2026-10-07 ✓）：
	// 入口此前是"**按 Service 类型匹配暴露方式**"猜出来的 ✗ ——
	// 网关有 `etcd` 与 `apisix` 两个 Service ✓，而 `cluster_ip` 模式下**两者类型都是 ClusterIP** ✗
	// ⇒ 猜中了 **etcd** ✗ ⇒ 设施地址被登记成 `http://etcd.shipdeck-gateway.svc:29180` ✗。
	// 该缺陷在 `port_forward` 模式下**看不出来** ✗（那种模式的地址里不含 Service 名 ✓）
	// ⇒ 一直潜伏到"网关进集群（cluster_ip）"这一次才暴露 ✓。
	Entry bool `json:"entry,omitempty" description:"是否组件的对外入口步骤（决定设施地址用哪个 Service）"`
}

// Component 组件定义。
type Component struct {
	Id          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	AppName     string `json:"app_name" description:"归属的内置应用名（单元强制要求 app_id）"`
	ImageParam  string `json:"image_param" description:"工作负载镜像来自哪个参数"`
	// FacilityKind 安装成功后要登记的设施类型（如 gateway）；空表示该组件不产出设施。
	FacilityKind string `json:"facility_kind,omitempty" description:"产出设施的 kind，空=不登记"`
	// CredentialParam 该组件的凭证取自哪个安装参数（如 admin_key / root_password / password）。
	//
	// 现在它只是**首次创建密钥的种子** ✓：安装时由 `ensureComponentCredentialSecret`
	// 把该参数的值落成密钥 ✓，之后配置与设施登记都只认密钥 ✓
	//（密钥已存在就复用 ⇒ 轮换在密钥管理里做 ✓）。
	//
	// 数据驱动：通用设施驱动据此取凭证，不必为每个组件写一个分支
	// （真实场景：缓存/消息/注册中心各有各的凭证参数名）。
	CredentialParam string `json:"credential_param,omitempty" description:"凭证参数名（首次创建密钥的种子）"`
	// CredentialSecretName 该组件的凭证取自**哪个密钥**（密钥管理 /ops/secrets ✓）。
	//
	// 为什么需要它（真实缺口 ✓）：敏感值已统一移入**密钥管理** ✓，
	// 但设施登记原来只从**安装参数**取凭证 ✗ ⇒ 值移走后登记拿不到 ⇒ 跳过登记 ✗
	//（真实踩到：agent 的 kind=agent 设施一直不出现 ✓）。
	// 声明本字段后，登记时改为**从密钥取密** ✓（走 AccessPolicy 强制的取密接口 ✓），
	// 于是平台记录里**也不会出现明文凭证** ✓✓。
	//
	// 名字必须是**固定名**（见本文件顶部密钥名常量 ✓），且与配置文件里
	// `${secret:<名>}` 的引用**完全一致**（由不变量用例守住 ✓）。
	CredentialSecretName string `json:"credential_secret_name,omitempty" description:"凭证来源密钥名（密钥管理）"`
	// CredentialMetadata 凭证密钥的**附加字段**（metadata key → 安装参数名）。
	//
	// 为什么需要：有些组件的凭证是**一对**（对象存储的 access_key + secret_key ✓），
	// 而一个密钥只有一个值 ⇒ 主值放 `secret_value` ✓、其余放 `metadata` ✓，
	// 模板里用 `${secret:<名>.metadata.<key>}` 引用 ✓
	//（与 agent 的 `${secret:shipdeck_agent_key.metadata.agent_id}` 同一约定 ✓）。
	CredentialMetadata map[string]string `json:"credential_metadata,omitempty" description:"凭证密钥附加元数据（metadata key → 参数名）"`
	// Outbound 该组件**主动外拨**回连平台（如集群内 agent ✓）⇒ **平台无需入向到达它** ✓。
	//
	// 为什么需要这个概念：多数组件的地址是"平台要连过去"（网关/DB/缓存 ✓），
	// 但 agent 相反 ✓ —— 它的价值就在于"平台进不去集群内部" ✓✓。
	// 于是暴露方式（exposure_mode/Service 类型）对它**不适用** ✗，
	// 相关不变量应**跳过**而不是硬套 ✗（真实踩到：不变量用例直接报"平台将无法到达网关" ✓）。
	Outbound bool `json:"outbound,omitempty" description:"主动外拨，平台无需入向到达"`

	// ProbeKind 探活方式：tcp（默认，数据库/缓存/消息）/ http。/minio/health/live 这类走 http。
	ProbeKind string `json:"probe_kind,omitempty" description:"探活方式 tcp|http"`
	// ProbePath ProbeKind=http 时的探活路径。
	ProbePath string `json:"probe_path,omitempty" description:"HTTP 探活路径"`
	// Host 组件在"主机落点"上的运行形态（k8s 之外）。
	//
	// 未声明时由 HostSpecFor 从安装参数保守推导（端口取 admin/data/metrics），
	// 于是既有的六个组件不必立刻补声明也能在主机上验证链路。
	Host *HostSpec `json:"host,omitempty" description:"主机落点运行形态"`
	// InitSteps 部署就绪后要执行的初始化步骤（Vault init/unseal 这类）。
	//
	// 放在组件上而不是某个步骤上：初始化是**组件级**的语义
	// （"这个组件现在可用了吗"），而 StepName 指明要在哪个工作负载里执行。
	InitSteps []InitSpec `json:"init_steps,omitempty" description:"部署后初始化步骤"`
	// DeriveParams 由已解析参数推导额外占位符（例：service_type ← exposure_mode）。
	// 刻意不放进 Params：用户不该直接填，否则可能与暴露方式自相矛盾。
	DeriveParams func(Params) Params `json:"-"`
	Params       []ParamSpec         `json:"params"`
	Steps        []StepSpec          `json:"steps"`
}

// UnitSpec 组件某个步骤解析出来的、可直接用于创建部署单元的描述。
type UnitSpec struct {
	Name        string                     `json:"name"`
	ServiceName string                     `json:"service_name"`
	Order       int                        `json:"order"`
	Image       string                     `json:"image"`
	HealthGate  string                     `json:"health_gate,omitempty"`
	Manifests   []kube.WorkloadManifestDoc `json:"manifests"`
	// ConfigFiles 已渲染好的配置文件（占位符已替换、内置内容已解析）。
	ConfigFiles []ConfigFileSpec `json:"config_files,omitempty"`
	// EnvEntries 已渲染好的环境变量条目 ✓（敏感值走**密钥引用** ✓，不作为文件下发 ✓）。
	EnvEntries []EnvSpec `json:"env_entries,omitempty"`
}

// APP_NAME ioc 对象名（与仓库其它模块一致：域包定义、impl.Name() 引用）。
const APP_NAME = "system_component"

// 组件 id 常量。
const (
	ComponentApisixGateway = "apisix-gateway"
	// ComponentShipdeckAgent 集群内任务执行者（每集群一个 ✓）
	ComponentShipdeckAgent = "shipdeck-agent"
	// SystemAppName 承载所有系统组件的内置应用名。
	SystemAppName = "shipdeck-system"
)

// 组件凭证密钥名（**固定名** ✓，不随落点/集群命名空间变化 ✓）。
//
// 为什么必须是固定名（真实踩到 ✓）：平台解析配置里的 `${secret:name}` 时，
// 只在**部署单元所在空间**里按名字查（`getSecretByName` 是 `WHERE namespace = ?`，
// 没有跨空间回退 ✗）；而设施登记用的密钥建在**环境归属空间**、名字里还带着
// 集群命名空间后缀 ✗（`shipdeck_minio_shipdeck_minio_admin_key`）
// ⇒ 配置块（system 空间）引用它必然报「secret not found」✗。
// 所以照 agent 样板（`shipdeck_agent_key` ✓）用**不带落点后缀的固定名** ✓，
// 由安装流程幂等地把凭证落成**同一空间**的密钥 ✓（见 impl.ensureComponentCredentialSecret ✓）。
const (
	// SecretNameApisixGateway APISIX Admin API Key。
	SecretNameApisixGateway = "shipdeck_apisix_gateway_admin_key"
	// SecretNameMinio MinIO 对象存储凭证（access_key 放 metadata ✓）。
	SecretNameMinio = "shipdeck_minio_admin_key"
	// SecretNameMySQL MySQL root 口令。
	SecretNameMySQL = "shipdeck_mysql_admin_key"
	// SecretNameNATS NATS 客户端访问令牌。
	SecretNameNATS = "shipdeck_nats_admin_key"
	// SecretNameAgent 集群内 agent 的凭证（与平台侧的 encrypt_key 成对 ✓）。
	//
	// agent 的密钥由平台在**密钥管理**里维护（不在安装参数里传 ✓），
	// 这里登记名字是为了让"配置引用"与"组件声明"有**唯一定义** ✓（不变量用例守住 ✓）。
	SecretNameAgent = "shipdeck_agent_key"
	// SecretNameRedis Redis 访问口令。
	SecretNameRedis = "shipdeck_redis_admin_key"
)

// Catalog 平台内置的组件目录。
func Catalog() []Component {
	return []Component{apisixGateway(), minioComponent(), mysqlComponent(), redisComponent(), natsComponent(), vaultComponent(), shipdeckAgent()}
}

// Describe 按 id 取组件定义。
func Describe(id string) (*Component, error) {
	want := strings.TrimSpace(id)
	for _, c := range Catalog() {
		if c.Id == want {
			cp := c
			return &cp, nil
		}
	}
	return nil, fmt.Errorf("未知系统组件 %q", id)
}

// ResolveParams 用默认值补齐未提供的参数，并校验必填项。
// 返回的 map 是「参数名 → 生效值」，安装记录里应保存它（可审计、可复现）。
func (c *Component) ResolveParams(in Params) (Params, error) {
	if c == nil {
		return nil, fmt.Errorf("component is nil")
	}
	out := make(Params, len(in)+len(c.Params))
	// **先透传调用方给的参数**：像落点（placement_kind / host_pool / host_port_*）这类
	// 属于**平台级**语义的参数，不该要求每个组件都在目录里声明一遍；
	// 直接丢弃会让"请求里写了落点、实际按默认落点安装"这种误解悄悄发生
	// （真实踩到：placement_kind=host 被丢掉，于是照着 k8s 报"缺 namespace"）。
	for k, v := range in {
		out[strings.TrimSpace(k)] = strings.TrimSpace(v)
	}
	for _, spec := range c.Params {
		v := strings.TrimSpace(in[spec.Name])
		if v == "" {
			v = strings.TrimSpace(spec.Default)
		}
		if v == "" && spec.Required {
			return nil, fmt.Errorf("参数 %s 必填", spec.Name)
		}
		out[spec.Name] = v
	}
	// 派生参数必须**一起返回**：它们不只是渲染清单时用得上，
	// 安装记录里存的参数、端口转发计划、地址推导都要读它们。
	// 真实踩到：只有渲染阶段应用了派生，于是 MinIO 的记录里没有 admin_port，
	// 端口转发按网关默认值 9180 去找入口，直接失败。
	if c.DeriveParams != nil {
		out = c.DeriveParams(out)
	}
	return out, nil
}

// UnitSpecs 把组件按参数展开成一组单元描述，**按 Order 升序**返回（安装顺序即返回值顺序）。
func (c *Component) UnitSpecs(in Params) ([]UnitSpec, error) {
	if c == nil {
		return nil, fmt.Errorf("component is nil")
	}
	params, err := c.ResolveParams(in)
	if err != nil {
		return nil, err
	}
	if c.DeriveParams != nil {
		params = c.DeriveParams(params)
	}
	steps := make([]StepSpec, len(c.Steps))
	copy(steps, c.Steps)
	sort.SliceStable(steps, func(i, j int) bool { return steps[i].Order < steps[j].Order })

	out := make([]UnitSpec, 0, len(steps))
	for _, step := range steps {
		docs, err := c.renderStep(step, params)
		if err != nil {
			return nil, fmt.Errorf("步骤 %s: %w", step.Name, err)
		}
		cfgFiles, err := c.RenderConfigFiles(step, params)
		if err != nil {
			return nil, fmt.Errorf("步骤 %s 配置文件: %w", step.Name, err)
		}
		imgParam := strings.TrimSpace(step.ImageParam)
		if imgParam == "" {
			imgParam = c.ImageParam
		}
		out = append(out, UnitSpec{
			Name:        step.Name,
			ServiceName: step.ServiceName,
			Order:       step.Order,
			Image:       params[imgParam],
			HealthGate:  step.HealthGate,
			Manifests:   docs,
			ConfigFiles: cfgFiles,
			EnvEntries:  step.EnvEntries,
		})
	}
	return out, nil
}

func (c *Component) renderStep(step StepSpec, params Params) ([]kube.WorkloadManifestDoc, error) {
	raw, err := catalogFS.ReadFile("catalog/" + step.ManifestFile)
	if err != nil {
		return nil, fmt.Errorf("读取清单 %s: %w", step.ManifestFile, err)
	}
	content := string(raw)
	// 遍历已解析参数（含派生键）：派生占位符也要替换，
	// 没替换掉的由下面的 unresolvedPlaceholder 兜底报错。
	for k, v := range params {
		content = strings.ReplaceAll(content, placeholder(k), v)
	}
	if left := unresolvedPlaceholder.FindString(content); left != "" {
		// 清单里写了 ${X} 但组件没声明参数 x —— 这是定义错误，必须报出来而不是把占位符发到集群。
		return nil, fmt.Errorf("清单 %s 存在未声明的占位符 %s", step.ManifestFile, left)
	}
	return kube.SplitYAMLDocs(content)
}

func placeholder(name string) string { return "${" + strings.ToUpper(strings.TrimSpace(name)) + "}" }

var unresolvedPlaceholder = regexp.MustCompile(`\$\{[A-Z0-9_]+\}`)

func apisixGateway() Component {
	return Component{
		Id:           ComponentApisixGateway,
		Name:         "shipdeck 网关（APISIX）",
		Description:  "南北向入口：Admin API 管路由，数据面承载业务流量；路由表存 etcd。",
		AppName:      SystemAppName,
		ImageParam:   "apisix_image",
		FacilityKind: "gateway",
		// 凭证在**密钥管理**里 ✓（安装参数 `admin_key` 只是首次创建密钥的种子 ✓）
		CredentialParam:      "admin_key",
		CredentialSecretName: SecretNameApisixGateway,
		DeriveParams:         apisixDeriveParams,
		Params: []ParamSpec{
			{Name: "namespace", DisplayName: "命名空间",
				Description: "安装到哪个 k8s 命名空间（k8s 落点必填；主机落点不需要）"},
			{Name: "etcd_image", Default: "registry.k8s.io/etcd:3.6.4-0",
				Description: "etcd 镜像（默认用官方镜像：二进制在 /usr/local/bin/etcd，与清单里的 command 一致；\n\t\t\t\tBitnami 镜像的 etcd 在 /opt/bitnami/etcd/bin/etcd，直接换会起不来）"},
			{Name: "storage_size", Default: "1Gi", Description: "etcd 持久卷容量（路由表不能丢）"},
			{Name: "apisix_image", Default: "docker.m.daocloud.io/apache/apisix:3.18.0-debian", Description: "APISIX 镜像"},
			{Name: "admin_port", Default: "9180", Description: "容器内 Admin API 端口"},
			{Name: "data_port", Default: "9080", Description: "容器内数据面端口"},
			{Name: "metrics_port", Default: "9091", Description: "容器内 metrics 端口"},
			{Name: "etcd_host", Default: "http://etcd:2379", Description: "etcd 地址（默认指向同命名空间的 etcd Service）"},
			// 刻意不给默认值：默认 key 就是人人皆知的 APISIX 默认值，等于没有认证。
			// 由安装方提供（UI 应支持一键随机生成），并同时用于平台访问 Admin API 的凭证。
			//
			// 该参数只在**首次安装**时用来创建密钥（见 CredentialSecretName ✓）：
			// 密钥已存在就直接复用 ⇒ 后续轮换在**密钥管理**里做 ✓，
			// 改这里的参数不会悄悄改掉线上凭证 ✓。
			{Name: "admin_key", Required: true, Description: "Admin API 密钥（建议随机生成；仅在密钥不存在时用于初始化密钥管理里的凭证）"},

			// 暴露与寻址（决策 D1 + §10.0：平台在**自己的环境**里，网关在**被接入的环境**里 ⇒ 常态是"外部"）
			{Name: "exposure_mode", Default: string(EXPOSURE_PORT_FORWARD),
				Options:     []string{string(EXPOSURE_CLUSTER_IP), string(EXPOSURE_PORT_FORWARD), string(EXPOSURE_NODE_PORT), string(EXPOSURE_LOAD_BALANCER)},
				Description: "平台怎么到达网关（决定对外入口地址，不是通道）：port_forward（本机/开发，推荐）/ node_port / load_balancer（生产）/ cluster_ip（仅当网关与平台同一集群 = Shipdeck 自身环境）"},
			{Name: "exposure_host", Default: "127.0.0.1",
				Description: "集群外可达主机（cluster_ip 不需要；node_port 填节点 IP；load_balancer 留空则取 LB 回填地址）"},
			{Name: "local_admin_port", Default: "29180",
				Description: "port_forward 模式下宿主机 Admin 端口（默认刻意避开 19180：那是本地常见网关容器的端口，撞车会让两个设施指向同一地址）"},
			{Name: "local_data_port", Default: "29080", Description: "port_forward 模式下宿主机数据面端口"},
			{Name: "local_metrics_port", Default: "29091", Description: "port_forward 模式下宿主机 metrics 端口"},
		},
		Steps: []StepSpec{
			{
				Name:         "etcd",
				DisplayName:  "etcd（路由表存储）",
				ServiceName:  "apisix-etcd",
				Order:        10,
				ManifestFile: "apisix/10-etcd.yaml",
				ImageParam:   "etcd_image",
				HealthGate:   "Deployment etcd 就绪",
			},
			{
				Name:         "apisix",
				DisplayName:  "APISIX（Admin + 数据面）",
				ServiceName:  "apisix",
				// **本组件的对外入口** ✓：设施地址、数据面地址都指向它 ✓（别让 etcd 被当成入口 ✗）。
				Entry:        true,
				Order:        20,
				ManifestFile: "apisix/20-apisix.yaml",
				HealthGate:   "Deployment apisix 就绪",
				// 网关的配置文件走「应用配置」下发：清单里刻意不写 ConfigMap/volumes。
				ConfigFiles: []ConfigFileSpec{
					{
						MountPath:   "/usr/local/apisix/conf/config.yaml",
						ContentFile: apisixConfigTemplate,
						// 必须让容器内非 root 用户可读：apisix 官方镜像以 `apisix` 用户运行，
						// 挂载文件的属主是 root，0640 会直接 Permission denied（真实踩到）。
						FileMode: "0644",
						// 里面有 admin_key，但内容里**只有密钥引用** ✓（明文在密钥管理里 ✓）
						Secret: true,
					},
					// 插件源码随平台版本下发，避免"平台升级了、网关还是旧插件"。
					//
					// **单独一个块** ✓：`.lua` 与 `.yaml` 的格式不同，同块会让块级格式二选一 ✗
					//（见 ConfigFileSpec.BlockName 的说明 ✓）。分成两块后主块是 yaml ✓、
					// 插件块是 lua ✓（按 `.lua` 后缀推导，编辑器给高亮 + Lua 5.1 校验 ✓），
					// 两边都能被平台正确识别 ✓。
					{MountPath: apisixPluginDir + "/shipdeck-admit.lua", Content: BuiltinAdmitPlugin, BlockName: apisixPluginsBlock},
					{MountPath: apisixPluginDir + "/shipdeck-dye.lua", Content: BuiltinDyePlugin, BlockName: apisixPluginsBlock},
				},
			},
		},
	}
}

// apisixDeriveParams 由暴露方式推导 Service 类型。
//
// 为什么必须联动：Service 类型决定"平台能不能到达网关" ——
//   - cluster_ip / port_forward → ClusterIP（后者靠 kubectl port-forward 转发）
//   - node_port                 → NodePort（k8s 会分配端口，平台再去集群里读实际值）
//   - load_balancer             → LoadBalancer（由控制器回填对外地址）
//
// 让用户单独填 service_type 会出现"选了 node_port 但 Service 还是 ClusterIP"
// 这种自相矛盾的组合，最后表现为"登记时读不到 NodePort"。
// shipdeckAgent 集群内任务执行者（**每集群一个** ✓，架构见 docs/CLUSTER_AGENT_ARCHITECTURE.md）。
//
// 做成系统组件（用户要求 ✓ / 平台原生 ✓）：
//
//	· 复用既有"组件安装 + 参数 + 步骤 + 设施登记"机制 ✓，不另造一套 ✗；
//	· **FacilityKind = agent** ⇒ 安装成功后**注册进该环境的公共设施** ✓✓
//	  （"这个环境有哪些集群执行者"成为平台可查的事实 ✓，而不是散落的部署脚本 ✗）；
//	· **CredentialParam = agent_key** ⇒ 凭证随安装参数产生并登记进设施 ✓✓
//	  （与 apisix 的 admin_key 同一机制 ✓）—— 解决"agent 凭据从哪来" ✓；
//	· **外拨 WebSocket** 回连平台 ✓ ⇒ 无需入向端口 ✓，跨 NAT/防火墙可行 ✓。
//
// agentConfigTemplate agent 的应用配置模板（catalog 内 ✓，支持 ${PARAM} 占位 ✓）。
const agentConfigTemplate = "agent/config.toml.tmpl"

func shipdeckAgent() Component {
	return Component{
		Id:              ComponentShipdeckAgent,
		Name:            "shipdeck 集群代理（Agent）",
		Description:     "集群内任务执行者：探测/执行/观测；外拨回连平台，无需入向端口。",
		AppName:         SystemAppName,
		ImageParam:      "agent_image",
		FacilityKind:    "agent",
		CredentialParam: "agent_key",
		// 凭证在**密钥管理**里 ✓（安装参数已不再承载敏感值 ✓）
		CredentialSecretName: SecretNameAgent,
		ProbeKind:            "http",
		ProbePath:            "/healthz",
		// **外拨组件**：平台不需要到达 agent ✓（相关暴露不变量跳过 ✓）
		Outbound: true,
		Params: []ParamSpec{
			{Name: "namespace", DisplayName: "命名空间",
				Description: "安装到哪个集群命名空间（集群落点必填 ✓）"},
			{Name: "agent_image", Default: "127.0.0.1:5001/shipdeck-agent:dev",
				Description: "agent 镜像（本地 registry / 私有仓库 ✓）"},
			{Name: "server_address", Default: "ws://host.docker.internal:8080",
				Description: "平台地址（agent **外拨**回连 ✓；生产填平台对外域名 ✓）"},
			{Name: "http_port", Default: "8848", Description: "agent 本机 http 端口（健康检查 ✓）"},
			{Name: "max_running_tasks", Default: "4", Description: "并发任务上限"},
		},
		Steps: []StepSpec{
			{
				Name:         "agent",
				DisplayName:  "Agent（集群内执行者）",
				ServiceName:  "shipdeck-agent",
				Order:        10,
				ManifestFile: "agent/10-agent.yaml",
				HealthGate:   "Deployment shipdeck-agent 就绪",
				// **配置走「应用配置」下发** ✓（清单里刻意不写 ConfigMap/volumes ✓，
				// 与 apisix 同理 ✓）⇒ 配置才有**版本/发布/回滚** ✓✓，
				// 后续改配置**无需重装** ✓（用户在部署单元的应用配置里改 ✓ → 重新发布即生效 ✓）。
				ConfigFiles: []ConfigFileSpec{
					{
						MountPath:   "/app/etc/application.toml",
						ContentFile: agentConfigTemplate,
						FileMode:    "0644",
						// 含 encrypt_key（解密平台签发的 agent_key 必需 ✓）⇒ 按密文下发 ✓
						Secret: true,
					},
				},
			},
		},
	}
}

func apisixDeriveParams(params Params) Params {
	out := make(Params, len(params)+1)
	for k, v := range params {
		out[k] = v
	}
	out["service_type"] = ServiceTypeForExposure(EXPOSURE_MODE(strings.TrimSpace(params["exposure_mode"])))
	return out
}

// ServiceTypeForExposure 暴露方式 → k8s Service 类型（**唯一定义**）。
//
// 登记设施时要靠它挑出"真正对外暴露的那一步"：
// 一个组件里可能有多个 Service（网关有 etcd 与 apisix），
// 只有类型与暴露方式匹配的那个才是入口（真实踩到：挑到 ClusterIP 的 etcd，
// 结果报"Service 还没有分配 NodePort"）。
func ServiceTypeForExposure(mode EXPOSURE_MODE) string {
	switch mode {
	case EXPOSURE_NODE_PORT:
		return "NodePort"
	case EXPOSURE_LOAD_BALANCER:
		return "LoadBalancer"
	default:
		return "ClusterIP"
	}
}
