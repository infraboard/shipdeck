package impl

import (
	"os"
	"strings"
	"testing"

	"github.com/infraboard/shipdeck/server/cmdb/facility"
	"github.com/infraboard/shipdeck/server/flow/secret"
	deployunit "github.com/infraboard/shipdeck/server/mdeploy/deploy_unit"
	systemcomponent "github.com/infraboard/shipdeck/server/mdeploy/system_component"
)

// 本文件覆盖「验收时才暴露、但本质是请求构造问题」的三条集成契约。
// 它们不需要 DB：把决策抽成纯构造函数后，断言"请求里到底带了什么"即可。

// E2E-4：单元落点必须与清单里的 ${NAMESPACE} 一致。
// 真实踩点：落点为空 → 平台以为是 default，Service 被建到了 default。
func TestBuildComponentTargetCarriesManifestNamespace(t *testing.T) {
	params := systemcomponent.Params{"namespace": "shipdeck-gateway"}
	got := buildComponentTarget(InstallTarget{FacilityRef: "fac-1"}, params, "")
	if got.K8sNamespace != "shipdeck-gateway" {
		t.Fatalf("落点必须取自组件参数 namespace，got %q", got.K8sNamespace)
	}
	if got.FacilityRef != "fac-1" {
		t.Fatalf("设施引用丢失: %q", got.FacilityRef)
	}
	// 空白要清理，避免"看起来设了、实际是空"
	got2 := buildComponentTarget(InstallTarget{}, systemcomponent.Params{"namespace": "  x  "}, "")
	if got2.K8sNamespace != "x" {
		t.Fatalf("落点未去空白: %q", got2.K8sNamespace)
	}
}

// 未显式指定设施引用时必须沿用已有的 —— 否则一次"只改命名空间"的更新会把设施引用清空
// （与"整份覆盖"是同一类隐患）。
func TestBuildComponentTargetKeepsExistingFacilityRef(t *testing.T) {
	got := buildComponentTarget(InstallTarget{}, systemcomponent.Params{"namespace": "ns"}, "fac-existing")
	if got.FacilityRef != "fac-existing" {
		t.Fatalf("应沿用已有设施引用，got %q", got.FacilityRef)
	}
	// 显式指定优先
	got2 := buildComponentTarget(InstallTarget{FacilityRef: "fac-new"}, systemcomponent.Params{"namespace": "ns"}, "fac-existing")
	if got2.FacilityRef != "fac-new" {
		t.Fatalf("显式指定应优先，got %q", got2.FacilityRef)
	}
}

// E2E-5：更新单元必须**同时**带 WorkloadSpec 与 Target。
// 真实踩点：只更 WorkloadSpec → 落点修正对已存在单元永远不生效。
func TestBuildUnitUpdateRequestCarriesWorkloadAndTarget(t *testing.T) {
	existing := &deployunit.DeployUnit{}
	existing.Id = "unit-1"
	existing.Namespace = "system"
	existing.Name = "etcd"

	workload := deployunit.WorkloadSpec{ArtifactRef: "registry.k8s.io/etcd", ArtifactTag: "3.6.4-0"}
	target := deployunit.DeployTarget{K8sNamespace: "shipdeck-gateway"}

	req := buildUnitUpdateRequest(existing, workload, target)
	if req.DeployUnitId != "unit-1" || req.Namespace != "system" {
		t.Fatalf("定位信息不对: id=%q ns=%q", req.DeployUnitId, req.Namespace)
	}
	if req.WorkloadSpec == nil || req.WorkloadSpec.ArtifactRef != "registry.k8s.io/etcd" {
		t.Fatalf("WorkloadSpec 丢失: %+v", req.WorkloadSpec)
	}
	if req.Target == nil {
		t.Fatal("Target 必须带上：否则落点类修正对已存在单元永远不生效")
	}
	if req.Target.K8sNamespace != "shipdeck-gateway" {
		t.Fatalf("Target 落点不对: %q", req.Target.K8sNamespace)
	}
	// 必须是副本，不能与被调用方共享指针（否则后续改动会串）
	if req.Target == &target {
		t.Fatal("Target 应当取副本，避免与外层共享指针")
	}
}

// E2E-13：设施必须登记在**环境归属空间**（平台授权规则：仅环境归属空间可管理公共设施）。
func TestFacilityNamespaceFor(t *testing.T) {
	cases := []struct{ envNS, installNS, want string }{
		{"default", "system", "default"}, // 环境有归属空间 → 以它为准
		{"", "system", "system"},         // 拿不到 → 退回安装空间，不阻断安装
		{"  ", "system", "system"},       // 空白等同没有
		{"prod-ns", "", "prod-ns"},       // 都为空时优先环境
		{"", "", ""},                     // 都没有 → 空（交由校验报错）
	}
	for _, c := range cases {
		if got := facilityNamespaceFor(c.envNS, c.installNS); got != c.want {
			t.Fatalf("facilityNamespaceFor(%q,%q)=%q want %q", c.envNS, c.installNS, got, c.want)
		}
	}
}

func TestEnvNamespaceOfNilSafe(t *testing.T) {
	if got := envNamespaceOf(nil); got != "" {
		t.Fatalf("nil 环境应返回空: %q", got)
	}
}

// E2E-11/12：凭证密钥必须落成 ops 域、名字合法、值就是安装时的 admin_key。
func TestBuildGatewayCredentialSpec(t *testing.T) {
	rec := &systemcomponent.InstallRecord{ComponentId: "apisix-gateway", CreateBy: "admin"}
	spec := buildGatewayCredentialSpec(rec, "default", "shipdeck-apisix-gateway-x", "  secret-key-1  ")

	if spec.Domain != secret.DOMAIN_OPS {
		t.Fatalf("设施凭证必须在 ops 域（平台按 DOMAIN_OPS 读取），got %q", spec.Domain)
	}
	if spec.Namespace != "default" {
		t.Fatalf("密钥空间不对: %q", spec.Namespace)
	}
	if spec.SecretValue != "secret-key-1" {
		t.Fatalf("密钥值必须取自 admin_key 且去空白，got %q", spec.SecretValue)
	}
	if strings.ContainsAny(spec.SecretName, "-.") {
		t.Fatalf("密钥名含非法字符（只允许小写/数字/下划线）: %q", spec.SecretName)
	}
	if spec.SecretLabel["component_id"] != "apisix-gateway" {
		t.Fatalf("密钥应标注归属组件: %v", spec.SecretLabel)
	}
}

// E2E-11：登记请求必须始终携带凭证密钥 Id —— 平台校验强制要求，
// 用真实环境跑之前先在这里钉住。
func TestBuildCreateGatewayRequestAlwaysCarriesCredential(t *testing.T) {
	comp, err := systemcomponent.Describe(systemcomponent.ComponentApisixGateway)
	if err != nil {
		t.Fatalf("describe: %v", err)
	}
	rec := &systemcomponent.InstallRecord{
		Id: "install-1", ComponentId: comp.Id, EnvironmentId: "env-1",
		Namespace: "system", TargetNamespace: "shipdeck-gateway",
	}
	req := buildCreateGatewayRequest(comp, rec, "default", "127.0.0.1", 30571,
		"http://127.0.0.1:30571", "http://127.0.0.1:30793", "http://127.0.0.1:30853", "secret-id-1")

	if strings.TrimSpace(req.CredentialSecretId) == "" {
		t.Fatal("必须携带 credential_secret_id，否则设施创建被拒")
	}
	if req.Namespace != "default" {
		t.Fatalf("设施空间应取环境归属空间，got %q", req.Namespace)
	}
	if req.Address != "http://127.0.0.1:30571" || req.DataplaneURL == "" {
		t.Fatalf("地址字段未填全: %+v", req)
	}
	if len(req.Labels) == 0 {
		t.Fatal("登记必须带 managed 标签，否则无法实现接管语义")
	}
}

// 设施更新必须"先继承、再覆盖"。
// 真实踩点：只写要改的字段 → UpdateFacility 整行 Save → kind 被清成 other、
// enabled 被清成 false；连锁后果是"网关查询找不到该设施 → 重装时重复创建（已存在）"。
func TestBuildFacilityUpdateRequestInheritsUntouchedFields(t *testing.T) {
	comp, err := systemcomponent.Describe(systemcomponent.ComponentApisixGateway)
	if err != nil {
		t.Fatalf("describe: %v", err)
	}
	rec := &systemcomponent.InstallRecord{
		Id: "install-1", ComponentId: comp.Id, EnvironmentId: "env-1", Namespace: "system",
	}

	fac := &facility.Facility{}
	fac.Id = "fac-1"
	fac.Kind = facility.KIND_GATEWAY
	fac.Enabled = true
	fac.Status = facility.STATUS_ACTIVE
	fac.ShareMode = facility.SHARE_SHARED
	fac.AuthType = facility.AUTH_TOKEN
	fac.CredentialSecretId = "secret-old"
	fac.Protocol = facility.PROTOCOL_HTTP
	fac.Address = "http://old:19180"
	fac.Version = "3.18.0"
	// 网关探测写在 labels 上，更新时必须保留
	fac.Labels = map[string]string{"last_probe_ok": "true"}

	req := buildFacilityUpdateRequest(fac, comp, rec, "default", "127.0.0.1", 30571,
		"http://127.0.0.1:30571", "http://127.0.0.1:30793", "http://127.0.0.1:30853", "")

	if req.Kind != facility.KIND_GATEWAY {
		t.Fatalf("kind 必须被继承（否则设施不再是网关，重装会重复创建），got %q", req.Kind)
	}
	if !req.Enabled {
		t.Fatal("enabled 必须被继承（否则设施被停用）")
	}
	if req.Status != facility.STATUS_ACTIVE || req.ShareMode != facility.SHARE_SHARED ||
		req.AuthType != facility.AUTH_TOKEN || req.CredentialSecretId != "secret-old" || req.Version != "3.18.0" {
		t.Fatalf("未改动的字段必须继承: %+v", req.UpdateFacilitySpec)
	}
	if req.Labels["last_probe_ok"] != "true" {
		t.Fatalf("探测标签必须保留: %v", req.Labels)
	}
	if req.Labels[LabelManagedComponent] != comp.Id {
		t.Fatalf("托管标签必须写入: %v", req.Labels)
	}
	// 要改的地址字段必须被覆盖
	if req.Address != "http://127.0.0.1:30571" || req.DataplaneURL == "" || req.Port != 30571 || req.Host != "127.0.0.1" {
		t.Fatalf("地址字段未覆盖: host=%q port=%d addr=%q", req.Host, req.Port, req.Address)
	}
	if req.Namespace != "default" {
		t.Fatalf("空间应为环境归属空间: %q", req.Namespace)
	}
}

// 组件声明了密钥时，登记/更新必须把设施指向**同一个密钥 Id** ✓
// （轮换自动跟随 ✓、平台零明文 ✓）；但只在真的给了新引用时才覆盖，
// 不给就继承原值（避免误清空 ✗）。
func TestBuildFacilityUpdateRequestOverridesCredentialWhenProvided(t *testing.T) {
	comp, _ := systemcomponent.Describe(systemcomponent.ComponentApisixGateway)
	rec := &systemcomponent.InstallRecord{Id: "install-1", ComponentId: comp.Id, EnvironmentId: "env-1", Namespace: "system"}

	fac := &facility.Facility{}
	fac.Id = "fac-1"
	fac.Kind = facility.KIND_GATEWAY
	fac.CredentialSecretId = ""

	req := buildFacilityUpdateRequest(fac, comp, rec, "default", "127.0.0.1", 30571,
		"http://127.0.0.1:30571", "http://127.0.0.1:30793", "http://127.0.0.1:30853", "component-secret-1")
	if req.CredentialSecretId != "component-secret-1" {
		t.Fatalf("给了新引用时必须覆盖（补上空的 credential_secret_id），got %q", req.CredentialSecretId)
	}
}

// 本机地址等价性：localhost 与 127.0.0.1 是同一件事。
//
// 这条直接关系到"地址撞车"能否被发现：真实踩到 —— 撞车方登记的是
// http://127.0.0.1:19180，而按 localhost 写就会漏判，于是把别人的端口抢了过来。
func TestSameLocalAddress(t *testing.T) {
	cases := []struct {
		a, b string
		same bool
	}{
		{"http://127.0.0.1:19180", "http://127.0.0.1:19180", true},
		{"http://localhost:19180", "http://127.0.0.1:19180", true},
		{"http://127.0.0.1:19180/", "http://127.0.0.1:19180", true},
		{"HTTP://LOCALHOST:19180", "http://127.0.0.1:19180", true},
		{"http://[::1]:19180", "http://127.0.0.1:19180", true},
		{"http://127.0.0.1:19181", "http://127.0.0.1:19180", false},
		{"http://10.0.0.1:19180", "http://127.0.0.1:19180", false},
	}
	for _, c := range cases {
		if got := sameLocalAddress(c.a, c.b); got != c.same {
			t.Errorf("sameLocalAddress(%q,%q)=%v want %v", c.a, c.b, got, c.same)
		}
	}
}

// fac 构造用于测试的设施记录。
//
// 注意用赋值而不是复合字面量：Name/Address 都是提升字段（嵌在 CreateFacilitySpec 里），
// Go 不允许在结构体字面量里直接写提升字段。
func fac(name, addr string) *facility.Facility {
	f := &facility.Facility{}
	f.Name = name
	f.Address = addr
	return f
}

// 地址查重必须**排除自己的设施**，而且"自己"要按记录里的组件算。
//
// 真实踩到：写死成网关的设施名后，MinIO 在启动对账时把自己的设施当成冲突，
// 于是重启后再也建不起隧道 —— 症状是"设施地址在、连不通"，很难查。
func TestLocalAddressConflictExcludesOwnFacility(t *testing.T) {
	own := "shipdeck-minio-shipdeck-minio"
	others := []*facility.Facility{fac(own, "http://127.0.0.1:29000")} // 自己：不算冲突
	if got := localAddressConflict(own, "http://127.0.0.1:29000", others); got != nil {
		t.Fatalf("自己的设施不该算冲突: %+v", got)
	}

	// 别的设施占用同一地址 → 必须报冲突
	foreign := append(others, fac("local-apisix-prod", "http://127.0.0.1:29000"))
	if got := localAddressConflict(own, "http://127.0.0.1:29000", foreign); got == nil || got.Name != "local-apisix-prod" {
		t.Fatalf("应报出冲突设施 local-apisix-prod，got %+v", got)
	}

	// 不同主机名（host.docker.internal）指向的是别的东西，不算本机端口冲突
	if got := localAddressConflict(own, "http://127.0.0.1:9000",
		[]*facility.Facility{fac("dev_minio", "http://host.docker.internal:9000")}); got != nil {
		t.Fatalf("不同主机名不算冲突: %+v", got)
	}
	// localhost 与 127.0.0.1 是同一件事
	if got := localAddressConflict(own, "http://127.0.0.1:9000",
		[]*facility.Facility{fac("x", "http://localhost:9000")}); got == nil {
		t.Fatal("localhost 与 127.0.0.1 是同一件事，应判为冲突")
	}
}

// 同址≠撞车：**同一套物理网关**被多个环境各登记一条设施时，必须放行。
//
// 真实踩到（2026-10-07）：把 prod 的 `local-apisix-prod` 指向平台受管隧道的本机地址后，
// 隧道自身的查重把这条重复登记当成撞车 ⇒ `skip port-forward: local address conflict`
// ⇒ 受管隧道再也建不起来 ⇒ 网关 admin 通道整体失效（越修越坏）。
func TestSamePhysicalGatewayFacility(t *testing.T) {
	// prod 的真实登记（只读核实）：数据面/指标都指向受管隧道的本机端口
	prodMirror := &facility.Facility{}
	prodMirror.Name = "local-apisix-prod"
	prodMirror.Address = "http://127.0.0.1:29180"
	prodMirror.DataplaneURL = "http://127.0.0.1:29080"
	prodMirror.MetricsURL = "http://127.0.0.1:29091/apisix/prometheus/metrics"
	if !samePhysicalGatewayFacility(prodMirror, "127.0.0.1", 29080, 29091) {
		t.Fatal("数据面+指标都指向同一本机端口 ⇒ 同一套物理网关，必须放行（否则受管隧道建不起来）")
	}
	// localhost 写法等价
	if !samePhysicalGatewayFacility(prodMirror, "localhost", 29080, 29091) {
		t.Fatal("localhost 与 127.0.0.1 应等价")
	}

	// 另一套网关（数据面端口不同）⇒ 仍须拦下（原安全属性不变）
	otherGateway := &facility.Facility{}
	otherGateway.Name = "another-gateway"
	otherGateway.Address = "http://127.0.0.1:29180"
	otherGateway.DataplaneURL = "http://127.0.0.1:31508"
	otherGateway.MetricsURL = "http://127.0.0.1:29091/apisix/prometheus/metrics"
	if samePhysicalGatewayFacility(otherGateway, "127.0.0.1", 29080, 29091) {
		t.Fatal("数据面端口不同 ⇒ 是另一套网关，不能放行")
	}

	// 信息不全（缺 metrics）⇒ 保守判为撞车
	noMetrics := &facility.Facility{}
	noMetrics.Address = "http://127.0.0.1:29180"
	noMetrics.DataplaneURL = "http://127.0.0.1:29080"
	if samePhysicalGatewayFacility(noMetrics, "127.0.0.1", 29080, 29091) {
		t.Fatal("缺指标地址 ⇒ 不敢认定同一套网关（原行为更安全）")
	}
	// 隧道没有数据面/指标端口（如只有 admin 的组件）⇒ 不适用本豁免
	if samePhysicalGatewayFacility(prodMirror, "127.0.0.1", 0, 0) {
		t.Fatal("没有数据面/指标端口时不该套用本豁免")
	}
	if samePhysicalGatewayFacility(nil, "127.0.0.1", 29080, 29091) {
		t.Fatal("nil 设施不该认定同一套网关")
	}
}

// sameLocalHostPort：路径不参与比较（APISIX 的指标在 `/apisix/prometheus/metrics`）。
func TestSameLocalHostPort(t *testing.T) {
	cases := []struct {
		name string
		raw  string
		host string
		port int
		want bool
	}{
		{"带路径的真值", "http://127.0.0.1:29091/apisix/prometheus/metrics", "127.0.0.1", 29091, true},
		{"无 scheme", "127.0.0.1:29080", "127.0.0.1", 29080, true},
		{"localhost 等价", "http://localhost:29080", "127.0.0.1", 29080, true},
		{"端口不同", "http://127.0.0.1:31508", "127.0.0.1", 29080, false},
		{"主机不同", "http://host.docker.internal:29080", "127.0.0.1", 29080, false},
		{"空值", "", "127.0.0.1", 29080, false},
		{"端口非法", "http://127.0.0.1:29080", "127.0.0.1", 0, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := sameLocalHostPort(tc.raw, tc.host, tc.port); got != tc.want {
				t.Fatalf("sameLocalHostPort(%q, %s, %d) = %v, want %v", tc.raw, tc.host, tc.port, got, tc.want)
			}
		})
	}
}

// FinishInstall 用的是**显式列清单**（Select）：漏一个字段就会"看起来写了、其实没落库"。
//
// 真实踩到：total_ms/phase_ms 加进记录后忘了加进 Select，安装记录里的耗时一直是 NULL ——
// 接口响应里能看到耗时，落库却永远为空，事后完全查不到。
func TestFinishInstallSelectCoversTimingColumns(t *testing.T) {
	src, err := os.ReadFile("record.go")
	if err != nil {
		t.Fatalf("读取 record.go: %v", err)
	}
	code := string(src)
	for _, col := range []string{`"total_ms"`, `"phase_ms"`} {
		if !strings.Contains(code, col) {
			t.Fatalf("FinishInstall 的列清单缺少 %s：该字段不会被写入", col)
		}
	}
	if !strings.Contains(code, `cols = append(cols, "total_ms", "phase_ms")`) {
		t.Fatal("耗时字段应当追加到列清单（否则写了也不落库）")
	}
}
