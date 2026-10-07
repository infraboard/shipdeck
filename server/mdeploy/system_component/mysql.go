package systemcomponent

import "strings"

// ComponentMySQL 数据库系统组件（公共设施：平台自身与业务共用）。
const ComponentMySQL = "mysql"

// DefaultMySQLImage 与本地/CI 一致的版本；换版本走安装参数。
const DefaultMySQLImage = "mysql:8.0"

// DefaultMySQLPort 数据库端口（也是"平台怎么到达它"的主端口）。
const DefaultMySQLPort = 3306

// mysqlComponent 第三个系统组件。
//
// 它的意义与前两个不同：**数据库不是 HTTP 服务** ——
// 地址推导、探活、凭证形态都与网关/对象存储不同，
// 正好用来检验"设施驱动 + 探活"这套抽象是否真的与协议无关。
func mysqlComponent() Component {
	return Component{
		Id:           ComponentMySQL,
		Name:         "shipdeck 数据库（MySQL）",
		Description:  "关系型数据库：平台元数据与业务数据落地；单实例形态。",
		AppName:      SystemAppName,
		ImageParam:   "mysql_image",
		FacilityKind: "database",
		// 凭证在**密钥管理**里 ✓（安装参数 `root_password` 只是首次创建密钥的种子 ✓）
		CredentialParam:      "root_password",
		CredentialSecretName: SecretNameMySQL,
		DeriveParams:         mysqlDeriveParams,
		Params: []ParamSpec{
			{Name: "namespace", DisplayName: "命名空间",
				Description: "安装到哪个 k8s 命名空间（k8s 落点必填；主机落点不需要）"},
			{Name: "mysql_image", Default: DefaultMySQLImage, Description: "MySQL 镜像"},
			{Name: "storage_size", Default: "5Gi", Description: "数据持久卷容量"},
			{Name: "mysql_port", Default: "3306", Description: "数据库端口（容器内与服务一致）"},
			// 与网关 admin_key 同理：不给默认值（默认 root 口令等于没有口令）。
			// 只在**首次安装**时用来创建密钥 ✓（见 CredentialSecretName ✓）。
			{Name: "root_password", Required: true, Description: "root 口令（建议随机生成；仅在密钥不存在时用于初始化密钥管理里的凭证）"},

			{Name: "exposure_mode", Default: string(EXPOSURE_CLUSTER_IP),
				Options:     []string{string(EXPOSURE_CLUSTER_IP), string(EXPOSURE_PORT_FORWARD), string(EXPOSURE_NODE_PORT), string(EXPOSURE_LOAD_BALANCER)},
				Description: "平台怎么到达数据库：同集群用 cluster_ip；平台在集群外用 port_forward / node_port / load_balancer"},
			{Name: "exposure_host", Default: "127.0.0.1",
				Description: "集群外可达主机（cluster_ip 不需要；node_port 填节点 IP）"},
			{Name: "local_admin_port", Default: "23306", Description: "port_forward 模式下宿主机数据库端口"},
		},
		Steps: []StepSpec{
			{
				Name:         "mysql",
				DisplayName:  "MySQL（单实例）",
				ServiceName:  "mysql",
				Order:        10,
				ManifestFile: "mysql/10-mysql.yaml",
				Command:      []string{"--character-set-server=utf8mb4", "--collation-server=utf8mb4_unicode_ci"},
				ImageParam:   "mysql_image",
				HealthGate:   "Deployment mysql 就绪",
				ConfigFiles: []ConfigFileSpec{
					// 口令走环境变量（valueFrom.secretKeyRef）：明文进 Pod spec 等于公开。
					// 内容里只有**密钥引用** ✓ ⇒ 应用配置（配置块）零明文 ✓。
					{AsEnv: "MYSQL_ROOT_PASSWORD", Content: "${secret:" + SecretNameMySQL + "}", Secret: true},
				},
			},
		},
	}
}

// mysqlDeriveParams 把 MySQL 的口径归一到平台通用端口语义。
func mysqlDeriveParams(params Params) Params {
	out := make(Params, len(params)+2)
	for k, v := range params {
		out[k] = v
	}
	port := strings.TrimSpace(params["mysql_port"])
	if port == "" {
		port = "3306"
	}
	out["mysql_port"] = port
	out["admin_port"] = port
	out["service_type"] = ServiceTypeForExposure(EXPOSURE_MODE(strings.TrimSpace(params["exposure_mode"])))
	return out
}
