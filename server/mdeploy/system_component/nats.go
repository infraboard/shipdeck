package systemcomponent

import "strings"

// ComponentNATS 消息队列系统组件。
const ComponentNATS = "nats"

// DefaultNATSImage 与本地一致的版本。
const DefaultNATSImage = "nats:2.10-alpine"

const (
	// DefaultNATSClientPort 客户端端口。
	DefaultNATSClientPort = 4222
	// DefaultNATSMonitorPort 监控/健康端口（HTTP，探针与排障都用它）。
	DefaultNATSMonitorPort = 8222
)

// natsComponent 第五个系统组件。
//
// 它验证两件此前没被覆盖的事：
//   - `facility_kind: mq`（消息队列）这条路径；
//   - 组件的**监控端口**也能被受管端口转发覆盖（探针走 HTTP /healthz）。
//
// 由于简单设施驱动已改为"由目录声明驱动"，这个组件**没有一行登记代码**。
func natsComponent() Component {
	return Component{
		Id:              ComponentNATS,
		Name:            "shipdeck 消息队列（NATS）",
		Description:     "轻量消息中间件：事件、异步任务与 agent 通道；单实例 + JetStream 持久化。",
		AppName:         SystemAppName,
		ImageParam:      "nats_image",
		FacilityKind:    "mq",
		CredentialParam: "token",
		// 凭证在**密钥管理**里 ✓（安装参数只是首次创建密钥的种子 ✓）
		CredentialSecretName: SecretNameNATS,
		ProbeKind:            "tcp",
		DeriveParams:         natsDeriveParams,
		Params: []ParamSpec{
			{Name: "namespace", DisplayName: "命名空间",
				Description: "安装到哪个 k8s 命名空间（k8s 落点必填；主机落点不需要）"},
			{Name: "nats_image", Default: DefaultNATSImage, Description: "NATS 镜像"},
			{Name: "storage_size", Default: "1Gi", Description: "JetStream 消息持久卷容量"},
			{Name: "client_port", Default: "4222", Description: "客户端端口"},
			{Name: "monitor_port", Default: "8222", Description: "监控端口（/healthz 用于探针）"},
			// 只在**首次安装**时用来创建密钥 ✓（见 CredentialSecretName ✓）
			{Name: "token", Required: true, Description: "客户端访问令牌（建议随机生成；仅在密钥不存在时用于初始化密钥管理里的凭证）"},

			{Name: "exposure_mode", Default: string(EXPOSURE_CLUSTER_IP),
				Options:     []string{string(EXPOSURE_CLUSTER_IP), string(EXPOSURE_PORT_FORWARD), string(EXPOSURE_NODE_PORT), string(EXPOSURE_LOAD_BALANCER)},
				Description: "平台怎么到达消息队列：同集群用 cluster_ip；集群外用 port_forward / node_port / load_balancer"},
			{Name: "exposure_host", Default: "127.0.0.1", Description: "集群外可达主机"},
			{Name: "local_admin_port", Default: "24222", Description: "port_forward 模式下宿主机客户端端口"},
			{Name: "local_metrics_port", Default: "28222", Description: "port_forward 模式下宿主机监控端口"},
		},
		Steps: []StepSpec{
			{
				Name:         "nats",
				DisplayName:  "NATS（客户端 + 监控）",
				ServiceName:  "nats",
				Order:        10,
				ManifestFile: "nats/10-nats.yaml",
				Command:      []string{"nats-server", "-c", "/etc/nats/nats-server.conf"},
				ImageParam:   "nats_image",
				HealthGate:   "Deployment nats 就绪",
				ConfigFiles: []ConfigFileSpec{
					{
						MountPath: "/etc/nats/nats-server.conf",
						Content: `port: ${CLIENT_PORT}
http: ${MONITOR_PORT}
authorization {
  token: "${secret:` + SecretNameNATS + `}"
}
jetstream {
  store_dir: "/data"
}
`,
						FileMode: "0644",
						Secret:   true,
						// **显式声明 text** ✓：`.conf` 是通用后缀，按扩展名猜成 nginx 会被
						// nginx 语法校验拒掉（真实踩到 ✓，见 ConfigFileSpec.Format ✓）。
						Format: "text",
					},
				},
			},
		},
	}
}

func natsDeriveParams(params Params) Params {
	out := make(Params, len(params)+3)
	for k, v := range params {
		out[k] = v
	}
	client := strings.TrimSpace(params["client_port"])
	if client == "" {
		client = "4222"
	}
	monitor := strings.TrimSpace(params["monitor_port"])
	if monitor == "" {
		monitor = "8222"
	}
	out["client_port"] = client
	out["monitor_port"] = monitor
	out["admin_port"] = client    // 主端口：平台按这个地址到达它
	out["metrics_port"] = monitor // 监控端口：受管端口转发会一并映射
	out["service_type"] = ServiceTypeForExposure(EXPOSURE_MODE(strings.TrimSpace(params["exposure_mode"])))
	return out
}
