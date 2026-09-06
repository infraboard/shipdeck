package kube

import corev1 "k8s.io/api/core/v1"

func mergeContainerEnv(container *corev1.Container, extra map[string]string) {
	if container == nil || len(extra) == 0 {
		return
	}
	index := make(map[string]int, len(container.Env))
	for i, e := range container.Env {
		index[e.Name] = i
	}
	for k, v := range extra {
		if k == "" {
			continue
		}
		if i, ok := index[k]; ok {
			container.Env[i].Value = v
		} else {
			container.Env = append(container.Env, corev1.EnvVar{Name: k, Value: v})
		}
	}
}
