package kube

import "testing"

const multiDocYAML = `# 注释不算文档
apiVersion: v1
kind: ConfigMap
metadata:
  name: c1
---
apiVersion: v1
kind: PersistentVolumeClaim
metadata:
  name: p1
---
apiVersion: apps/v1
kind: Deployment
metadata:
  name: d1
`

func TestSplitYAMLDocs(t *testing.T) {
	docs, err := SplitYAMLDocs(multiDocYAML)
	if err != nil {
		t.Fatalf("split: %v", err)
	}
	if len(docs) != 3 {
		t.Fatalf("want 3 docs, got %d", len(docs))
	}
	want := []string{"configmap", "persistentvolumeclaim", "deployment"}
	for i, w := range want {
		if docs[i].Kind != w {
			t.Fatalf("doc[%d] kind = %s, want %s", i, docs[i].Kind, w)
		}
		if docs[i].YAML == "" {
			t.Fatalf("doc[%d] 内容为空", i)
		}
	}
}

func TestSplitYAMLDocsSingleDocWithoutSeparator(t *testing.T) {
	docs, err := SplitYAMLDocs("apiVersion: v1\nkind: Service\nmetadata:\n  name: s1\n")
	if err != nil {
		t.Fatalf("split: %v", err)
	}
	if len(docs) != 1 || docs[0].Kind != "service" {
		t.Fatalf("want single service doc, got %+v", docs)
	}
}

func TestSplitYAMLDocsEmpty(t *testing.T) {
	docs, err := SplitYAMLDocs("   \n---\n  \n")
	if err != nil {
		t.Fatalf("split: %v", err)
	}
	if len(docs) != 0 {
		t.Fatalf("want no docs, got %d", len(docs))
	}
}

func TestSplitYAMLDocsRejectsUnknownKind(t *testing.T) {
	if _, err := SplitYAMLDocs("apiVersion: v1\nmetadata:\n  name: x\n"); err == nil {
		t.Fatal("缺少 kind 应当报错")
	}
}

// 单元清单按 kind 唯一：同 kind 两份必须报错，否则会静默少下发资源。
func TestManifestsByKindRejectsDuplicateKind(t *testing.T) {
	_, err := ManifestsByKind([]WorkloadManifestDoc{
		{Kind: "Service", YAML: "kind: Service\nmetadata:\n  name: a\n"},
		{Kind: "service", YAML: "kind: Service\nmetadata:\n  name: b\n"},
	})
	if err == nil {
		t.Fatal("同 kind 两份应当报错")
	}
}

func TestManifestsByKind(t *testing.T) {
	got, err := ManifestsByKind([]WorkloadManifestDoc{
		{Kind: "PVC", YAML: "kind: PersistentVolumeClaim\n"},
		{Kind: "Deployment", YAML: "kind: Deployment\n"},
		{Kind: "ConfigMap", YAML: "  "},
	})
	if err != nil {
		t.Fatalf("byKind: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("want 2, got %d (%v)", len(got), got)
	}
	if _, ok := got["persistentvolumeclaim"]; !ok {
		t.Fatal("pvc 别名未归一化")
	}
	if _, ok := got["deployment"]; !ok {
		t.Fatal("deployment 缺失")
	}
}

// 清单文件常带说明头（第一个 --- 之前全是注释）—— 不能把它当成一份文档。
func TestSplitYAMLDocsSkipsLeadingCommentBlock(t *testing.T) {
	docs, err := SplitYAMLDocs("# 说明\n# 占位符 ${X}\n---\napiVersion: v1\nkind: ConfigMap\nmetadata:\n  name: c1\n")
	if err != nil {
		t.Fatalf("split: %v", err)
	}
	if len(docs) != 1 || docs[0].Kind != "configmap" {
		t.Fatalf("want single configmap doc, got %+v", docs)
	}
}
