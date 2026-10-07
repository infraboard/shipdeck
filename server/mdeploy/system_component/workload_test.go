package systemcomponent

import (
	"strings"
	"testing"
)

// 清单里的工作负载名/容器名必须能被准确取出，否则执行器改写 Pod 标签后
// Service selector 就选不到 Pod（部署成功但访问不通）。
func TestWorkloadNamesFromCatalog(t *testing.T) {
	c, err := Describe(ComponentApisixGateway)
	if err != nil {
		t.Fatalf("describe: %v", err)
	}
	specs, err := c.UnitSpecs(testParams())
	if err != nil {
		t.Fatalf("unit specs: %v", err)
	}
	want := map[string]string{"etcd": "etcd", "apisix": "apisix"}
	for _, spec := range specs {
		depName, containerName, err := WorkloadNames(spec.Manifests)
		if err != nil {
			t.Fatalf("步骤 %s: %v", spec.Name, err)
		}
		if depName != want[spec.Name] {
			t.Fatalf("步骤 %s 工作负载名 = %q, want %q", spec.Name, depName, want[spec.Name])
		}
		if containerName != want[spec.Name] {
			t.Fatalf("步骤 %s 容器名 = %q, want %q", spec.Name, containerName, want[spec.Name])
		}
	}
}

// 清单里必须真的存在与 Service selector 对齐的标签。
func TestCatalogManifestsSelectorMatchesWorkloadName(t *testing.T) {
	c, _ := Describe(ComponentApisixGateway)
	specs, _ := c.UnitSpecs(testParams())
	for _, spec := range specs {
		depName, _, err := WorkloadNames(spec.Manifests)
		if err != nil {
			t.Fatalf("步骤 %s: %v", spec.Name, err)
		}
		for _, doc := range spec.Manifests {
			if doc.Kind != "service" {
				continue
			}
			want := "app.kubernetes.io/name: " + depName
			if !strings.Contains(doc.YAML, want) {
				t.Fatalf("步骤 %s 的 Service selector 与工作负载名 %q 不一致（应为 %q），会导致选不到 Pod:\n%s",
					spec.Name, depName, want, doc.YAML)
			}
		}
	}
}

func TestWorkloadNamesMissingWorkload(t *testing.T) {
	if _, _, err := WorkloadNames(nil); err == nil {
		t.Fatal("没有工作负载文档时应当报错")
	}
}
