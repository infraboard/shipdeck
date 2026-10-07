package systemcomponent

import "strings"

// ComponentMinio 对象存储系统组件（S3 兼容）。
const ComponentMinio = "minio"

// DefaultMinioImage 与本地/CI 环境一致的版本；换版本走安装参数。
const DefaultMinioImage = "minio/minio:RELEASE.2025-04-22T22-12-26Z"

const (
	// DefaultMinioS3Port S3 API 端口（也是"平台怎么到达它"的主端口）。
	DefaultMinioS3Port = 9000
	// DefaultMinioConsolePort Web 控制台端口。
	DefaultMinioConsolePort = 9001
)

// minioComponent 第二个系统组件 —— 它的意义不只是"多装一个东西"：
//   - 验证组件抽象对**非网关**组件同样成立（不同的设施类型、不同的端口、单步部署）
//   - 验证配置模型能覆盖**环境变量**型组件（绝大多数现成组件都这样传凭证）
func minioComponent() Component {
	return Component{
		Id:           ComponentMinio,
		Name:         "shipdeck 对象存储（MinIO）",
		Description:  "S3 兼容对象存储：制品、日志、备份的落地存储；单节点形态。",
		AppName:      SystemAppName,
		ImageParam:   "minio_image",
		FacilityKind: "object_storage",
		// 凭证在**密钥管理**里 ✓；对象存储的凭证是**一对**（access_key + secret_key ✓），
		// 主值放 secret_value（secret_key ✓），access_key 放 metadata ✓。
		CredentialParam:      "root_password",
		CredentialSecretName: SecretNameMinio,
		CredentialMetadata:   map[string]string{"access_key": "root_user"},
		DeriveParams:         minioDeriveParams,
		Params: []ParamSpec{
			{Name: "namespace", DisplayName: "命名空间",
				Description: "安装到哪个 k8s 命名空间（k8s 落点必填；主机落点不需要）"},
			{Name: "minio_image", Default: DefaultMinioImage, Description: "MinIO 镜像"},
			{Name: "storage_size", Default: "1Gi", Description: "对象数据持久卷容量"},
			{Name: "s3_port", Default: "9000", Description: "S3 API 端口（容器内与服务一致）"},
			{Name: "console_port", Default: "9001", Description: "控制台端口"},
			// 与网关的 admin_key 同理：默认 root 凭证就是人人皆知的 minioadmin，等于没有认证。
			//
			// 这两个参数只在**首次安装**时用来创建密钥（见 CredentialSecretName ✓）：
			// 密钥已存在就直接复用 ⇒ 后续轮换在**密钥管理**里做 ✓，
			// 改这里的参数不会悄悄改掉线上凭证 ✓。
			{Name: "root_user", Required: true, Description: "Root 访问密钥（不要用 minioadmin；仅在密钥不存在时用于初始化密钥管理里的凭证）"},
			{Name: "root_password", Required: true, Description: "Root 密钥（长度至少 8 位；仅在密钥不存在时用于初始化密钥管理里的凭证）"},

			{Name: "exposure_mode", Default: string(EXPOSURE_PORT_FORWARD),
				Options:     []string{string(EXPOSURE_CLUSTER_IP), string(EXPOSURE_PORT_FORWARD), string(EXPOSURE_NODE_PORT), string(EXPOSURE_LOAD_BALANCER)},
				Description: "平台怎么到达对象存储：cluster_ip（同集群）/ port_forward / node_port / load_balancer"},
			{Name: "exposure_host", Default: "127.0.0.1",
				Description: "集群外可达主机（cluster_ip 不需要；node_port 填节点 IP；load_balancer 留空则取 LB 回填地址）"},
			{Name: "local_admin_port", Default: "29000", Description: "port_forward 模式下宿主机 S3 端口"},
			{Name: "local_data_port", Default: "29001", Description: "port_forward 模式下宿主机控制台端口"},
		},
		Steps: []StepSpec{
			{
				Name:         "minio",
				DisplayName:  "MinIO（S3 + 控制台）",
				ServiceName:  "minio",
				Order:        10,
				ManifestFile: "minio/10-minio.yaml",
				ImageParam:   "minio_image",
				HealthGate:   "Deployment minio 就绪",
				// 凭证走环境变量（valueFrom.secretKeyRef）：MinIO 只认环境变量传 root 凭证，
				// 而写进 args 等于明文进 Deployment。
				//
				// 内容里**只有密钥引用** ✓（值在密钥管理 /ops/secrets ✓）：
				// 平台部署时按【部署单元所在空间】解析 `${secret:…}` 并注入 ✓，
				// 于是应用配置（配置块）里**不再出现任何明文凭证** ✓✓。
				ConfigFiles: []ConfigFileSpec{
					{AsEnv: "MINIO_ROOT_USER", Content: "${secret:" + SecretNameMinio + ".metadata.access_key}", Secret: true},
					{AsEnv: "MINIO_ROOT_PASSWORD", Content: "${secret:" + SecretNameMinio + "}", Secret: true},
				},
			},
		},
	}
}

// minioDeriveParams 把 MinIO 的端口映射到平台通用的"主端口/副端口"语义上，
// 这样地址推导、暴露方式、受管端口转发这些既有能力可以直接复用。
func minioDeriveParams(params Params) Params {
	out := make(Params, len(params)+3)
	for k, v := range params {
		out[k] = v
	}
	s3 := strings.TrimSpace(params["s3_port"])
	if s3 == "" {
		s3 = "9000"
	}
	console := strings.TrimSpace(params["console_port"])
	if console == "" {
		console = "9001"
	}
	out["s3_port"] = s3
	out["console_port"] = console
	// 归一化到平台的通用端口键：地址推导、受管端口转发、健康检查都按这套语义走，
	// 不这样做就会出现"组件声明的是 s3_port，而平台去找 admin_port"这类错配（真实踩到）。
	out["admin_port"] = s3
	out["data_port"] = console
	// MinIO 没有独立的 metrics 端口（Prometheus 指标挂在 S3 端口上），
	// 刻意不设 metrics_port：端口转发只映射入口 Service 真实存在的端口。
	out["service_type"] = ServiceTypeForExposure(EXPOSURE_MODE(strings.TrimSpace(params["exposure_mode"])))
	return out
}

// MinioS3URLPath 探活 S3 端点的路径（MinIO 官方健康检查）。
const MinioS3URLPath = "/minio/health/live"
