package kube

import (
	"sort"

	corev1 "k8s.io/api/core/v1"
)

// mergeContainerEnv 把平台注入的 env 合并进容器：同名覆盖（保持原位置）、新名追加。
//
// 追加顺序**必须确定**（真实踩到 ⇒ OPEN_ITEMS A23 ✓）：
// `extra` 是 map，直接 `range` 的顺序**随机** ⇒ 同一份期望态每次部署生成不同顺序的 env
// ⇒ Pod 模板 hash 变化 ⇒ 单副本（Recreate）负载**每次部署都被无谓重建** ✗
// （会话 5 装 dev/test agent 时各重建一次 ✓，而 `shipdeck.io/config-digest` 完全一致 ✓）。
// 因此这里对 key **排序后再合并** ✓ —— 顺序稳定，部署才是幂等的 ✓。
func mergeContainerEnv(container *corev1.Container, extra map[string]string) {
	if container == nil || len(extra) == 0 {
		return
	}
	index := make(map[string]int, len(container.Env))
	for i, e := range container.Env {
		index[e.Name] = i
	}
	keys := make([]string, 0, len(extra))
	for k := range extra {
		if k == "" {
			continue
		}
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		v := extra[k]
		if i, ok := index[k]; ok {
			container.Env[i].Value = v
		} else {
			container.Env = append(container.Env, corev1.EnvVar{Name: k, Value: v})
		}
	}
}
