package systemcomponent

import "strings"

// ComponentVault 密钥库系统组件。
const ComponentVault = "vault"

// DefaultVaultImage 与本地一致的版本。
const DefaultVaultImage = "hashicorp/vault:latest"

// DefaultVaultPort API 端口。
const DefaultVaultPort = 8200

// vaultComponent 第六个系统组件 —— 也是**第一个需要"部署后初始化"**的组件。
//
// 三个设计要点：
//   - 清单里的就绪探针**容忍 sealed**（否则容器永不就绪，init 无从执行）；
//   - 组件的 `probe_path` 是**严格**健康检查（sealed 时 501）⇒ 未解封就不会登记设施；
//   - init / unseal 作为两个初始化步骤声明，且 unseal **引用上一步产出的 key**，
//     产物（unseal_key / root_token）落成平台密钥。
func vaultComponent() Component {
	return Component{
		Id:           ComponentVault,
		Name:         "shipdeck 密钥库（Vault）",
		Description:  "密钥与凭证托管：平台密钥、动态凭证的后端；单实例 + 文件存储。",
		AppName:      SystemAppName,
		ImageParam:   "vault_image",
		FacilityKind: "secret_store",
		ProbeKind:    "http",
		// 严格探活：sealed 时返回 501 ⇒ 探活失败 ⇒ **不登记设施**（未解封不算可用）
		ProbePath: "/v1/sys/health",
		// 刻意**不声明 CredentialSecretName** ✓：vault.hcl 里没有任何凭证（只有监听/存储路径 ✓）
		// ⇒ 配置块本来就零明文 ✓，无需引用密钥。
		// vault 真正的凭证是 init 产出的 root token，它以 JSON 形式落在
		// `<设施名>-init` 密钥的 secret_value 里（见 impl.persistInitSecrets ✓）；
		// 让**设施**挂上它属于「设施凭证改引用密钥」那条工作（会话 4 ✓），不在本次范围内 ✓。
		DeriveParams: vaultDeriveParams,
		Params: []ParamSpec{
			{Name: "namespace", DisplayName: "命名空间",
				Description: "安装到哪个 k8s 命名空间（k8s 落点必填；主机落点不需要）"},
			{Name: "vault_image", Default: DefaultVaultImage, Description: "Vault 镜像"},
			{Name: "storage_size", Default: "1Gi", Description: "密钥数据持久卷容量"},
			{Name: "vault_port", Default: "8200", Description: "API 端口"},

			{Name: "exposure_mode", Default: string(EXPOSURE_PORT_FORWARD),
				Options:     []string{string(EXPOSURE_CLUSTER_IP), string(EXPOSURE_PORT_FORWARD), string(EXPOSURE_NODE_PORT), string(EXPOSURE_LOAD_BALANCER)},
				Description: "平台怎么到达密钥库：同集群用 cluster_ip；集群外用 port_forward / node_port / load_balancer"},
			{Name: "exposure_host", Default: "127.0.0.1", Description: "集群外可达主机"},
			{Name: "local_admin_port", Default: "28200", Description: "port_forward 模式下宿主机 API 端口"},
		},
		Steps: []StepSpec{
			{
				Name:         "vault",
				DisplayName:  "Vault（API + UI）",
				ServiceName:  "vault",
				Order:        10,
				ManifestFile: "vault/10-vault.yaml",
				Command:      []string{"vault", "server", "-config=/vault/config/vault.hcl"},
				ImageParam:   "vault_image",
				HealthGate:   "Deployment vault 就绪（容忍 sealed）",
				ConfigFiles: []ConfigFileSpec{
					{
						MountPath: "/vault/config/vault.hcl",
						Content: `storage "file" {
  path = "/vault/data"
}
listener "tcp" {
  address     = "0.0.0.0:${VAULT_PORT}"
  tls_disable = true
}
api_addr = "http://0.0.0.0:${VAULT_PORT}"
disable_mlock = true
ui = true
`,
						FileMode: "0644",
					},
				},
			},
		},
		InitSteps: []InitSpec{
			{
				Name:     "vault-init",
				StepName: "vault",
				Kind:     InitActionExec,
				// 单 key 份额便于自动化（生产多份额需要人分别保管，属另行设计）
				Command:      []string{"vault", "operator", "init", "-key-shares=1", "-key-threshold=1", "-format=json"},
				CheckCommand: []string{"vault", "status", "-format=json"},
				DoneMarker:   `"initialized":true`,
				// sealed 时 vault status 退出码是 2（正常状态编码在退出码里）
				CheckIgnoreExitCode: true,
				Persist: []InitPersist{
					{Name: "unseal_key_1", JSONField: "unseal_keys_b64.0"},
					{Name: "root_token", JSONField: "root_token"},
				},
			},
			{
				Name:     "vault-unseal",
				StepName: "vault",
				Kind:     InitActionExec,
				// 引用上一步产出的 key：这类参数静态写不出来
				Command:             []string{"vault", "operator", "unseal", "${INIT:unseal_key_1}"},
				CheckCommand:        []string{"vault", "status", "-format=json"},
				DoneMarker:          `"sealed":false`,
				CheckIgnoreExitCode: true,
			},
		},
	}
}

func vaultDeriveParams(params Params) Params {
	out := make(Params, len(params)+2)
	for k, v := range params {
		out[k] = v
	}
	port := strings.TrimSpace(params["vault_port"])
	if port == "" {
		port = "8200"
	}
	out["vault_port"] = port
	out["admin_port"] = port
	out["service_type"] = ServiceTypeForExposure(EXPOSURE_MODE(strings.TrimSpace(params["exposure_mode"])))
	return out
}
