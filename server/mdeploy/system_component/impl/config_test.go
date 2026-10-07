package impl

import (
	"os"
	"strings"
	"testing"

	"github.com/infraboard/shipdeck/server/cmdb/facility"
	deployconfig "github.com/infraboard/shipdeck/server/mdeploy/deploy_config"
	systemcomponent "github.com/infraboard/shipdeck/server/mdeploy/system_component"
)

// 配置块名必须稳定且可预测：它是「平台升级后插件能否刷新」的定位键。
func TestComponentConfigBlockName(t *testing.T) {
	if got := componentConfigBlockName("apisix-gateway", "apisix", ""); got != "system-apisix-gateway-apisix" {
		t.Fatalf("配置块名不对: %s", got)
	}
	if componentConfigBlockName("a", "b", "") == componentConfigBlockName("a", "c", "") {
		t.Fatal("不同步骤的配置块名不能相同（表上有 ns+env+name 唯一索引）")
	}
	// 分组后缀要能区分出插件块（否则两块同名，第二块建不出来）
	if got := componentConfigBlockName("apisix-gateway", "apisix", "plugins"); got != "system-apisix-gateway-apisix-plugins" {
		t.Fatalf("分组块名不对: %s", got)
	}
	if componentConfigBlockName("apisix-gateway", "apisix", "plugins") == componentConfigBlockName("apisix-gateway", "apisix", "") {
		t.Fatal("分组块与主块不能同名（唯一索引会直接拒掉）")
	}
	// 无意义的后缀（只有分隔符）不应改变块名
	if got := componentConfigBlockName("a", "b", "--"); got != "system-a-b" {
		t.Fatalf("空后缀不应改变块名: %s", got)
	}
}

// 内容一致 → 幂等（不产生新修订）；不一致 → 必须update，
// 否则平台升级后网关会一直跑旧插件、旧配置。
func TestSameComponentFileEntries(t *testing.T) {
	desired := []deployconfig.FileEntry{
		{MountPath: "/usr/local/apisix/conf/config.yaml", Content: "a: 1", Secret: true},
		{MountPath: "/usr/local/apisix/apisix/plugins/shipdeck-admit.lua", Content: "-- lua"},
	}
	if !sameComponentFileEntries(desired, desired) {
		t.Fatal("内容一致应判定为相同")
	}
	// 顺序无关
	reordered := []deployconfig.FileEntry{desired[1], desired[0]}
	if !sameComponentFileEntries(reordered, desired) {
		t.Fatal("文件条目顺序不应影响判定")
	}

	changed := []deployconfig.FileEntry{
		{MountPath: "/usr/local/apisix/conf/config.yaml", Content: "a: 2", Secret: true},
		desired[1],
	}
	if sameComponentFileEntries(changed, desired) {
		t.Fatal("内容变化必须判定为不同（否则插件/配置永不刷新）")
	}

	missing := []deployconfig.FileEntry{desired[0]}
	if sameComponentFileEntries(missing, desired) {
		t.Fatal("条目数不同必须判定为不同")
	}

	// 文件模式变化也算不同
	modeChanged := []deployconfig.FileEntry{
		{MountPath: desired[0].MountPath, Content: desired[0].Content, Secret: true, FileMode: "0600"},
		desired[1],
	}
	if sameComponentFileEntries(modeChanged, desired) {
		t.Fatal("文件模式变化应判定为不同")
	}

	// 密文标记变化必须判定为不同：否则"从明文改成密文"（安全相关）会被当成没变化，
	// 配置块永远不更新 —— 勾了密文却不生效，比报错更难发现。
	secretFlipped := []deployconfig.FileEntry{
		{MountPath: desired[0].MountPath, Content: desired[0].Content, Secret: false},
		desired[1],
	}
	if sameComponentFileEntries(secretFlipped, desired) {
		t.Fatal("密文标记变化必须判定为不同")
	}
}

// 接管判断：单看地址变化无法区分「人工接管」与「这次安装确实换了暴露方式」，
// 所以要比对"平台上次写入的摘要"。
func TestFacilityAddressTakenOver(t *testing.T) {
	// 注意：Facility 的 Address/Labels 是两级嵌入的提升字段，只能用赋值不能用结构体字面量
	mine := &facility.Facility{}
	mine.Address = "http://127.0.0.1:19180"
	mine.Labels = map[string]string{LabelManagedAddressDigest: addressDigest(mine.Address)}
	if facilityAddressTakenOver(mine) {
		t.Fatal("地址未被改动时不应判定为接管")
	}

	edited := &facility.Facility{}
	edited.Address = "http://10.0.0.9:30180" // 人工改成别的地址
	edited.Labels = map[string]string{LabelManagedAddressDigest: addressDigest("http://127.0.0.1:19180")}
	if !facilityAddressTakenOver(edited) {
		t.Fatal("地址被平台之外修改后必须判定为接管（否则重装会覆盖掉人工配置）")
	}

	// 没有摘要（人工登记的设施）时交给 managed-component 标签判断，不在这里误判
	legacy := &facility.Facility{}
	legacy.Address = "http://x"
	legacy.Labels = map[string]string{}
	if facilityAddressTakenOver(legacy) {
		t.Fatal("无摘要时不应判定为接管")
	}
}

// 摘要要短到能放进标签值（k8s label value ≤ 63 字符）。
func TestAddressDigestIsLabelSafe(t *testing.T) {
	d := addressDigest("http://very-long-host.example.com:12345/apisix/admin")
	if len(d) != 16 {
		t.Fatalf("摘要长度应为 16，got %d", len(d))
	}
	if d == addressDigest("http://other") {
		t.Fatal("不同地址摘要必须不同")
	}
}

// 探活地址不能为空。
// 事故原型：gateway.ResolveHealthcheckURL(admin, "") 在 healthcheck 为空时返回空串，
// 而 HTTPHealthcheck 对空 URL 直接报错 —— 结果"设施登记"这条链路永远不可能成功。
func TestGatewayProbeURL(t *testing.T) {
	got := gatewayProbeURL("http://127.0.0.1:19180", "")
	if strings.TrimSpace(got) == "" {
		t.Fatal("缺省探活地址不能为空，否则登记永远失败")
	}
	if !strings.Contains(got, gatewayAdminRoutesPath) {
		t.Fatalf("缺省应探 Admin routes 端点，got %s", got)
	}
	if !strings.HasPrefix(got, "http://127.0.0.1:19180") {
		t.Fatalf("应基于 Admin 地址，got %s", got)
	}

	// 自定义路径生效
	if custom := gatewayProbeURL("http://h:9180", "/custom/health"); !strings.HasSuffix(custom, "/custom/health") {
		t.Fatalf("自定义探活路径未生效: %s", custom)
	}
	// 绝对地址原样返回
	if abs := gatewayProbeURL("http://h:9180", "http://other/health"); abs != "http://other/health" {
		t.Fatalf("绝对地址应原样返回: %s", abs)
	}
}

// 更新设施标签必须**合并**，不能整表替换：
// 网关探测会把连通性结果写进 facility labels（gateway.ApplyProbeLabels），
// 整表替换会在每次重装时把探测历史抹掉 —— 表现为"网关页探测状态莫名清空"。
func TestMergeLabelsKeepsProbeLabels(t *testing.T) {
	existing := map[string]string{
		"last_probe_ok": "true",
		"last_probe_at": "2024-01-01T00:00:00Z",
		"unrelated":     "keep-me",
	}
	updates := gatewayLabels("apisix-gateway", "install-1", "http://127.0.0.1:19180")

	got := mergeLabels(existing, updates)
	for _, k := range []string{"last_probe_ok", "last_probe_at", "unrelated"} {
		if got[k] != existing[k] {
			t.Fatalf("既有标签 %s 被冲掉了: %v", k, got)
		}
	}
	for k, v := range updates {
		if got[k] != v {
			t.Fatalf("新标签 %s 未写入", k)
		}
	}
	// 不能修改入参
	if existing[LabelManagedComponent] != "" {
		t.Fatal("mergeLabels 不应修改入参 map")
	}
}

// 密钥名有字符集限制：设施名里的连字符必须规范化，否则创建被拒
// （真实踩到：secret_name 只能包含小写字母、数字、下划线）。
func TestGatewayCredentialSecretName(t *testing.T) {
	got := gatewayCredentialSecretName("shipdeck-apisix-gateway-shipdeck-gateway")
	if strings.ContainsAny(got, "-.") {
		t.Fatalf("密钥名不能含连字符/点: %s", got)
	}
	for _, r := range got {
		ok := (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '_'
		if !ok {
			t.Fatalf("密钥名含非法字符 %q: %s", r, got)
		}
	}
	if !strings.HasSuffix(got, "_admin_key") {
		t.Fatalf("应保留可读后缀: %s", got)
	}
	// 大写也要被规整
	if u := gatewayCredentialSecretName("Foo-Bar"); u != "foo_bar_admin_key" {
		t.Fatalf("规范结果不对: %s", u)
	}
}

// 这条 SQL 的 WHERE 必须限定在同一目标（空间+组件+环境）且排除自己：
// 否则会把别人正在跑的安装误标为失败，或者把自己的新记录也标掉。
func TestCloseStaleInstallsScopeIsDocumented(t *testing.T) {
	src, err := os.ReadFile("record.go")
	if err != nil {
		t.Fatalf("读取 record.go: %v", err)
	}
	code := string(src)
	for _, want := range []string{
		"namespace = ? AND component_id = ? AND environment_id = ? AND status = ? AND id <> ?",
		"INSTALL_STATUS_FAILED",
	} {
		if !strings.Contains(code, want) {
			t.Fatalf("stale 收尾逻辑缺少关键约束: %q", want)
		}
	}
}

// ---------------------------------------------------------------------------
// 一格式一块：yaml + lua 混合只能用多个块表达（网关真实场景 ✓）
// ---------------------------------------------------------------------------

// 网关步骤必须分成**两个块**：主配置（yaml）+ 插件（lua）✓。
//
// 为什么这条必须钉住：块级格式只能二选一 —— 同块时 config.yaml 与两个 .lua
// 必然有一个被错标（yaml 块里的 lua 会被按 YAML 合并/显示 ✗）。
// 插件块标 lua ✓（`.lua` 后缀推导 ✓）⇒ 编辑器给 Lua 高亮 + 5.1 校验 ✓。
func TestGroupConfigFilesSplitsApisixPlugins(t *testing.T) {
	c, err := systemcomponent.Describe(systemcomponent.ComponentApisixGateway)
	if err != nil {
		t.Fatalf("describe: %v", err)
	}
	params := systemcomponent.Params{"namespace": "shipdeck-test", "admin_key": "test-admin-key"}
	specs, err := c.UnitSpecs(params)
	if err != nil {
		t.Fatalf("unit specs: %v", err)
	}
	var apisix systemcomponent.UnitSpec
	for _, s := range specs {
		if s.Name == "apisix" {
			apisix = s
		}
	}
	groups := groupConfigFiles(apisix.ConfigFiles)
	if len(groups) != 2 {
		t.Fatalf("网关应分成 2 个配置块（主配置 + 插件），got %d", len(groups))
	}
	// 主块必须排第一（否则块的先后关系会随 map 遍历漂移）
	if groups[0].Suffix != "" {
		t.Fatalf("主块必须排第一，got suffix=%q", groups[0].Suffix)
	}
	if groups[0].Format != deployconfig.FILE_FORMAT_YAML {
		t.Fatalf("主配置是 config.yaml，块格式应为 yaml，got %s", groups[0].Format)
	}
	if len(groups[0].Entries) != 1 || !strings.HasSuffix(groups[0].Entries[0].MountPath, "config.yaml") {
		t.Fatalf("主块只应包含 config.yaml，got %+v", groups[0].Entries)
	}
	if groups[1].Suffix != systemcomponent.ApisixPluginsBlockName() {
		t.Fatalf("插件块后缀不对: %q", groups[1].Suffix)
	}
	if groups[1].Format != deployconfig.FILE_FORMAT_LUA {
		t.Fatalf("插件是 .lua，块格式应为 lua（否则编辑器不高亮也不校验），got %s", groups[1].Format)
	}
	if len(groups[1].Entries) != 2 {
		t.Fatalf("插件块应含 2 个插件，got %d", len(groups[1].Entries))
	}
	for _, e := range groups[1].Entries {
		if !strings.HasSuffix(e.MountPath, ".lua") {
			t.Errorf("插件块里混进了非插件文件: %s", e.MountPath)
		}
	}
}

// 环境变量条目不是文件，不能让整块格式变成 yaml（minio/mysql 的块就是纯 env ✓）。
func TestGroupConfigFilesEnvOnlyStaysText(t *testing.T) {
	groups := groupConfigFiles([]systemcomponent.ConfigFileSpec{
		{AsEnv: "MINIO_ROOT_USER", Content: "x"},
		{AsEnv: "MINIO_ROOT_PASSWORD", Content: "y"},
	})
	if len(groups) != 1 {
		t.Fatalf("应只有一个块，got %d", len(groups))
	}
	if groups[0].Format != deployconfig.FILE_FORMAT_TEXT {
		t.Fatalf("纯环境变量块应为 text，got %s", groups[0].Format)
	}
	if groups[0].Entries[0].MountPath != deployconfig.EnvEntryPath("MINIO_ROOT_USER") {
		t.Fatalf("环境变量条目必须补合成路径（配置子系统的键/diff 都建立在路径上）: %+v", groups[0].Entries[0])
	}
}

// `.conf` 是**通用后缀**（redis / nats 都用 ✓），绝不能按扩展名猜成 nginx ✗：
// 一猜错，平台就拿 nginx 语法校验去卡 redis.conf（"指令须以分号结尾"）⇒ 配置块建不出来。
//
// `.lua` 与它相反 ✓：是 APISIX/OpenResty 插件源码的专属后缀 ✓，推成 lua 才对 ✓
// （推成 text 会让插件既不高亮也不校验 ✗；显式声明仍可压过 ✓）。
func TestResolveFileFormatDoesNotGuessNginxFromConf(t *testing.T) {
	cases := []struct {
		spec systemcomponent.ConfigFileSpec
		want deployconfig.FILE_FORMAT
	}{
		{systemcomponent.ConfigFileSpec{MountPath: "/usr/local/etc/redis/redis.conf"}, deployconfig.FILE_FORMAT_TEXT},
		{systemcomponent.ConfigFileSpec{MountPath: "/etc/nats/nats-server.conf"}, deployconfig.FILE_FORMAT_TEXT},
		{systemcomponent.ConfigFileSpec{MountPath: "/usr/local/apisix/apisix/plugins/x.lua"}, deployconfig.FILE_FORMAT_LUA},
		{systemcomponent.ConfigFileSpec{MountPath: "/usr/local/apisix/conf/config.yaml"}, deployconfig.FILE_FORMAT_YAML},
		{systemcomponent.ConfigFileSpec{MountPath: "/app/etc/application.toml"}, deployconfig.FILE_FORMAT_TOML},
		// 显式声明**压过**扩展名推导 ✓（真需要 nginx 的组件自己声明 ✓）
		{systemcomponent.ConfigFileSpec{MountPath: "/etc/nginx/nginx.conf", Format: "nginx"}, deployconfig.FILE_FORMAT_NGINX},
		{systemcomponent.ConfigFileSpec{MountPath: "/usr/local/etc/redis/redis.conf", Format: "text"}, deployconfig.FILE_FORMAT_TEXT},
	}
	for _, c := range cases {
		if got := resolveFileFormat(c.spec); got != c.want {
			t.Errorf("resolveFileFormat(%s, format=%q) = %s, want %s", c.spec.MountPath, c.spec.Format, got, c.want)
		}
	}
}

// 真实 redis.conf / nats-server.conf 必须能通过平台的格式校验
// （它们被显式标成 text ⇒ 平台不会拿 nginx 语法去卡 ✓）。
func TestComponentConfFilesSurvivePlatformValidation(t *testing.T) {
	for _, id := range []string{systemcomponent.ComponentRedis, systemcomponent.ComponentNATS} {
		c, err := systemcomponent.Describe(id)
		if err != nil {
			t.Fatalf("describe %s: %v", id, err)
		}
		params := systemcomponent.Params{"namespace": "shipdeck-test", "password": "p", "token": "t"}
		specs, err := c.UnitSpecs(params)
		if err != nil {
			t.Fatalf("%s unit specs: %v", id, err)
		}
		checked := 0
		for _, s := range specs {
			for _, g := range groupConfigFiles(s.ConfigFiles) {
				if err := deployconfig.ValidateFileBlockEntries(g.Format, g.Entries); err != nil {
					t.Fatalf("组件 %s 的配置块 %q 过不了平台校验（格式 %s）: %v",
						id, g.Suffix, g.Format, err)
				}
				checked++
			}
		}
		if checked == 0 {
			t.Fatalf("组件 %s 没有配置块被校验到", id)
		}
	}
}
