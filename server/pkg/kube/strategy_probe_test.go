package kube

import (
	"testing"

	appsv1 "k8s.io/api/apps/v1"
)

// 单副本 Deployment 的默认策略必须是 **Recreate** ✓✓（真实 bug 的回归用例 ✓）。
//
// 背景：原来 `applyCreateDeploymentPatches` **强制 RollingUpdate** ✗ ⇒ 单节点上 surge 副本
// 内存不足 ⇒ 新 Pod 永远 Pending ✗ ⇒ 滚动更新卡死 ✓（用户实测 ✓）。
// 用**真实单元快照**的清单做输入 ✓，避免"单测造的数据和线上不一样" ✗。
func TestSingleReplicaDeploymentDefaultsToRecreate(t *testing.T) {
	yamlText := `apiVersion: apps/v1
kind: Deployment
metadata:
  name: shipdeck-agent
  namespace: shipdeck-system
  labels: { app: shipdeck-agent }
spec:
  replicas: 1
  selector:
    matchLabels: { app: shipdeck-agent }
  template:
    metadata:
      labels: { app: shipdeck-agent }
    spec:
      containers:
        - name: agent
          image: 127.0.0.1:5001/shipdeck-agent:dev
`
	dep, err := parseDeploymentManifest(yamlText)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	t.Logf("parse 后 replicas=%v strategy=%q", dep.Spec.Replicas, dep.Spec.Strategy.Type)
	applyCreateDeploymentPatches(dep, DeploymentApplyOptions{Namespace: "shipdeck-system"})
	got := dep.Spec.Strategy.Type
	t.Logf("补默认后 strategy=%q", got)
	var want appsv1.DeploymentStrategyType = appsv1.RecreateDeploymentStrategyType
	if got != want {
		t.Fatalf("期望 %q，实际 %q（⇒ 默认策略没补上 ✗）", want, got)
	}
}
