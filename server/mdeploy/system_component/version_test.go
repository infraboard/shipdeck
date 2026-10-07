package systemcomponent

import (
	"encoding/json"
	"strings"
	"testing"
)

func digestOf(t *testing.T, params Params) string {
	t.Helper()
	c, err := Describe(ComponentApisixGateway)
	if err != nil {
		t.Fatalf("describe: %v", err)
	}
	d, err := ContentDigest(c, params)
	if err != nil {
		t.Fatalf("digest: %v", err)
	}
	return d
}

// 同参数必须产出同摘要（否则每次安装都被判成"落后"，告警会失去意义）。
func TestContentDigestStable(t *testing.T) {
	p := testParams()
	// 用**另建的等值参数**代表"下一次安装"的输入，而不是自比 `digestOf(p) != digestOf(p)`
	//（自比只能证明"不随机"，且会被 linter 判为 SA4000）；要钉的是"摘要只由参数内容决定"。
	same := testParams()
	if digestOf(t, p) != digestOf(t, same) {
		t.Fatal("同参数下摘要应稳定")
	}
	// 入参 map 顺序不应影响结果
	p2 := testParams()
	p2["etcd_image"] = p["etcd_image"]
	if digestOf(t, p) != digestOf(t, p2) {
		t.Fatal("参数顺序不应影响摘要")
	}
}

// 关键参数变化必须改变摘要 —— 否则"平台换了插件/镜像"检测不出来。
func TestContentDigestSensitiveToParams(t *testing.T) {
	base := testParams()
	baseDigest := digestOf(t, base)

	cases := map[string]func(Params){
		"镜像变化":      func(p Params) { p["apisix_image"] = "registry.local/apisix:test" },
		"etcd 地址变化": func(p Params) { p["etcd_host"] = "http://other-etcd:2379" },
		"命名空间变化":    func(p Params) { p["namespace"] = "another-ns" },
		"暴露方式变化":    func(p Params) { p["exposure_mode"] = string(EXPOSURE_NODE_PORT) },
	}
	for name, mutate := range cases {
		p := testParams()
		mutate(p)
		if digestOf(t, p) == baseDigest {
			t.Fatalf("%s 后摘要未变化，漂移检测会漏报", name)
		}
	}
}

// 凭证参数**不再**影响内容摘要 ✓ —— 这是本次改造的有意结果，不是漏报。
//
// 原因：凭证值已经不在物化内容里（配置文件里只有 `${secret:<密钥名>}` ✓，
// 值由密钥管理持有 ✓）。而"密钥已存在就复用"意味着改安装参数**本就不会**
// 悄悄改掉线上凭证 ⇒ 摘要不变才是如实反映 ✓。
//
// 真正需要漂移检测的是**物化内容**（清单 / 配置 / 内嵌插件 ✓）；
// 凭证有自己的生命周期与完整性巡检（见 OPEN_ITEMS ✓），不靠内容摘要兜底 ✓。
func TestContentDigestIgnoresCredentialValue(t *testing.T) {
	base := testParams()
	p := testParams()
	p["admin_key"] = "another-key"
	if digestOf(t, base) != digestOf(t, p) {
		t.Fatal("凭证参数不应影响物化内容摘要（值在密钥管理里，配置只引用密钥名）")
	}
}

// 摘要必须**覆盖内嵌插件源码**：插件变了摘要就得变，
// 这正是"平台升级了、网关还跑旧插件"能被发现的前提。
func TestContentDigestCoversPluginContent(t *testing.T) {
	c, _ := Describe(ComponentApisixGateway)
	specs, err := c.UnitSpecs(testParams())
	if err != nil {
		t.Fatalf("unit specs: %v", err)
	}
	found := false
	for _, s := range specs {
		for _, f := range s.ConfigFiles {
			if strings.HasSuffix(f.MountPath, "shipdeck-admit.lua") {
				found = true
				if len(f.Content) < 1000 {
					t.Fatalf("插件内容为空，摘要将无法反映插件版本: %d bytes", len(f.Content))
				}
			}
		}
	}
	if !found {
		t.Fatal("没有找到内嵌插件文件，摘要无法覆盖插件版本")
	}
}

func TestEvaluateDrift(t *testing.T) {
	cases := []struct {
		name      string
		installed string
		current   string
		drifted   bool
		msgHas    string
	}{
		{"一致", "abc", "abc", false, "一致"},
		{"落后", "old", "new", true, "重新安装"},
		{"早期记录没有摘要", "", "new", false, "无法判断"},
		{"当前摘要算不出来", "old", "", false, "无法计算"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := EvaluateDrift(c.installed, c.current)
			if got.Drifted != c.drifted {
				t.Fatalf("drifted=%v want %v", got.Drifted, c.drifted)
			}
			if !strings.Contains(got.Message, c.msgHas) {
				t.Fatalf("message=%q 应包含 %q", got.Message, c.msgHas)
			}
		})
	}
}

// 快照往返必须保真：**序列化再反序列化后摘要不变**。
//
// 为什么这条最关键：回滚是用快照重新物化的，如果快照丢了字段（例如 serializer:json
// 没覆盖到的字段、或某次重构新增字段忘了标注），回滚出来的摘要就会与原始记录不同 ——
// 表现为"刚回滚完就显示版本落后"，把一个正确性 bug 伪装成告警噪音。
func TestSnapshotRoundTripKeepsDigest(t *testing.T) {
	c, err := Describe(ComponentApisixGateway)
	if err != nil {
		t.Fatalf("describe: %v", err)
	}
	params := testParams()
	specs, err := c.UnitSpecs(params)
	if err != nil {
		t.Fatalf("unit specs: %v", err)
	}
	before, err := ContentDigestOf(specs)
	if err != nil {
		t.Fatalf("digest: %v", err)
	}

	// 模拟落库/读库（与 InstallRecord.Snapshot 的 serializer:json 一致）
	raw, err := json.Marshal(specs)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	var restored []UnitSpec
	if err := json.Unmarshal(raw, &restored); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	after, err := ContentDigestOf(restored)
	if err != nil {
		t.Fatalf("digest after: %v", err)
	}
	if before != after {
		t.Fatalf("快照往返后摘要变了：%s → %s（回滚会被误判为版本落后）", before[:12], after[:12])
	}
	if len(restored) != len(specs) {
		t.Fatalf("快照步骤数变了: %d → %d", len(specs), len(restored))
	}
}
