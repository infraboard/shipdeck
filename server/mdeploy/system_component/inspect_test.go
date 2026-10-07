package systemcomponent

import (
	"testing"
	"time"
)

func rec(id, comp, ns, env string, status INSTALL_STATUS, digest string, at time.Time) *InstallRecord {
	r := &InstallRecord{
		Id: id, ComponentId: comp, Namespace: ns, EnvironmentId: env,
		Status: status, ContentDigest: digest,
	}
	r.CreateAt = at
	return r
}

func TestLatestSuccessfulPerTarget(t *testing.T) {
	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	records := []*InstallRecord{
		rec("old", "apisix-gateway", "system", "env-1", INSTALL_STATUS_SUCCESS, "d-old", base),
		rec("new", "apisix-gateway", "system", "env-1", INSTALL_STATUS_SUCCESS, "d-new", base.Add(time.Hour)),
		rec("failed", "apisix-gateway", "system", "env-1", INSTALL_STATUS_FAILED, "d-x", base.Add(2*time.Hour)),
		rec("running", "apisix-gateway", "system", "env-1", INSTALL_STATUS_RUNNING, "d-y", base.Add(3*time.Hour)),
		rec("other-ns", "apisix-gateway", "other", "env-1", INSTALL_STATUS_SUCCESS, "d-ns", base),
		rec("other-env", "apisix-gateway", "system", "env-2", INSTALL_STATUS_SUCCESS, "d-env", base),
	}
	got := LatestSuccessfulPerTarget(records)
	if len(got) != 3 {
		t.Fatalf("应得到 3 个目标（同目标不同空间/环境各算一个），got %d", len(got))
	}
	byKey := map[string]string{}
	for _, r := range got {
		byKey[r.Namespace+"|"+r.EnvironmentId] = r.Id
	}
	if byKey["system|env-1"] != "new" {
		t.Fatalf("应取最新成功记录 new，got %q", byKey["system|env-1"])
	}
	if byKey["other|env-1"] != "other-ns" || byKey["system|env-2"] != "other-env" {
		t.Fatalf("不同目标的记录不应互相覆盖: %+v", byKey)
	}
}

// 失败/进行中的记录不代表网关上现在跑的内容，绝不能入选。
func TestLatestSuccessfulIgnoresUnsuccessful(t *testing.T) {
	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	got := LatestSuccessfulPerTarget([]*InstallRecord{
		rec("ok", "c", "ns", "env", INSTALL_STATUS_SUCCESS, "d", base),
		rec("bad", "c", "ns", "env", INSTALL_STATUS_FAILED, "d2", base.Add(time.Hour)),
	})
	if len(got) != 1 || got[0].Id != "ok" {
		t.Fatalf("失败记录不应入选: %+v", got)
	}
}

// 同一时间戳时要有确定性（否则每次巡检报的目标会抖动）。
func TestLatestSuccessfulDeterministicOnEqualTime(t *testing.T) {
	at := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	got := LatestSuccessfulPerTarget([]*InstallRecord{
		rec("aaa", "c", "ns", "env", INSTALL_STATUS_SUCCESS, "d1", at),
		rec("bbb", "c", "ns", "env", INSTALL_STATUS_SUCCESS, "d2", at),
	})
	if len(got) != 1 || got[0].Id != "bbb" {
		t.Fatalf("同一时间应稳定取 Id 较大者，got %+v", got)
	}
}

// **本文件最重要的一条**：巡检只能报"最新版本落后"，
// 不能把被取代的历史版本也报成落后 —— 否则每个周期都会刷出一堆噪音，
// 真正需要关注的"当前落后"反而被淹没。
func TestEvaluateDriftFindingsOnlyReportsLatest(t *testing.T) {
	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	records := []*InstallRecord{
		// 历史版本：相对当前平台是旧的，但它已经被下面这条取代
		rec("hist", "apisix-gateway", "system", "env-1", INSTALL_STATUS_SUCCESS, "d-old", base),
		// 当前版本：与平台一致
		rec("cur", "apisix-gateway", "system", "env-1", INSTALL_STATUS_SUCCESS, "d-cur", base.Add(time.Hour)),
	}
	findings := EvaluateDriftFindings(records, func(*InstallRecord) string { return "d-cur" })
	if len(findings) != 0 {
		t.Fatalf("最新版本与平台一致时不应上报（历史记录不算落后）: %+v", findings)
	}
}

func TestEvaluateDriftFindingsReportsLaggingLatest(t *testing.T) {
	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	records := []*InstallRecord{
		rec("old", "apisix-gateway", "system", "env-1", INSTALL_STATUS_SUCCESS, "d-1", base),
		rec("cur", "apisix-gateway", "system", "env-1", INSTALL_STATUS_SUCCESS, "d-2", base.Add(time.Hour)),
	}
	findings := EvaluateDriftFindings(records, func(*InstallRecord) string { return "d-3" })
	if len(findings) != 1 {
		t.Fatalf("最新版本落后时应恰好上报 1 条，got %d", len(findings))
	}
	f := findings[0]
	if f.InstallId != "cur" || f.Installed != "d-2" || f.Current != "d-3" {
		t.Fatalf("上报内容不对: %+v", f)
	}
	if f.ComponentId != "apisix-gateway" || f.Namespace != "system" || f.EnvironmentId != "env-1" {
		t.Fatalf("缺少定位信息: %+v", f)
	}
	if f.Message == "" || f.InstalledAt == "" {
		t.Fatalf("应带上可读的信息与时间: %+v", f)
	}
}

// 早期记录没有摘要、或当前摘要算不出来时，**不能**当成"落后"误报。
func TestEvaluateDriftFindingsNoFalsePositive(t *testing.T) {
	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	cases := []struct {
		name    string
		digest  string
		current string
	}{
		{"早期记录没有摘要", "", "d-cur"},
		{"当前摘要算不出来", "d-1", ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			records := []*InstallRecord{
				rec("cur", "apisix-gateway", "system", "env-1", INSTALL_STATUS_SUCCESS, c.digest, base),
			}
			findings := EvaluateDriftFindings(records, func(*InstallRecord) string { return c.current })
			if len(findings) != 0 {
				t.Fatalf("不应误报: %+v", findings)
			}
		})
	}
}

// 去重键必须包含"目标 + 这一对摘要"：换了任一维度都算新发现，
// 而同一个落后在多个巡检周期里只应上报一次。
func TestDriftKeyStableAndSpecific(t *testing.T) {
	a := DriftFinding{ComponentId: "c", Namespace: "ns", EnvironmentId: "env", Installed: "d1", Current: "d2"}
	// 用**另建的等值实例**代表"下一个巡检周期"的发现，而不是写 `a.DriftKey() != a.DriftKey()`：
	// 自比只能说明"不随机"，且会被 linter 判为"两侧表达式相同"；而巡检每周期都会**重建**这些结构体
	// ⇒ 真正要钉住的是"键只由**字段值**决定"（值语义，不依赖指针/地址/时间）。
	nextCycle := DriftFinding{ComponentId: "c", Namespace: "ns", EnvironmentId: "env", Installed: "d1", Current: "d2"}
	if a.DriftKey() != nextCycle.DriftKey() {
		t.Fatal("同一条发现（不同实例、相同字段）应得到相同的去重键，否则每周期都会重复上报")
	}
	b := a
	b.Current = "d3"
	if a.DriftKey() == b.DriftKey() {
		t.Fatal("平台版本变了应视为新的发现（否则升级后再次落后不会告警）")
	}
	c := a
	c.Namespace = "ns2"
	if a.DriftKey() == c.DriftKey() {
		t.Fatal("不同空间应视为不同发现")
	}
}

// 列表返回必须带正确的 total。
// 这个 bug 在本模块真实犯了两次（组件目录、安装记录）：items 正常但 total=0，
// 界面显示"0 条"却又列出内容 —— 所以收敛成 ListSet 并钉住它。
func TestListSetAlwaysCarriesTotal(t *testing.T) {
	got := ListSet([]string{"a", "b", "c"})
	if got.Total != 3 || len(got.Items) != 3 {
		t.Fatalf("total=%d items=%d，应分别为 3/3", got.Total, len(got.Items))
	}
	// 空列表也要是 []，不能是 null（前端 .length 会炸）
	empty := ListSet[string](nil)
	if empty.Items == nil {
		t.Fatal("空列表应序列化成 []，而不是 null")
	}
	if empty.Total != 0 {
		t.Fatalf("空列表 total 应为 0，got %d", empty.Total)
	}
}

// 设施地址 → 探活方式：设施横跨多种协议（HTTP 的网关/对象存储/密钥库、
// host:port 的数据库/缓存/消息队列），探活方式只能由地址形态决定。
func TestProbeTargetForAddress(t *testing.T) {
	cases := []struct {
		addr     string
		wantKind PROBE_KIND
		wantTgt  string
		wantOK   bool
	}{
		{"http://127.0.0.1:29180", PROBE_HTTP, "http://127.0.0.1:29180", true},
		{"https://gw.example.com", PROBE_HTTP, "https://gw.example.com", true},
		{"127.0.0.1:23306", PROBE_TCP, "127.0.0.1:23306", true},
		{"mysql.ns.svc:3306", PROBE_TCP, "mysql.ns.svc:3306", true},
		{"", "", "", false},
		{"tcp://x:1", "", "", false}, // 不支持的 scheme：宁可不报，也不误报
		{"no-port-host", "", "", false},
	}
	for _, c := range cases {
		kind, tgt, ok := ProbeTargetForAddress(c.addr)
		if ok != c.wantOK || kind != c.wantKind || tgt != c.wantTgt {
			t.Errorf("ProbeTargetForAddress(%q) = (%q,%q,%v)，期望 (%q,%q,%v)",
				c.addr, kind, tgt, ok, c.wantKind, c.wantTgt, c.wantOK)
		}
	}
}
