package kube

import (
	"strings"
	"testing"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
)

const (
	yamlConfigMap = `apiVersion: v1
kind: ConfigMap
metadata:
  name: demo-config
data:
  a.yaml: "x: 1"
`
	yamlPVC = `apiVersion: v1
kind: PersistentVolumeClaim
metadata:
  name: demo-data
spec:
  accessModes: ["ReadWriteOnce"]
  resources:
    requests:
      storage: 1Gi
`
	yamlService = `apiVersion: v1
kind: Service
metadata:
  name: demo
spec:
  selector:
    app: demo
  ports:
    - port: 80
`
	yamlDeployment = `apiVersion: apps/v1
kind: Deployment
metadata:
  name: demo
spec:
  template:
    spec:
      containers:
        - name: app
          image: nginx:1.0
`
)

// 应用顺序必须是「配置/存储 → 入口 → 负载」，否则 Pod 会因依赖缺失起不来。
func TestOrderManifestDocsByPhase(t *testing.T) {
	got, err := OrderManifestDocs([]WorkloadManifestDoc{
		{Kind: "Deployment", YAML: yamlDeployment},
		{Kind: "Service", YAML: yamlService},
		{Kind: "ConfigMap", YAML: yamlConfigMap},
		{Kind: "PersistentVolumeClaim", YAML: yamlPVC},
	})
	if err != nil {
		t.Fatalf("order: %v", err)
	}
	want := []string{"configmap", "persistentvolumeclaim", "service", "deployment"}
	if len(got) != len(want) {
		t.Fatalf("want %d docs, got %d", len(want), len(got))
	}
	for i := range want {
		if got[i].Kind != want[i] {
			t.Fatalf("doc[%d] = %s, want %s（顺序=%v）", i, got[i].Kind, want[i], kindsOf(got))
		}
	}
}

// 同阶段内保持调用方给出的相对顺序，避免"每次部署顺序都变"。
func TestOrderManifestDocsKeepsRelativeOrderWithinPhase(t *testing.T) {
	got, err := OrderManifestDocs([]WorkloadManifestDoc{
		{Kind: "Secret", YAML: "kind: Secret\nmetadata:\n  name: s1\n"},
		{Kind: "ConfigMap", YAML: yamlConfigMap},
		{Kind: "PersistentVolumeClaim", YAML: yamlPVC},
	})
	if err != nil {
		t.Fatalf("order: %v", err)
	}
	if got[0].Kind != "secret" || got[1].Kind != "configmap" || got[2].Kind != "persistentvolumeclaim" {
		t.Fatalf("relative order not preserved: %v", kindsOf(got))
	}
}

func TestOrderManifestDocsRejectsUnknownKind(t *testing.T) {
	if _, err := OrderManifestDocs([]WorkloadManifestDoc{{Kind: "DaemonSet", YAML: "kind: DaemonSet\n"}}); err == nil {
		t.Fatal("DaemonSet 不在白名单，应当报错而不是静默跳过")
	}
}

func TestOrderManifestDocsInfersKindFromYAML(t *testing.T) {
	got, err := OrderManifestDocs([]WorkloadManifestDoc{
		{YAML: yamlConfigMap},
		{Kind: "Deployment", YAML: yamlDeployment},
	})
	if err != nil {
		t.Fatalf("order: %v", err)
	}
	if got[0].Kind != "configmap" || got[1].Kind != "deployment" {
		t.Fatalf("kind inference failed: %v", kindsOf(got))
	}
}

func TestOrderManifestDocsSkipsEmptyYAML(t *testing.T) {
	got, err := OrderManifestDocs([]WorkloadManifestDoc{
		{Kind: "ConfigMap", YAML: "   "},
		{Kind: "Deployment", YAML: yamlDeployment},
	})
	if err != nil {
		t.Fatalf("order: %v", err)
	}
	if len(got) != 1 || got[0].Kind != "deployment" {
		t.Fatalf("empty doc should be skipped: %v", kindsOf(got))
	}
}

func TestNormalizeManifestKindAliases(t *testing.T) {
	cases := map[string]string{
		"PVC":                   ManifestKindPersistentVolumeClaim,
		"cm":                    ManifestKindConfigMap,
		"Deploy":                ManifestKindDeployment,
		" sts ":                 ManifestKindStatefulSet,
		"ConfigMap":             ManifestKindConfigMap,
		"PersistentVolumeClaim": ManifestKindPersistentVolumeClaim,
	}
	for in, want := range cases {
		if got := NormalizeManifestKind(in); got != want {
			t.Fatalf("NormalizeManifestKind(%q) = %q, want %q", in, got, want)
		}
	}
}

func kindsOf(docs []WorkloadManifestDoc) []string {
	out := make([]string, 0, len(docs))
	for _, d := range docs {
		out = append(out, d.Kind)
	}
	return out
}

// 期望容量/访问模式与实际不一致必须给出可读差异，而不是返回一句 "not match"。
func TestPersistentVolumeClaimSpecDiff(t *testing.T) {
	desired := &corev1.PersistentVolumeClaim{}
	desired.Spec.Resources.Requests = corev1.ResourceList{corev1.ResourceStorage: resource.MustParse("5Gi")}
	desired.Spec.AccessModes = []corev1.PersistentVolumeAccessMode{corev1.ReadWriteOnce}

	existing := &corev1.PersistentVolumeClaim{}
	existing.Spec.Resources.Requests = corev1.ResourceList{corev1.ResourceStorage: resource.MustParse("1Gi")}
	existing.Spec.AccessModes = []corev1.PersistentVolumeAccessMode{corev1.ReadWriteOnce}

	diff := persistentVolumeClaimSpecDiff(existing, desired)
	if diff == "" {
		t.Fatal("容量不一致应当报出差异")
	}
	if !strings.Contains(diff, "5Gi") || !strings.Contains(diff, "1Gi") {
		t.Fatalf("差异描述应含期望与实际容量，got %q", diff)
	}

	// 一致时不能误报
	same := &corev1.PersistentVolumeClaim{}
	same.Spec.Resources.Requests = corev1.ResourceList{corev1.ResourceStorage: resource.MustParse("5Gi")}
	same.Spec.AccessModes = []corev1.PersistentVolumeAccessMode{corev1.ReadWriteOnce}
	if diff := persistentVolumeClaimSpecDiff(same, desired); diff != "" {
		t.Fatalf("规格一致时不应报差异，got %q", diff)
	}
}
