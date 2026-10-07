package systemcomponent

import (
	"strings"
	"testing"
)

func TestDescribeCatalog(t *testing.T) {
	if len(Catalog()) == 0 {
		t.Fatal("组件目录不应为空")
	}
	c, err := Describe(ComponentApisixGateway)
	if err != nil {
		t.Fatalf("describe: %v", err)
	}
	if c.AppName != SystemAppName {
		t.Fatalf("组件必须挂在内置应用下（单元强制要求 app_id），got %q", c.AppName)
	}
	if len(c.Steps) < 2 {
		t.Fatalf("网关至少要有 etcd + apisix 两步，got %d", len(c.Steps))
	}
	if _, err := Describe("not-exist"); err == nil {
		t.Fatal("未知组件应当报错")
	}
}

// 安装顺序必须由组件定义保证：etcd 起不来，网关的 config.yaml 连不上 etcd。
func TestUnitSpecsOrdered(t *testing.T) {
	c, err := Describe(ComponentApisixGateway)
	if err != nil {
		t.Fatalf("describe: %v", err)
	}
	specs, err := c.UnitSpecs(testParams())
	if err != nil {
		t.Fatalf("unit specs: %v", err)
	}
	if len(specs) != 2 {
		t.Fatalf("want 2 specs, got %d", len(specs))
	}
	if specs[0].Name != "etcd" || specs[1].Name != "apisix" {
		t.Fatalf("顺序不对: %s, %s", specs[0].Name, specs[1].Name)
	}
	if specs[0].Order >= specs[1].Order {
		t.Fatal("Order 必须递增")
	}
	for _, s := range specs {
		if strings.TrimSpace(s.ServiceName) == "" {
			t.Fatalf("步骤 %s 缺少归属服务（单元强制要求 service_id）", s.Name)
		}
		if len(s.Manifests) == 0 {
			t.Fatalf("步骤 %s 没有解析出任何清单", s.Name)
		}
	}
}

// 参数必须真的替换进清单（否则部署到集群的是带 ${} 的废 YAML）。
func TestUnitSpecsSubstitutesParams(t *testing.T) {
	c, _ := Describe(ComponentApisixGateway)
	specs, err := c.UnitSpecs(func() Params {
		p := testParams()
		p["storage_size"] = "5Gi"
		p["apisix_image"] = "registry.local/apisix:custom"
		return p
	}())
	if err != nil {
		t.Fatalf("unit specs: %v", err)
	}

	etcd := specs[0]
	kinds := map[string]string{}
	for _, d := range etcd.Manifests {
		kinds[d.Kind] = d.YAML
	}
	pvc, ok := kinds["persistentvolumeclaim"]
	if !ok {
		t.Fatalf("etcd 步骤必须带 PVC（路由表不能丢），got %v", keysOf(kinds))
	}
	if !strings.Contains(pvc, "storage: 5Gi") {
		t.Fatalf("存储参数未替换进 PVC:\n%s", pvc)
	}
	dep := kinds["deployment"]
	if !strings.Contains(dep, "namespace: apisix-test") {
		t.Fatalf("命名空间参数未替换:\n%s", dep)
	}
	if strings.Contains(dep, "${") {
		t.Fatalf("清单里还残留占位符:\n%s", dep)
	}

	apisix := specs[1]
	if apisix.Image != "registry.local/apisix:custom" {
		t.Fatalf("镜像应来自参数，got %q", apisix.Image)
	}
	foundImage := false
	for _, d := range apisix.Manifests {
		if strings.Contains(d.YAML, "registry.local/apisix:custom") {
			foundImage = true
		}
	}
	if !foundImage {
		t.Fatal("APISIX 步骤清单里没有替换后的镜像")
	}
}

func TestUnitSpecsRequiresNamespace(t *testing.T) {
	c, _ := Describe(ComponentApisixGateway)
	if _, err := c.UnitSpecs(Params{}); err == nil {
		t.Fatal("namespace 是必填参数，缺失应当报错")
	}
}

func TestResolveParamsAppliesDefaults(t *testing.T) {
	c, _ := Describe(ComponentApisixGateway)
	p, err := c.ResolveParams(testParams())
	if err != nil {
		t.Fatalf("resolve: %v", err)
	}
	if p["apisix_image"] == "" || p["data_port"] == "" {
		t.Fatalf("默认值未生效: %v", p)
	}
}

// 清单里写了 ${X} 但组件没声明参数 x —— 这是定义错误，必须报出来，
// 绝不能把带占位符的 YAML 发到集群。
func TestRenderStepRejectsUndeclaredPlaceholder(t *testing.T) {
	broken := &Component{
		Id:         "broken",
		ImageParam: "namespace",
		Params:     []ParamSpec{{Name: "namespace", Required: true}},
		Steps:      []StepSpec{{Name: "apisix", ManifestFile: "apisix/20-apisix.yaml"}},
	}
	_, err := broken.UnitSpecs(Params{"namespace": "x", "admin_key": "k"})
	if err == nil {
		t.Fatal("未声明的占位符必须报错")
	}
	if !strings.Contains(err.Error(), "未声明") {
		t.Fatalf("错误信息应指出未声明占位符，got: %v", err)
	}
}

func TestUnitSpecsDeterministic(t *testing.T) {
	c, _ := Describe(ComponentApisixGateway)
	in := testParams()
	a, err := c.UnitSpecs(in)
	if err != nil {
		t.Fatalf("first: %v", err)
	}
	b, err := c.UnitSpecs(in)
	if err != nil {
		t.Fatalf("second: %v", err)
	}
	if len(a) != len(b) {
		t.Fatal("步骤数不一致")
	}
	for i := range a {
		if a[i].Name != b[i].Name || len(a[i].Manifests) != len(b[i].Manifests) {
			t.Fatalf("步骤 %d 结果不稳定", i)
		}
		for j := range a[i].Manifests {
			if a[i].Manifests[j].Kind != b[i].Manifests[j].Kind ||
				a[i].Manifests[j].YAML != b[i].Manifests[j].YAML {
				t.Fatalf("步骤 %d 文档 %d 内容不稳定", i, j)
			}
		}
	}
}

func keysOf(m map[string]string) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	return out
}

// testParams 一份可用的安装参数（admin_key 是必填项，刻意没有默认值）。
func testParams() Params {
	return Params{"namespace": "apisix-test", "admin_key": "test-admin-key"}
}

// admin_key 必须由安装方提供：APISIX 的默认 key 人人皆知，给默认值等于没有认证。
func TestUnitSpecsRequiresAdminKey(t *testing.T) {
	c, _ := Describe(ComponentApisixGateway)
	if _, err := c.UnitSpecs(Params{"namespace": "apisix-test"}); err == nil {
		t.Fatal("缺少 admin_key 应当报错")
	}
}

// 网关配置文件走「应用配置」，必须包含 config.yaml 与两个插件源码。
func TestUnitSpecsDeclaresConfigFiles(t *testing.T) {
	c, _ := Describe(ComponentApisixGateway)
	specs, err := c.UnitSpecs(testParams())
	if err != nil {
		t.Fatalf("unit specs: %v", err)
	}
	var apisix UnitSpec
	for _, s := range specs {
		if s.Name == "apisix" {
			apisix = s
		}
	}
	if len(apisix.ConfigFiles) != 3 {
		t.Fatalf("apisix 步骤应有 3 个配置文件，got %d", len(apisix.ConfigFiles))
	}
	byPath := map[string]ConfigFileSpec{}
	for _, f := range apisix.ConfigFiles {
		byPath[f.MountPath] = f
	}
	cfg, ok := byPath["/usr/local/apisix/conf/config.yaml"]
	if !ok {
		t.Fatalf("缺少 config.yaml: %v", byPath)
	}
	if !cfg.Secret {
		t.Fatal("config.yaml 含 admin_key，必须按密文下发")
	}
	// **配置里只允许出现密钥引用** ✓（明文在密钥管理里 ✓，见 CredentialSecretName ✓）
	if strings.Contains(cfg.Content, "test-admin-key") {
		t.Fatal("config.yaml 里出现了 admin_key 明文：敏感值必须走 ${secret:…} 引用")
	}
	if !strings.Contains(cfg.Content, "${secret:"+SecretNameApisixGateway+"}") {
		t.Fatalf("config.yaml 必须引用组件声明的凭证密钥 %s:\n%s", SecretNameApisixGateway, cfg.Content)
	}
	if !strings.Contains(cfg.Content, "shipdeck-admit") {
		t.Fatal("插件清单里必须包含 shipdeck-admit，否则插件不会被加载")
	}
	// 参数类占位符必须替换干净（只允许留下 ${secret:…} 这类**平台引用** ✓）
	if leftover := unresolvedPlaceholder.FindString(cfg.Content); leftover != "" {
		t.Fatalf("配置里还残留未解析的参数占位符 %s:\n%s", leftover, cfg.Content)
	}
	// 插件源码来自平台内嵌（随平台版本下发），不是 catalog 里的副本；
	// 且必须与主配置**分块** ✓（块级格式表达不了 yaml+lua 混合 ✗）
	admit, ok := byPath["/usr/local/apisix/apisix/plugins/shipdeck-admit.lua"]
	if !ok || len(admit.Content) < 1000 {
		t.Fatalf("缺少内嵌的 shipdeck-admit 插件源码，got %d bytes", len(admit.Content))
	}
	if admit.BlockName != apisixPluginsBlock {
		t.Fatalf("插件必须与主配置分块（BlockName=%q），否则块级格式只能二选一", admit.BlockName)
	}
	dye, ok := byPath["/usr/local/apisix/apisix/plugins/shipdeck-dye.lua"]
	if !ok || len(dye.Content) < 500 {
		t.Fatalf("缺少内嵌的 shipdeck-dye 插件源码，got %d bytes", len(dye.Content))
	}
	if dye.BlockName != apisixPluginsBlock {
		t.Fatalf("两个插件必须落在同一个插件块里，got BlockName=%q", dye.BlockName)
	}
}

// etcd 步骤不带配置文件；容器内路径必须是绝对路径。
func TestConfigFileMountPathsAreAbsolute(t *testing.T) {
	c, _ := Describe(ComponentApisixGateway)
	specs, _ := c.UnitSpecs(testParams())
	for _, s := range specs {
		for _, f := range s.ConfigFiles {
			if !strings.HasPrefix(f.MountPath, "/") {
				t.Fatalf("挂载路径必须绝对: %s", f.MountPath)
			}
		}
		if s.Name == "etcd" && len(s.ConfigFiles) != 0 {
			t.Fatalf("etcd 步骤不应有配置文件，got %d", len(s.ConfigFiles))
		}
	}
}

// 暴露方式与 Service 类型必须联动。
// 真实踩点：选 node_port 但 Service 还是 ClusterIP，登记时读不到 NodePort 直接失败。
func TestDerivedServiceTypeFollowsExposureMode(t *testing.T) {
	c, _ := Describe(ComponentApisixGateway)
	cases := map[string]string{
		"cluster_ip":    "ClusterIP",
		"port_forward":  "ClusterIP",
		"node_port":     "NodePort",
		"load_balancer": "LoadBalancer",
	}
	for mode, want := range cases {
		p := testParams()
		p["exposure_mode"] = mode
		specs, err := c.UnitSpecs(p)
		if err != nil {
			t.Fatalf("%s: %v", mode, err)
		}
		var svcYAML string
		for _, s := range specs {
			if s.Name != "apisix" {
				continue
			}
			for _, d := range s.Manifests {
				if d.Kind == "service" {
					svcYAML = d.YAML
				}
			}
		}
		if svcYAML == "" {
			t.Fatalf("%s: 没找到 Service 清单", mode)
		}
		if !strings.Contains(svcYAML, "type: "+want) {
			t.Fatalf("%s 时 Service 类型应为 %s:\n%s", mode, want, svcYAML)
		}
		if strings.Contains(svcYAML, "${") {
			t.Fatalf("%s: Service 清单里还残留占位符:\n%s", mode, svcYAML)
		}
	}
}

// 镜像必须能拆成 ref + tag：部署校验要求 artifact_tag，只给 ref 会被拒。
func TestSplitImage(t *testing.T) {
	cases := []struct {
		in      string
		ref     string
		tag     string
		wantErr bool
	}{
		{"docker.m.daocloud.io/apache/apisix:3.18.0-debian", "docker.m.daocloud.io/apache/apisix", "3.18.0-debian", false},
		{"apache/apisix:3.18.0", "apache/apisix", "3.18.0", false},
		{"apisix:3.18.0", "apisix", "3.18.0", false},
		// 端口里的 ":" 不能当 tag 分隔符
		{"host:5000/apisix:1.0", "host:5000/apisix", "1.0", false},
		{"", "", "", true},
		{"apache/apisix", "", "", true},        // 无 tag：必须报错，而不是悄悄发个 repo 上去
		{"apisix@sha256:abc123", "", "", true}, // digest 形式暂不支持
	}
	for _, c := range cases {
		ref, tag, err := SplitImage(c.in)
		if c.wantErr {
			if err == nil {
				t.Fatalf("%q 应当报错，got ref=%q tag=%q", c.in, ref, tag)
			}
			continue
		}
		if err != nil {
			t.Fatalf("%q: %v", c.in, err)
		}
		if ref != c.ref || tag != c.tag {
			t.Fatalf("%q → ref=%q tag=%q，want ref=%q tag=%q", c.in, ref, tag, c.ref, c.tag)
		}
	}
}

// 每个步骤必须能用**自己的**镜像。
// 真实踩点：组件级只有一个 ImageParam，结果 etcd 步骤被塞了 apisix 镜像，
// 容器起不来（exec: "/usr/local/bin/etcd": no such file or directory）。
func TestUnitSpecsUsesPerStepImage(t *testing.T) {
	c, _ := Describe(ComponentApisixGateway)
	specs, err := c.UnitSpecs(testParams())
	if err != nil {
		t.Fatalf("unit specs: %v", err)
	}
	images := map[string]string{}
	for _, s := range specs {
		images[s.Name] = s.Image
	}
	if !strings.Contains(images["etcd"], "etcd") {
		t.Fatalf("etcd 步骤必须用 etcd 镜像，got %q", images["etcd"])
	}
	if !strings.Contains(images["apisix"], "apisix") {
		t.Fatalf("apisix 步骤必须用 apisix 镜像，got %q", images["apisix"])
	}
	if images["etcd"] == images["apisix"] {
		t.Fatal("两个步骤的镜像不能相同")
	}
}
