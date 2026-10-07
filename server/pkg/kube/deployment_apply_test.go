package kube

import (
	"testing"

	appsv1 "k8s.io/api/apps/v1"
	"k8s.io/apimachinery/pkg/util/intstr"
)

// 真实线上清单快照（`deploy_unit/{shipdeck-agent}/workload-config` 里单元声明的 Deployment）。
// 用例必须用**真实输入**，否则"单测造的数据和线上不一样"，测过了线上照样挂（纪律第 4 条）。
const realAgentDeploymentManifest = `apiVersion: apps/v1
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
      serviceAccountName: shipdeck-agent
      containers:
        - name: agent
          image: 127.0.0.1:5001/shipdeck-agent:dev
          imagePullPolicy: IfNotPresent
          env:
            - { name: AGENT_CONNECT_SERVER_ADDRESS, value: "ws://host.docker.internal:8080" }
            - { name: HTTP_PORT, value: "8848" }
          ports:
            - { name: http, containerPort: 8848 }
          readinessProbe:
            httpGet: { path: /healthz, port: http }
            initialDelaySeconds: 5
            periodSeconds: 10
          resources:
            requests: { cpu: 50m, memory: 64Mi }
            limits: { cpu: 500m, memory: 256Mi }
`

func int32Ptr(v int32) *int32 { return &v }

// **本会话的核心回归用例**：调用方显式传 rolling（线上真实行为）时，单副本仍必须落到 Recreate。
//
// 真实 bug：执行器把平台策略 rolling 映射成**显式** `RollingUpdate` 传给 kube 层，
// 于是 kube 层"单副本补 Recreate"的默认逻辑（`if strategyType == ""`）**永远走不到** ⇒
// 单节点上 surge 副本内存不足 ⇒ 新 Pod 永远 Pending ⇒ 滚动更新卡死（用户实测）。
// 原来这个用例是抓不到的：老断言只覆盖"没传策略"的情况。
func TestRealAgentManifestSingleReplicaOverridesExplicitRolling(t *testing.T) {
	dep, err := parseDeploymentManifest(realAgentDeploymentManifest)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	applyCreateDeploymentPatches(dep, DeploymentApplyOptions{
		Namespace: "shipdeck-system",
		Image:     "127.0.0.1:5001/shipdeck-agent:dev",
		// 线上执行器过去就是这么传的（rollout 路径同样如此）
		StrategyType: appsv1.RollingUpdateDeploymentStrategyType,
	})
	if got, want := dep.Spec.Strategy.Type, appsv1.RecreateDeploymentStrategyType; got != want {
		t.Fatalf("单副本 + 显式 rolling：期望 %q，实际 %q（⇒ 单副本规则又被显式值绕过 ✗）", want, got)
	}
	if dep.Spec.Strategy.RollingUpdate != nil {
		t.Fatalf("Recreate 不能带 rollingUpdate 参数（k8s 校验会直接拒绝），实际 %+v", dep.Spec.Strategy.RollingUpdate)
	}
}

// 单副本 ⇒ Recreate 的判定（全平台唯一一处）：不管显式值是什么，也不管显式值是否为空。
func TestResolveDeploymentStrategyType(t *testing.T) {
	cases := []struct {
		name     string
		explicit appsv1.DeploymentStrategyType
		replicas *int32
		want     appsv1.DeploymentStrategyType
	}{
		{"单副本+显式rolling ⇒ Recreate", appsv1.RollingUpdateDeploymentStrategyType, int32Ptr(1), appsv1.RecreateDeploymentStrategyType},
		{"单副本+未指定 ⇒ Recreate", "", int32Ptr(1), appsv1.RecreateDeploymentStrategyType},
		{"0 副本+未指定 ⇒ Recreate", "", int32Ptr(0), appsv1.RecreateDeploymentStrategyType},
		{"副本数未声明(按 1 计) ⇒ Recreate", "", nil, appsv1.RecreateDeploymentStrategyType},
		{"显式要求 recreate ⇒ Recreate", appsv1.RecreateDeploymentStrategyType, int32Ptr(3), appsv1.RecreateDeploymentStrategyType},
		{"多副本+显式rolling ⇒ RollingUpdate", appsv1.RollingUpdateDeploymentStrategyType, int32Ptr(3), appsv1.RollingUpdateDeploymentStrategyType},
		{"多副本+未指定 ⇒ RollingUpdate(默认)", "", int32Ptr(2), appsv1.RollingUpdateDeploymentStrategyType},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := ResolveDeploymentStrategyType(tc.explicit, tc.replicas); got != tc.want {
				t.Fatalf("期望 %q，实际 %q", tc.want, got)
			}
		})
	}
}

// 多副本要保留零中断能力：RollingUpdate 参数必须原样落到对象上。
func TestMultiReplicaKeepsRollingUpdateParams(t *testing.T) {
	dep, err := parseDeploymentManifest(realAgentDeploymentManifest)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	maxUnavailable, maxSurge := "0", "1"
	applyCreateDeploymentPatches(dep, DeploymentApplyOptions{
		Namespace:      "shipdeck-system",
		Image:          "127.0.0.1:5001/shipdeck-agent:dev",
		Replicas:       int32Ptr(3),
		StrategyType:   appsv1.RollingUpdateDeploymentStrategyType,
		MaxUnavailable: &maxUnavailable,
		MaxSurge:       &maxSurge,
	})
	if dep.Spec.Strategy.Type != appsv1.RollingUpdateDeploymentStrategyType {
		t.Fatalf("多副本应保持 RollingUpdate，实际 %q", dep.Spec.Strategy.Type)
	}
	ru := dep.Spec.Strategy.RollingUpdate
	if ru == nil || ru.MaxUnavailable == nil || ru.MaxSurge == nil {
		t.Fatalf("rollingUpdate 参数丢失: %+v", ru)
	}
	if ru.MaxSurge.String() != maxSurge || ru.MaxUnavailable.String() != maxUnavailable {
		t.Fatalf("rollingUpdate 参数不对: surge=%s unavailable=%s", ru.MaxSurge, ru.MaxUnavailable)
	}
}

// 从 RollingUpdate 改成 Recreate 时必须清掉 rollingUpdate 残留参数：
// k8s 校验不允许 Recreate 带 rollingUpdate（否则 Update 被 apiserver 直接拒绝）。
// 这条正是"滚动路径改策略"最容易踩的坑。
func TestRecreateClearsStaleRollingUpdateParams(t *testing.T) {
	dep, err := parseDeploymentManifest(realAgentDeploymentManifest)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	// 模拟集群里已有的对象：正在 RollingUpdate，且带着参数
	surge := intstr.FromString("25%")
	dep.Spec.Strategy.Type = appsv1.RollingUpdateDeploymentStrategyType
	dep.Spec.Strategy.RollingUpdate = &appsv1.RollingUpdateDeployment{MaxSurge: &surge}

	applyDeploymentSpec(dep, DeploymentApplyOptions{
		Image:        "127.0.0.1:5001/shipdeck-agent:dev",
		Replicas:     int32Ptr(1),
		StrategyType: appsv1.RollingUpdateDeploymentStrategyType,
	})
	if dep.Spec.Strategy.Type != appsv1.RecreateDeploymentStrategyType {
		t.Fatalf("期望 Recreate，实际 %q", dep.Spec.Strategy.Type)
	}
	if dep.Spec.Strategy.RollingUpdate != nil {
		t.Fatalf("Recreate 仍带着残留 rollingUpdate（会被 apiserver 拒绝）: %+v", dep.Spec.Strategy.RollingUpdate)
	}
}

// 副本数必须先落地再判定策略：显式 Replicas=1 覆盖到多副本对象上时，策略要跟着变成 Recreate。
func TestReplicasAppliedBeforeStrategyDecision(t *testing.T) {
	dep, err := parseDeploymentManifest(realAgentDeploymentManifest)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	dep.Spec.Replicas = int32Ptr(3) // 集群里现在是 3 副本
	applyDeploymentSpec(dep, DeploymentApplyOptions{
		Image:        "127.0.0.1:5001/shipdeck-agent:dev",
		Replicas:     int32Ptr(1),
		StrategyType: appsv1.RollingUpdateDeploymentStrategyType,
	})
	if dep.Spec.Replicas == nil || *dep.Spec.Replicas != 1 {
		t.Fatalf("副本数未落地: %v", dep.Spec.Replicas)
	}
	if dep.Spec.Strategy.Type != appsv1.RecreateDeploymentStrategyType {
		t.Fatalf("缩到单副本后策略应为 Recreate，实际 %q（⇒ 判定用了旧副本数 ✗）", dep.Spec.Strategy.Type)
	}
}
