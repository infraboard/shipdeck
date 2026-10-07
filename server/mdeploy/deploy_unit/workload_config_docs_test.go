package deployunit

import (
	"strings"
	"testing"
)

const declaredDeploymentYAML = `apiVersion: apps/v1
kind: Deployment
metadata:
  name: declared
spec:
  template:
    spec:
      containers:
        - name: app
          image: from-unit-manifest:1.0
`

const declaredConfigMapYAML = `apiVersion: v1
kind: ConfigMap
metadata:
  name: declared-config
data:
  a.yaml: "x: 1"
`

func k8sUnit() *DeployUnit {
	unit := NewDeployUnit(*NewCreateDeployUnitSpec())
	unit.Platform = PLATFORM_K8S
	unit.Kind = KIND_DEPLOYMENT
	unit.Name = "demo"
	unit.Namespace = "default"
	unit.WorkloadSpec = WorkloadSpec{ArtifactRef: "registry.local/demo", ArtifactTag: "v1"}
	return unit
}

// 决策①：单元自己声明的清单为准 —— 部署内容必须与「部署配置」里看到的一致。
func TestDesiredKubeDocsPrefersDeclaredManifests(t *testing.T) {
	unit := k8sUnit()
	unit.WorkloadSpec.KindSpec = map[string]any{
		"manifests": map[string]any{
			"deployment": declaredDeploymentYAML,
			"configmap":  declaredConfigMapYAML,
		},
	}
	docs := DesiredKubeDocs(unit)
	if len(docs) != 2 {
		t.Fatalf("want 2 docs, got %d", len(docs))
	}
	byKind := map[string]string{}
	for _, d := range docs {
		byKind[d.Kind] = d.YAML
	}
	if byKind["deployment"] != declaredDeploymentYAML {
		t.Fatal("declared deployment manifest must win over the generated default")
	}
	if byKind["configmap"] != declaredConfigMapYAML {
		t.Fatal("declared ConfigMap manifest must be returned")
	}
}

// 没有声明清单时，模板/默认渲染只作为「生成器」兜底。
func TestDesiredKubeDocsFallsBackToGenerated(t *testing.T) {
	unit := k8sUnit()
	unit.Exposure = ExposureSpec{Enabled: true, Type: EXPOSURE_CLUSTER_IP, Ports: []ExposurePort{{Port: 80, TargetPort: 8080}}}

	docs := DesiredKubeDocs(unit)
	if len(docs) < 2 {
		t.Fatalf("want generated deployment + service, got %d", len(docs))
	}
	kinds := map[string]bool{}
	for _, d := range docs {
		kinds[d.Kind] = true
	}
	if !kinds["deployment"] || !kinds["service"] {
		t.Fatalf("generated docs missing: %v", kinds)
	}
	if kinds["configmap"] {
		t.Fatal("没有关联配置时不应凭空生成 ConfigMap 文档")
	}
}

// manifest_yaml（单文档写法）也要被认作声明，并盖住生成结果。
func TestDesiredKubeDocsHonorsManifestYAML(t *testing.T) {
	unit := k8sUnit()
	unit.WorkloadSpec.KindSpec = map[string]any{"manifest_yaml": declaredDeploymentYAML}

	docs := DesiredKubeDocs(unit)
	if len(docs) != 1 {
		t.Fatalf("want 1 doc, got %d", len(docs))
	}
	if docs[0].Kind != "deployment" || strings.TrimSpace(docs[0].YAML) != strings.TrimSpace(declaredDeploymentYAML) {
		t.Fatalf("manifest_yaml not honored: kind=%s", docs[0].Kind)
	}
}

// 非 k8s 平台不该产出 k8s 文档（决策 D1：组件抽象不能绑死 k8s）。
func TestDesiredKubeDocsSkipsNonK8sPlatform(t *testing.T) {
	unit := k8sUnit()
	unit.Platform = PLATFORM_VM
	if docs := DesiredKubeDocs(unit); len(docs) != 0 {
		t.Fatalf("vm platform should not produce k8s docs, got %d", len(docs))
	}
}

func TestDeclaredManifestsEmptyByDefault(t *testing.T) {
	if got := DeclaredManifests(k8sUnit()); len(got) != 0 {
		t.Fatalf("fresh unit should declare nothing, got %v", got)
	}
}
