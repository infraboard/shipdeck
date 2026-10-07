package kube

import (
	"strings"
	"testing"
)

// 部署名必须能从清单里取出来，且多文档里只认工作负载那一份。
func TestWorkloadNameFromMultiDoc(t *testing.T) {
	docs, err := SplitYAMLDocs(yamlConfigMap + "---\n" + yamlDeployment)
	if err != nil {
		t.Fatalf("split: %v", err)
	}
	name, container, err := WorkloadName(docs)
	if err != nil {
		t.Fatalf("workload name: %v", err)
	}
	if name != "demo" || container != "app" {
		t.Fatalf("got name=%q container=%q, want demo/app", name, container)
	}
}

func TestWorkloadNameRejectsManifestWithoutWorkload(t *testing.T) {
	docs, err := SplitYAMLDocs(yamlConfigMap)
	if err != nil {
		t.Fatalf("split: %v", err)
	}
	if _, _, err := WorkloadName(docs); err == nil {
		t.Fatal("没有工作负载文档时应当报错")
	}
}

// Service selector 与部署名不一致 = Service 选不到 Pod，必须能被检出。
func TestServiceSelectorsMatchWorkload(t *testing.T) {
	matching := WorkloadManifestDoc{Kind: "service", YAML: `apiVersion: v1
kind: Service
metadata:
  name: demo
spec:
  selector:
    app.kubernetes.io/name: demo
`}
	mismatching := WorkloadManifestDoc{Kind: "service", YAML: `apiVersion: v1
kind: Service
metadata:
  name: demo
spec:
  selector:
    app.kubernetes.io/name: other
`}

	if bad, err := ServiceSelectorsMatchWorkload([]WorkloadManifestDoc{matching}, "demo"); err != nil || len(bad) != 0 {
		t.Fatalf("一致时不应报问题: %v %v", bad, err)
	}
	bad, err := ServiceSelectorsMatchWorkload([]WorkloadManifestDoc{mismatching}, "demo")
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if len(bad) != 1 || !strings.Contains(bad[0], "other") {
		t.Fatalf("不一致时应报出该 Service: %v", bad)
	}
}

// 不校验平台不会改写的自定义选择器标签，避免误伤。
func TestServiceSelectorsIgnoreUnmanagedLabels(t *testing.T) {
	custom := WorkloadManifestDoc{Kind: "service", YAML: `apiVersion: v1
kind: Service
metadata:
  name: demo
spec:
  selector:
    app.kubernetes.io/component: backend
`}
	if bad, err := ServiceSelectorsMatchWorkload([]WorkloadManifestDoc{custom}, "demo"); err != nil || len(bad) != 0 {
		t.Fatalf("自定义标签不应被判定为不一致: %v %v", bad, err)
	}
}

func TestServiceNames(t *testing.T) {
	docs, err := SplitYAMLDocs(yamlService + "---\n" + yamlDeployment)
	if err != nil {
		t.Fatalf("split: %v", err)
	}
	names, err := ServiceNames(docs)
	if err != nil {
		t.Fatalf("service names: %v", err)
	}
	if len(names) != 1 || names[0] != "demo" {
		t.Fatalf("want [demo], got %v", names)
	}
	// 只有工作负载时返回空，而不是报错
	only, _ := SplitYAMLDocs(yamlDeployment)
	if got, err := ServiceNames(only); err != nil || len(got) != 0 {
		t.Fatalf("无 Service 时应返回空: %v %v", got, err)
	}
}
