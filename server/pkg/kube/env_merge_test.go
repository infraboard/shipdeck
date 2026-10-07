package kube

import (
	"reflect"
	"testing"

	corev1 "k8s.io/api/core/v1"
)

// TestMergeContainerEnvDeterministic 钉住 OPEN_ITEMS A23 ✓：注入 env 的顺序**必须确定**。
//
// 真实缺陷 ✓：`extra` 是 map，直接 `range` 的顺序随机 ✗ ⇒ 同一份期望态每次部署生成
// 不同顺序的 env ✗ ⇒ Pod 模板 hash 变化 ⇒ 单副本（Recreate）负载每次部署都被无谓重建 ✗
// （会话 5 装 dev/test agent 时各重建一次 ✓，而 config-digest 完全一致 ✓）。
// 这里用同一个 map 反复合并，断言结果**完全一致且按 key 排序** ✓。
func TestMergeContainerEnvDeterministic(t *testing.T) {
	extra := map[string]string{
		"MDEPLOY_RELEASE_TAG": "stable",
		"MDEPLOY_SLOT_ROLE":   "serving",
		"MDEPLOY_LANE_ID":     "lane-1",
	}

	var first []corev1.EnvVar
	for i := 0; i < 300; i++ {
		c := &corev1.Container{}
		mergeContainerEnv(c, extra)
		if i == 0 {
			first = c.Env
			continue
		}
		if !reflect.DeepEqual(c.Env, first) {
			t.Fatalf("第 %d 次合并顺序不稳定：%v != %v", i, envNames(c.Env), envNames(first))
		}
	}

	// 追加顺序 = key 字典序（确定性来源 ✓）
	want := []string{"MDEPLOY_LANE_ID", "MDEPLOY_RELEASE_TAG", "MDEPLOY_SLOT_ROLE"}
	if got := envNames(first); !reflect.DeepEqual(got, want) {
		t.Fatalf("追加 env 未按 key 排序：got %v, want %v", got, want)
	}
}

// TestMergeContainerEnvOverwriteKeepsPosition 同名覆盖**不改位置**、新名追加在末尾 ✓。
//
// 位置保持是有意的：覆盖平台已知 env（如 MDEPLOY_SLOT_ROLE）时不该把它挪走，
// 否则每次部署都可能因"挪动"而改变模板 hash —— 同样是 A23 那类无谓滚动 ✗。
func TestMergeContainerEnvOverwriteKeepsPosition(t *testing.T) {
	c := &corev1.Container{Env: []corev1.EnvVar{
		{Name: "HTTP_PORT", Value: "8848"},
		{Name: "MDEPLOY_RELEASE_TAG", Value: "old"},
	}}
	mergeContainerEnv(c, map[string]string{
		"MDEPLOY_RELEASE_TAG": "stable",
		"MDEPLOY_SLOT_ROLE":   "serving",
	})

	if len(c.Env) != 3 {
		t.Fatalf("env 数量 = %d, want 3：%v", len(c.Env), envNames(c.Env))
	}
	if c.Env[1].Name != "MDEPLOY_RELEASE_TAG" || c.Env[1].Value != "stable" {
		t.Fatalf("同名覆盖失败（应保持位置并更新值）：%+v", c.Env[1])
	}
	if c.Env[2].Name != "MDEPLOY_SLOT_ROLE" {
		t.Fatalf("新名应追加在末尾：%v", envNames(c.Env))
	}
}

// TestMergeContainerEnvNilAndEmpty 边界：空 map / nil 容器不 panic、不产生 env ✓。
func TestMergeContainerEnvNilAndEmpty(t *testing.T) {
	c := &corev1.Container{Env: []corev1.EnvVar{{Name: "A", Value: "1"}}}
	mergeContainerEnv(c, nil)
	mergeContainerEnv(c, map[string]string{})
	if len(c.Env) != 1 || c.Env[0].Name != "A" {
		t.Fatalf("空 map 不应改动 env：%v", envNames(c.Env))
	}
	mergeContainerEnv(nil, map[string]string{"A": "1"}) // 不 panic 即可
}

func envNames(env []corev1.EnvVar) []string {
	out := make([]string, 0, len(env))
	for _, e := range env {
		out = append(out, e.Name)
	}
	return out
}
