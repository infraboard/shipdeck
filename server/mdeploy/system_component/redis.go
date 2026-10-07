package systemcomponent

import "strings"

// ComponentRedis 缓存系统组件。
const ComponentRedis = "redis"

// DefaultRedisImage 与本地一致的版本。
const DefaultRedisImage = "redis:7.4"

// DefaultRedisPort 缓存端口。
const DefaultRedisPort = 6379

// redisComponent 第四个系统组件。
//
// 与前三个的差别：**口令只能从配置文件来**（Redis 没有"环境变量即配置"的约定），
// 正好检验配置模型的另一条通路 —— 文件下发（走 Secret），
// 与 MinIO/MySQL 的环境变量下发互补。
func redisComponent() Component {
	return Component{
		Id:              ComponentRedis,
		Name:            "shipdeck 缓存（Redis）",
		Description:     "键值缓存：会话、限流、队列等场景；单实例形态（AOF 持久化）。",
		AppName:         SystemAppName,
		ImageParam:      "redis_image",
		FacilityKind:    "cache",
		CredentialParam: "password",
		// 凭证在**密钥管理**里 ✓（安装参数只是首次创建密钥的种子 ✓）
		CredentialSecretName: SecretNameRedis,
		ProbeKind:            "tcp",
		DeriveParams:         redisDeriveParams,
		Params: []ParamSpec{
			{Name: "namespace", DisplayName: "命名空间",
				Description: "安装到哪个 k8s 命名空间（k8s 落点必填；主机落点不需要）"},
			{Name: "redis_image", Default: DefaultRedisImage, Description: "Redis 镜像"},
			{Name: "storage_size", Default: "1Gi", Description: "数据持久卷容量"},
			{Name: "redis_port", Default: "6379", Description: "缓存端口（容器内与服务一致）"},
			// 不给默认值：无口令的 Redis 在集群内是敞开的。
			// 只在**首次安装**时用来创建密钥 ✓（见 CredentialSecretName ✓）。
			{Name: "password", Required: true, Description: "访问口令（建议随机生成；仅在密钥不存在时用于初始化密钥管理里的凭证）"},

			{Name: "exposure_mode", Default: string(EXPOSURE_CLUSTER_IP),
				Options:     []string{string(EXPOSURE_CLUSTER_IP), string(EXPOSURE_PORT_FORWARD), string(EXPOSURE_NODE_PORT), string(EXPOSURE_LOAD_BALANCER)},
				Description: "平台怎么到达缓存：同集群用 cluster_ip；集群外用 port_forward / node_port / load_balancer"},
			{Name: "exposure_host", Default: "127.0.0.1", Description: "集群外可达主机"},
			{Name: "local_admin_port", Default: "26379", Description: "port_forward 模式下宿主机缓存端口"},
		},
		Steps: []StepSpec{
			{
				Name:         "redis",
				DisplayName:  "Redis（单实例 + AOF）",
				ServiceName:  "redis",
				Order:        10,
				ManifestFile: "redis/10-redis.yaml",
				Command:      []string{"redis-server", "/usr/local/etc/redis/redis.conf"},
				ImageParam:   "redis_image",
				HealthGate:   "Deployment redis 就绪",
				ConfigFiles: []ConfigFileSpec{
					{
						MountPath: "/usr/local/etc/redis/redis.conf",
						Content: `bind 0.0.0.0
protected-mode yes
port ${REDIS_PORT}
requirepass ${secret:` + SecretNameRedis + `}
appendonly yes
appendfsync everysec
dir /data
maxmemory-policy noeviction
`,
						// 含口令：按密文下发。模式必须让容器内非 root 用户可读（官方镜像以 redis 用户运行）
						FileMode: "0644",
						Secret:   true,
						// **显式声明 text** ✓：扩展名 `.conf` 是通用后缀（redis / nats 都用它 ✓），
						// 按扩展名猜成 nginx 会被 nginx 语法校验拒掉（"指令须以分号结尾" ✗，真实踩到 ✓）。
						Format: "text",
					},
				},
			},
		},
	}
}

func redisDeriveParams(params Params) Params {
	out := make(Params, len(params)+2)
	for k, v := range params {
		out[k] = v
	}
	port := strings.TrimSpace(params["redis_port"])
	if port == "" {
		port = "6379"
	}
	out["redis_port"] = port
	out["admin_port"] = port
	out["service_type"] = ServiceTypeForExposure(EXPOSURE_MODE(strings.TrimSpace(params["exposure_mode"])))
	return out
}
