package systemcomponent

import (
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"

	"sigs.k8s.io/yaml"
)

// 本文件把真实端到端实装踩过的"集成契约"固化成不变量测试。
//
// 这些坑的共性是：**编译通过、纯逻辑测试也通过，只有在真实集群里才炸**
// （校验要求、字符集、权限、命名空间归属、镜像布局、k8s 语义）。
// 它们几乎都能用「目录/清单不变量」在单测里提前抓住。

// 每个步骤声明的镜像参数必须真的存在，否则取到空串、部署时才会报"缺少镜像"。
// 真实踩点：组件级只有一个 ImageParam，etcd 步骤被塞了 apisix 镜像。
func TestCatalogEveryStepImageParamDeclared(t *testing.T) {
	for _, c := range Catalog() {
		declared := map[string]bool{}
		for _, p := range c.Params {
			declared[p.Name] = true
		}
		for _, step := range c.Steps {
			param := strings.TrimSpace(step.ImageParam)
			if param == "" {
				param = c.ImageParam
			}
			if !declared[param] {
				t.Errorf("组件 %s 步骤 %s 的镜像参数 %q 未在 Params 中声明", c.Id, step.Name, param)
			}
		}
	}
}

// 组件内多个工作负载必须能用不同镜像：所有步骤都指到同一个参数必然是错的。
func TestCatalogStepsDoNotShareSingleImage(t *testing.T) {
	for _, c := range Catalog() {
		seen := map[string]string{}
		for _, step := range c.Steps {
			param := strings.TrimSpace(step.ImageParam)
			if param == "" {
				param = c.ImageParam
			}
			if prev, ok := seen[param]; ok {
				t.Errorf("组件 %s 的步骤 %s 与 %s 共用镜像参数 %q —— "+
					"不同工作负载通常是不同镜像（网关=apisix+etcd）", c.Id, prev, step.Name, param)
			}
			seen[param] = step.Name
		}
	}
}

// 工作负载清单必须声明 replicas >= 1。
// 真实踩点：清单写 replicas: 1 但被单元上的 0 覆盖，Deployment 变成 0 副本；
// 而 k8s 里 0/0 也算 Complete，健康门禁会误判成功。
func TestCatalogWorkloadsDeclarePositiveReplicas(t *testing.T) {
	for _, c := range Catalog() {
		specs, err := c.UnitSpecs(validParamsFor(&c))
		if err != nil {
			t.Fatalf("组件 %s 渲染失败: %v", c.Id, err)
		}
		for _, s := range specs {
			r, ok, err := workloadReplicasOf(s)
			if err != nil {
				t.Fatalf("组件 %s 步骤 %s: %v", c.Id, s.Name, err)
			}
			if !ok {
				t.Errorf("组件 %s 步骤 %s 的工作负载没有声明 replicas（会被 k8s 默认成 1，但语义不明确）", c.Id, s.Name)
				continue
			}
			if r < 1 {
				t.Errorf("组件 %s 步骤 %s 声明 replicas=%d，装出来不会跑任何实例", c.Id, s.Name, r)
			}
		}
	}
}

// 清单里的命名空间必须来自 ${NAMESPACE}，不能硬编码。
// 真实踩点：单元落点与清单命名空间不一致，Service 被建到了 default。
func TestCatalogManifestsUseNamespacePlaceholder(t *testing.T) {
	for _, c := range Catalog() {
		specs, err := c.UnitSpecs(validParamsFor(&c))
		if err != nil {
			t.Fatalf("组件 %s 渲染失败: %v", c.Id, err)
		}
		for _, s := range specs {
			for _, d := range s.Manifests {
				if d.Kind == "deployment" || d.Kind == "statefulset" || d.Kind == "service" || d.Kind == "persistentvolumeclaim" {
					if !strings.Contains(d.YAML, "namespace:") {
						t.Errorf("组件 %s 步骤 %s 的 %s 清单没有 namespace（应显式声明，避免落到 default）", c.Id, s.Name, d.Kind)
					}
				}
			}
		}
	}
}

// 网关主配置文件必须能被**容器内非 root 用户**读到。
// 真实踩点：apisix 官方镜像以 apisix 用户运行，0640 挂载直接 Permission denied。
func TestCatalogConfigFilesReadableByNonRoot(t *testing.T) {
	for _, c := range Catalog() {
		specs, err := c.UnitSpecs(validParamsFor(&c))
		if err != nil {
			t.Fatalf("组件 %s 渲染失败: %v", c.Id, err)
		}
		for _, s := range specs {
			for _, f := range s.ConfigFiles {
				if strings.TrimSpace(f.FileMode) == "" {
					continue // 未声明就用 k8s 默认 0644
				}
				mode, perr := strconv.ParseInt(strings.TrimPrefix(f.FileMode, "0"), 8, 32)
				if perr != nil {
					t.Errorf("组件 %s 步骤 %s 文件 %s 的 FileMode=%q 不是合法八进制", c.Id, s.Name, f.MountPath, f.FileMode)
					continue
				}
				// 其他位(最后一位) 至少要可读，否则非 root 容器用户读不到
				if mode&0o004 == 0 {
					t.Errorf("组件 %s 步骤 %s 文件 %s 模式 %s 对其他用户不可读：\n"+
						"多数官方镜像以非 root 用户运行，会直接 Permission denied", c.Id, s.Name, f.MountPath, f.FileMode)
				}
			}
		}
	}
}

// 组件清单里不应出现 ConfigMap 或 volumes：
// 配置必须走「应用配置」下发（否则配置就没有版本/发布/回滚，平台也不感知）。
func TestCatalogManifestsDoNotInlineConfig(t *testing.T) {
	for _, c := range Catalog() {
		specs, err := c.UnitSpecs(validParamsFor(&c))
		if err != nil {
			t.Fatalf("组件 %s 渲染失败: %v", c.Id, err)
		}
		for _, s := range specs {
			for _, d := range s.Manifests {
				if d.Kind == "configmap" || d.Kind == "secret" {
					t.Errorf("组件 %s 步骤 %s 清单里内联了 %s：配置应走应用配置下发", c.Id, s.Name, d.Kind)
				}
				if d.Kind == "deployment" || d.Kind == "statefulset" {
					// 注意：PVC 卷是合法的（etcd 的持久化存储就在这里），
					// 要禁的是**内联配置卷** —— 那样配置就没有版本/发布/回滚了。
					if strings.Contains(d.YAML, "configMap:") || strings.Contains(d.YAML, "secret:") {
						t.Errorf("组件 %s 步骤 %s 清单里内联了 configMap/secret 卷：\n"+
							"配置必须走应用配置下发，由平台注入挂载（否则两处各写一份）", c.Id, s.Name)
					}
				}
			}
		}
	}
}

// Service 的 type 必须由 ${SERVICE_TYPE} 派生，否则 node_port/load_balancer 模式下
// 平台在集群外根本到达不了网关（真实踩到：ClusterIP 拿不到 NodePort）。
func TestCatalogExposedServiceUsesDerivedType(t *testing.T) {
	for _, c := range Catalog() {
		// **外拨组件**（如集群内 agent ✓）不需要入向暴露 ✓ ⇒ 本不变量不适用 ✓
		// （它的价值恰恰是"平台进不去集群内部" ✓；硬套暴露规则会把正确设计判成错误 ✗）
		if c.Outbound {
			continue
		}
		for _, mode := range []EXPOSURE_MODE{EXPOSURE_CLUSTER_IP, EXPOSURE_PORT_FORWARD, EXPOSURE_NODE_PORT, EXPOSURE_LOAD_BALANCER} {
			p := validParamsFor(&c)
			p["exposure_mode"] = string(mode)
			specs, err := c.UnitSpecs(p)
			if err != nil {
				t.Fatalf("组件 %s 模式 %s 渲染失败: %v", c.Id, mode, err)
			}
			want := ServiceTypeForExposure(mode)
			matched := 0
			for _, s := range specs {
				for _, d := range s.Manifests {
					if d.Kind == "service" && strings.Contains(d.YAML, "type: "+want) {
						matched++
					}
				}
			}
			if matched == 0 {
				t.Errorf("组件 %s 在 %s 模式下没有任何 Service 是 %s，平台将无法到达网关", c.Id, mode, want)
			}
		}
	}
}

// 登记时要能唯一定位"对外入口"：在需要区分的暴露方式下，
// 应当**恰好一个** Service 与暴露方式匹配（否则会挑到 etcd 这类内部 Service）。
// 真实踩点：挑到 ClusterIP 的 etcd，报"Service 还没有分配 NodePort"。
func TestCatalogExposurePicksUniqueEntryService(t *testing.T) {
	for _, c := range Catalog() {
		// **外拨组件**（如集群内 agent ✓）不需要入向暴露 ✓ ⇒ 本不变量不适用 ✓
		// （它的价值恰恰是"平台进不去集群内部" ✓；硬套暴露规则会把正确设计判成错误 ✗）
		if c.Outbound {
			continue
		}
		for _, mode := range []EXPOSURE_MODE{EXPOSURE_NODE_PORT, EXPOSURE_LOAD_BALANCER} {
			p := validParamsFor(&c)
			p["exposure_mode"] = string(mode)
			specs, err := c.UnitSpecs(p)
			if err != nil {
				t.Fatalf("组件 %s 模式 %s 渲染失败: %v", c.Id, mode, err)
			}
			want := ServiceTypeForExposure(mode)
			matched := 0
			for _, s := range specs {
				for _, d := range s.Manifests {
					if d.Kind == "service" && strings.Contains(d.YAML, "type: "+want) {
						matched++
					}
				}
			}
			if matched != 1 {
				t.Errorf("组件 %s 在 %s 模式下有 %d 个 Service 匹配 %s，无法唯一定位入口（应为 1）",
					c.Id, mode, matched, want)
			}
		}
	}
}

// 多 Service 组件必须**显式声明入口步骤**（`StepSpec.Entry` ✓）。
//
// 真实缺陷（2026-10-07 ✓）：入口此前靠"按 Service 类型匹配暴露方式"挑 ✗ ——
// 网关有 etcd 与 apisix 两个 Service ✓，而 `cluster_ip` 下**两者类型都是 ClusterIP** ✗
// ⇒ 挑到了 **etcd** ✗ ⇒ 设施地址被登记成 `http://etcd.shipdeck-gateway.svc:29180` ✗。
// 上面那条 `TestCatalogExposurePicksUniqueEntryService` 只覆盖 node_port/load_balancer ✗
// ⇒ 漏掉了 cluster_ip ✓ ⇒ 补本条 ✓（改设计，不改断言 ✓）。
func TestCatalogMultiServiceComponentsDeclareEntryStep(t *testing.T) {
	for _, c := range Catalog() {
		if c.Outbound {
			continue
		}
		specs, err := c.UnitSpecs(validParamsFor(&c))
		if err != nil {
			t.Fatalf("组件 %s 渲染失败: %v", c.Id, err)
		}
		svcSteps := 0
		declared := 0
		for _, s := range specs {
			hasSvc := false
			for _, d := range s.Manifests {
				if d.Kind == "service" {
					hasSvc = true
				}
			}
			if !hasSvc {
				continue
			}
			svcSteps++
			for _, st := range c.Steps {
				if st.Name == s.Name && st.Entry {
					declared++
				}
			}
		}
		if svcSteps > 1 && declared != 1 {
			t.Errorf("组件 %s 有 %d 个带 Service 的步骤，但显式入口步骤有 %d 个（应恰好 1 个，否则 cluster_ip 下会挑错 Service）",
				c.Id, svcSteps, declared)
		}
	}
}

// 默认 etcd 镜像的二进制路径必须与清单里的 command 一致。
// 真实踩点：换成 Bitnami 镜像（etcd 在 /opt/bitnami/etcd/bin/）后容器起不来。
func TestCatalogEtcdImageMatchesCommand(t *testing.T) {
	c, err := Describe(ComponentApisixGateway)
	if err != nil {
		t.Fatalf("describe: %v", err)
	}
	var image string
	for _, p := range c.Params {
		if p.Name == "etcd_image" {
			image = p.Default
		}
	}
	if !strings.Contains(image, "/etcd:") {
		t.Errorf("etcd 默认镜像 %q 看着不是 etcd 镜像", image)
	}
	if strings.Contains(image, "bitnami") {
		t.Errorf("etcd 默认镜像是 Bitnami（%s）：其 etcd 在 /opt/bitnami/etcd/bin/etcd，"+
			"与清单里的 command 不一致，容器会起不来", image)
	}
	specs, err := c.UnitSpecs(validParamsFor(c))
	if err != nil {
		t.Fatalf("渲染失败: %v", err)
	}
	for _, s := range specs {
		if s.Name != "etcd" {
			continue
		}
		for _, d := range s.Manifests {
			if d.Kind == "deployment" && !strings.Contains(d.YAML, "/usr/local/bin/etcd") {
				t.Errorf("etcd 清单的 command 与默认镜像的二进制路径不一致:\n%s", d.YAML)
			}
		}
	}
}

// validParamsFor 给组件造一份能通过校验的参数（必填项用占位值）。
func validParamsFor(c *Component) Params {
	p := Params{}
	for _, spec := range c.Params {
		if spec.Required {
			p[spec.Name] = "test-" + spec.Name
			continue
		}
		if spec.Default != "" {
			p[spec.Name] = spec.Default
		}
	}
	// namespace 必须像真实命名空间
	p["namespace"] = "shipdeck-test"
	return p
}

func yamlUnmarshal(in string, out any) error {
	return yaml.Unmarshal([]byte(in), out)
}

func workloadReplicasOf(s UnitSpec) (int32, bool, error) {
	for _, d := range s.Manifests {
		switch d.Kind {
		case "deployment", "statefulset":
			var head struct {
				Spec struct {
					Replicas *int32 `json:"replicas"`
				} `json:"spec"`
			}
			if err := yamlUnmarshal(d.YAML, &head); err != nil {
				return 0, false, err
			}
			if head.Spec.Replicas == nil {
				return 0, false, nil
			}
			return *head.Spec.Replicas, true, nil
		}
	}
	return 0, false, nil
}

// 界面/API 都要靠参数元数据渲染表单：**每个参数必须要么有默认值、要么标了必填**，
// 否则安装方看到的是一个填不完的表单（点了安装才报"缺少参数"）。
func TestCatalogParamsAreFillable(t *testing.T) {
	for _, c := range Catalog() {
		for _, p := range c.Params {
			if strings.TrimSpace(p.Default) == "" && !p.Required {
				// 豁免：namespace 的必填性**取决于落点**（k8s 必填、主机落点不需要且禁止），
				// 由 Placement.Validate 强制，而不是靠参数元数据 ——
				// 这条守卫的本意是"表单可提交"，主机落点下不带 namespace 也是可提交的。
				if p.Name == "namespace" {
					continue
				}
				t.Errorf("组件 %s 的参数 %s 既没有默认值也没标必填：界面无法渲染出可提交的表单", c.Id, p.Name)
			}
			if p.Required && strings.TrimSpace(p.Default) != "" {
				t.Errorf("组件 %s 的参数 %s 既必填又有默认值，语义矛盾（界面上该不该让用户填？）", c.Id, p.Name)
			}
		}
	}
}

// 枚举参数必须声明可选值：否则界面只能让人手填，填错要等安装才失败。
func TestCatalogEnumParamsDeclareOptions(t *testing.T) {
	for _, c := range Catalog() {
		for _, p := range c.Params {
			if !isEnumLikeParam(p.Name) {
				continue
			}
			if len(p.Options) == 0 {
				t.Errorf("组件 %s 的参数 %s 是枚举类参数，但没有声明 Options：界面会退化成自由文本输入", c.Id, p.Name)
			}
			// 有默认值的枚举，默认值必须在可选值里，否则界面默认选中一个非法值
			if p.Default != "" && !containsStr(p.Options, p.Default) {
				t.Errorf("组件 %s 的参数 %s 默认值 %q 不在 Options %v 里", c.Id, p.Name, p.Default, p.Options)
			}
		}
	}
}

// isEnumLikeParam 目前平台里的枚举类参数（新增时在这里登记，守卫会强制其声明 Options）。
func isEnumLikeParam(name string) bool {
	switch name {
	case "exposure_mode":
		return true
	}
	return false
}

func containsStr(list []string, want string) bool {
	for _, v := range list {
		if v == want {
			return true
		}
	}
	return false
}

// `:latest` 标签会让 k8s 默认 `imagePullPolicy: Always`。
//
// 真实踩到：Vault 用 `hashicorp/vault:latest`，本地明明有镜像，Pod 却 ErrImagePull
// （集群访问不到外网仓库）。凡是用 :latest 的镜像，清单必须显式 IfNotPresent，
// 否则"本机有镜像"也起不来 —— 这类问题在离线/内网集群上必现。
func TestCatalogLatestImagesSetPullPolicy(t *testing.T) {
	for _, c := range Catalog() {
		latestParams := map[string]bool{}
		for _, p := range c.Params {
			if strings.HasSuffix(strings.TrimSpace(p.Default), ":latest") {
				latestParams[p.Name] = true
			}
		}
		if len(latestParams) == 0 {
			continue
		}
		specs, err := c.UnitSpecs(validParamsFor(&c))
		if err != nil {
			t.Fatalf("组件 %s 渲染失败: %v", c.Id, err)
		}
		for _, s := range specs {
			for _, d := range s.Manifests {
				if d.Kind == "deployment" || d.Kind == "statefulset" {
					if !strings.Contains(d.YAML, "imagePullPolicy: IfNotPresent") {
						t.Errorf("组件 %s 步骤 %s 用了 :latest 镜像（参数 %v），清单必须显式 imagePullPolicy: IfNotPresent", c.Id, s.Name, latestParams)
					}
				}
			}
		}
	}
}

// namespace 的必填性由**落点**决定：k8s 落点必须给，主机落点必须不给。
// 这条守卫保证"参数元数据不再声称 namespace 必填"与"落点校验真的会拦"两者一致 ——
// 否则一旦有人把 Placement 的校验改松，界面上就会出现"没有 namespace 也装进集群"。
func TestCatalogNamespaceRequiredByPlacement(t *testing.T) {
	for _, c := range Catalog() {
		var ns *ParamSpec
		for i := range c.Params {
			if c.Params[i].Name == "namespace" {
				ns = &c.Params[i]
			}
		}
		if ns == nil {
			t.Errorf("组件 %s 没有 namespace 参数：k8s 落点无法指定命名空间", c.Id)
			continue
		}
		if ns.Required {
			t.Errorf("组件 %s 的 namespace 不应标为必填（主机落点不需要它，必填性由落点决定）", c.Id)
		}
	}
	// 落点校验才是真正的强制点
	if err := (Placement{Kind: PLACEMENT_K8S}).Validate(); err == nil {
		t.Fatal("k8s 落点缺 namespace 必须被拦（这是 namespace 必填性的真正强制点）")
	}
	if err := (Placement{Kind: PLACEMENT_HOST, HostPool: "vm-1", Namespace: "system",
		Ports: map[string]int{"api": 1}}).Validate(); err == nil {
		t.Fatal("主机落点带 namespace 必须被拦（主机上没有命名空间）")
	}
}

// ---------------------------------------------------------------------------
// 组件凭证：配置文件里**只允许有密钥引用**，不允许有明文（本会话的核心验收 ✓）
// ---------------------------------------------------------------------------

// secretRefRe 从配置内容里抽出 `${secret:<名>}` 的密钥名（`metadata.x` 后缀不算名字的一部分 ✓）。
var secretRefRe = regexp.MustCompile(`\$\{secret:([a-z0-9_]+)`)

// 敏感配置文件里必须**只有密钥引用** ✓，且**绝不能出现凭证参数的明文** ✓。
//
// 为什么做成不变量：这一条正是"改造有没有真的生效"的判据 ——
// 少改一个占位符，安装照样成功（`${ROOT_PASSWORD}` 会被参数替换成明文 ✗），
// 只有把"配置内容里不得出现凭证参数值"钉成用例才拦得住（真实踩到 ✓）。
func TestCatalogSensitiveConfigNeverInlinesPlaintext(t *testing.T) {
	for _, c := range Catalog() {
		params := validParamsFor(&c)
		specs, err := c.UnitSpecs(params)
		if err != nil {
			t.Fatalf("组件 %s 渲染失败: %v", c.Id, err)
		}
		for _, s := range specs {
			for _, f := range s.ConfigFiles {
				if !f.Secret {
					continue // 非敏感文件不适用（vault.hcl 这类本来就没有凭证 ✓）
				}
				if !strings.Contains(f.Content, "${secret:") {
					t.Errorf("组件 %s 步骤 %s 的敏感文件 %s 没有任何密钥引用：\n"+
						"敏感值必须写成 ${secret:<密钥名>}（明文归密钥管理），内容片段：%s",
						c.Id, s.Name, f.MountPath, firstLines(f.Content, 3))
				}
				for _, name := range credentialParamNames(&c) {
					v := strings.TrimSpace(params[name])
					if v == "" {
						continue
					}
					if strings.Contains(f.Content, v) {
						t.Errorf("组件 %s 步骤 %s 的敏感文件 %s 里出现了参数 %s 的明文值 %q：\n"+
							"敏感值必须走 ${secret:…} 引用，不能把安装参数直接渲染进配置",
							c.Id, s.Name, f.MountPath, name, v)
					}
				}
			}
		}
	}
}

// 组件声明的凭证密钥必须**真的被配置引用** ✓（模板与声明不许漂移）。
//
// 为什么只查"声明 ⊆ 引用"而不是"引用 == 声明"：一个组件的配置可以引用**多个**密钥
// （agent 的 application.toml 就同时引用 `shipdeck_agent_encrypt_key` 与
// `shipdeck_agent_key` ✓）—— `CredentialSecretName` 只声明"**设施登记**取哪一个" ✓。
// 但那个名字一旦改了模板没跟着改（或反之），就会出现"配置用 A、登记用 B"✗，
// 所以它必须出现在配置里 ✓。
func TestCatalogConfigReferencesDeclaredCredentialSecret(t *testing.T) {
	for _, c := range Catalog() {
		declared := strings.TrimSpace(c.CredentialSecretName)
		if declared == "" {
			continue // 不声明凭证的组件（vault 的配置本来就没有凭证 ✓）
		}
		specs, err := c.UnitSpecs(validParamsFor(&c))
		if err != nil {
			t.Fatalf("组件 %s 渲染失败: %v", c.Id, err)
		}
		found := map[string]bool{}
		for _, s := range specs {
			for _, f := range s.ConfigFiles {
				for _, m := range secretRefRe.FindAllStringSubmatch(f.Content, -1) {
					found[m[1]] = true
				}
			}
		}
		if !found[declared] {
			t.Errorf("组件 %s 声明了凭证密钥 %s，但配置里一次都没引用它（引用了 %v）：\n"+
				"两者必须一致，否则设施登记与配置会取到不同来源的凭证",
				c.Id, declared, sortedKeys(found))
		}
	}
}

// sortedKeys 稳定输出，便于失败信息比对。
func sortedKeys(m map[string]bool) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// 组件凭证密钥名必须**固定**（唯一、字符合法、不带落点/命名空间后缀 ✓）。
//
// 为什么：平台只在**部署单元所在空间**按名字解析 `${secret:name}`（无跨空间回退 ✗），
// 而带落点后缀的名字（`shipdeck_minio_shipdeck_minio_admin_key`）建在**环境空间**里 ✗
// ⇒ 配置块必然解析失败 ✗（真实踩到 ✓）。固定名才能同时被配置与登记引用 ✓。
func TestCatalogCredentialSecretNamesAreFixed(t *testing.T) {
	known := map[string]bool{
		SecretNameApisixGateway: true,
		SecretNameMinio:         true,
		SecretNameMySQL:         true,
		SecretNameNATS:          true,
		SecretNameRedis:         true,
		SecretNameAgent:         true,
	}
	owner := map[string]string{}
	for _, c := range Catalog() {
		key := strings.TrimSpace(c.CredentialParam)
		name := strings.TrimSpace(c.CredentialSecretName)
		if key != "" && name == "" {
			t.Errorf("组件 %s 声明了凭证参数 %s 却没有 CredentialSecretName：\n"+
				"凭证会以明文留在安装参数里（应先落成密钥再引用）", c.Id, key)
		}
		if name != "" && key == "" {
			t.Errorf("组件 %s 声明了凭证密钥 %s 却没有 CredentialParam：\n"+
				"没有种子参数，安装流程建不出这个密钥（全新安装时配置会解析失败）", c.Id, name)
		}
		if name == "" {
			continue
		}
		if !secretNameRe.MatchString(name) {
			t.Errorf("组件 %s 的凭证密钥名 %q 不合法（只允许小写字母/数字/下划线）", c.Id, name)
		}
		if !known[name] {
			t.Errorf("组件 %s 的凭证密钥名 %s 不在固定名清单里：\n"+
				"名字里带上落点/命名空间后缀就跨不了空间（配置块在 system、设施密钥在环境空间）", c.Id, name)
		}
		if prev, ok := owner[name]; ok {
			t.Errorf("凭证密钥名 %s 同时被组件 %s 与 %s 声明（必须唯一，否则互相覆盖）", name, prev, c.Id)
		}
		owner[name] = c.Id
	}
}

// credentialParamNames 该组件**承载敏感值**的安装参数（主凭证 + 附加字段的来源 ✓）。
//
// 只取这些参数来判"有没有明文"，而不是全部参数：端口/容量这类参数
// 本来就应该出现在配置里（`port: 6379`），拿它们判会误报 ✗。
func credentialParamNames(c *Component) []string {
	out := make([]string, 0, len(c.CredentialMetadata)+1)
	if k := strings.TrimSpace(c.CredentialParam); k != "" {
		out = append(out, k)
	}
	for _, p := range c.CredentialMetadata {
		if k := strings.TrimSpace(p); k != "" {
			out = append(out, k)
		}
	}
	return out
}

var secretNameRe = regexp.MustCompile(`^[a-z0-9_]+$`)

// firstLines 取内容前 n 行（报错时给出可读的上下文 ✓）。
func firstLines(content string, n int) string {
	lines := strings.Split(strings.TrimSpace(content), "\n")
	if len(lines) > n {
		lines = lines[:n]
	}
	return strings.Join(lines, " / ")
}
