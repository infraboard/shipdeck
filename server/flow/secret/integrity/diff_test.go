package integrity

import (
	"strings"
	"testing"
)

// 用**本次真实事故**做用例：22 条密钥记录，存储里只有 2 条有数据。
// 巡检必须把缺的 20 条报出来，且只报缺的（不能把有数据的也报成缺）。
func TestDiffOnRealIncident(t *testing.T) {
	records := []Record{
		{SecretId: "8b1ed14f", Namespace: "default", Name: "apisix_admin_key", StorageKind: "vault"}, // 本次的真凶
		{SecretId: "4faec33e", Namespace: "system", Name: "docker_desktop_k8s_kube_config", StorageKind: "vault"},
		{SecretId: "5241ce84", Namespace: "system", Name: "tencent_secret_key", StorageKind: "vault"},
		{SecretId: "aaaa1111", Namespace: "default", Name: "in_db_only", StorageKind: "db"}, // 非 vault：不参与
	}
	existing := map[string]bool{
		"default/8b1ed14f": true, // 已被我用平台接口修好
	}
	gaps := Diff(records, existing)
	if len(gaps) != 2 {
		t.Fatalf("应报出 2 条缺失（不含 db 后端），got %d: %+v", len(gaps), gaps)
	}
	for _, g := range gaps {
		if g.Record.SecretId == "8b1ed14f" {
			t.Error("已有数据的记录不得被判为缺失")
		}
		if g.Record.StorageKind == "db" {
			t.Error("非 vault 后端不应参与路径比对")
		}
	}
	if !strings.Contains(Summary(gaps), "2 条") {
		t.Errorf("摘要应给出条数，got %q", Summary(gaps))
	}
}

// 稳定排序 + 一致时的空结果（避免告警噪声）。
func TestDiffStableAndEmptyWhenConsistent(t *testing.T) {
	records := []Record{
		{SecretId: "b", Namespace: "ns", StorageKind: "vault"},
		{SecretId: "a", Namespace: "ns", StorageKind: "vault"},
	}
	first := Diff(records, map[string]bool{})
	second := Diff(records, map[string]bool{})
	if len(first) != 2 || first[0].Key != second[0].Key || first[1].Key != second[1].Key {
		t.Fatalf("排序必须稳定可复现，got %+v vs %+v", first, second)
	}
	if gaps := Diff(records, map[string]bool{"ns/a": true, "ns/b": true}); len(gaps) != 0 {
		t.Fatalf("一致时不得有缺口，got %+v", gaps)
	}
	if Summary(nil) != "密钥存储一致" {
		t.Errorf("一致时的摘要不对: %q", Summary(nil))
	}
}

// 关键区分：**"存储里没有"算缺口，"后端不可用"不算**。
// 否则 Vault 抖动一次就报一堆缺口，真正的数据丢失会被噪声淹没。
func TestClassifySeparatesMissingFromUnavailable(t *testing.T) {
	notFound := func(err error) bool {
		return strings.Contains(err.Error(), "路径不存在") || strings.Contains(err.Error(), "not found")
	}
	rec := Record{SecretId: "8b1ed14f", Namespace: "default", Name: "apisix_admin_key", StorageKind: "vault"}

	// ① 读到了 ⇒ 不是缺口
	if _, ok := Classify(ProbeResult{Record: rec, Err: nil}, notFound); ok {
		t.Fatal("读到数据不得判为缺口")
	}
	// ② 明确不存在 ⇒ 是缺口（本次事故形态）
	g, ok := Classify(ProbeResult{Record: rec, Err: errNotFound{}}, func(error) bool { return true })
	if !ok || g.Key != "default/8b1ed14f" {
		t.Fatalf("不存在必须判为缺口且给出路径键，got ok=%v g=%+v", ok, g)
	}
	// ③ 后端连不上 ⇒ **不得**判为缺口（否则告警被噪声淹没）
	if _, ok := Classify(ProbeResult{Record: rec, Err: errUnavailable{}}, notFound); ok {
		t.Fatal("后端不可用不得判为数据缺失")
	}
	// ④ 汇总：只有真缺口进来
	gaps := Gaps([]ProbeResult{
		{Record: rec, Err: errNotFound{}},
		{Record: Record{SecretId: "ok", Namespace: "ns"}, Err: nil},
		{Record: Record{SecretId: "down", Namespace: "ns"}, Err: errUnavailable{}},
	}, notFound)
	if len(gaps) != 1 || gaps[0].Record.SecretId != "8b1ed14f" {
		t.Fatalf("汇总结果不对: %+v", gaps)
	}
}

type errNotFound struct{}

func (errNotFound) Error() string { return "vault 路径不存在: {\"errors\":[]}" }

type errUnavailable struct{}

func (errUnavailable) Error() string { return "dial tcp 127.0.0.1:8200: connect: connection refused" }
