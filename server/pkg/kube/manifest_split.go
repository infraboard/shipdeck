package kube

import (
	"fmt"
	"strings"
)

// SplitYAMLDocs 把多文档 YAML 拆成单文档列表，并归一化 kind。
//
// 为什么要拆：部署单元的 `KindSpec["manifests"]` 是「按 kind 一个文档」的结构，
// 而组件的分步清单天然是多文档（一个步骤里含 PVC + Deployment + Service）。
//
// 实现说明：按行首的 `---` 切分。若某个文档的块标量正文里出现独占一行的 `---`，
// 会被误切 —— 本仓库的组件清单不涉及这种情况；真要覆盖需走完整 YAML 解码，
// 这里优先保持零额外依赖与可预测行为。
func SplitYAMLDocs(content string) ([]WorkloadManifestDoc, error) {
	lines := strings.Split(strings.ReplaceAll(content, "\r\n", "\n"), "\n")
	var chunks []string
	var buf []string
	flush := func() {
		chunk := strings.TrimSpace(strings.Join(buf, "\n"))
		buf = buf[:0]
		if chunk != "" {
			chunks = append(chunks, chunk)
		}
	}
	for _, line := range lines {
		if strings.TrimSpace(line) == "---" {
			flush()
			continue
		}
		buf = append(buf, line)
	}
	flush()

	docs := make([]WorkloadManifestDoc, 0, len(chunks))
	for i, chunk := range chunks {
		// 文件头的说明注释（第一个 --- 之前）不是文档，跳过；但"有正文却没 kind"必须报错。
		if isCommentOnlyYAML(chunk) {
			continue
		}
		kind, err := InferManifestKind(chunk)
		if err != nil {
			return nil, fmt.Errorf("文档 %d: %w", i, err)
		}
		docs = append(docs, WorkloadManifestDoc{Kind: NormalizeManifestKind(kind), YAML: chunk})
	}
	return docs, nil
}

// isCommentOnlyYAML 判断一段内容是否只有注释与空行（即不构成一份清单文档）。
func isCommentOnlyYAML(chunk string) bool {
	for _, line := range strings.Split(chunk, "\n") {
		t := strings.TrimSpace(line)
		if t == "" || strings.HasPrefix(t, "#") {
			continue
		}
		return false
	}
	return true
}

// ManifestsByKind 把单文档列表收成「kind → YAML」，供写入部署单元的 KindSpec["manifests"]。
// 同 kind 出现多份时报错：单元清单结构按 kind 唯一，静默取一份会导致少下发资源。
func ManifestsByKind(docs []WorkloadManifestDoc) (map[string]string, error) {
	out := make(map[string]string, len(docs))
	for _, d := range docs {
		kind := NormalizeManifestKind(d.Kind)
		if strings.TrimSpace(d.YAML) == "" {
			continue
		}
		if _, dup := out[kind]; dup {
			return nil, fmt.Errorf("同一个单元里出现多份 %s 文档；单元清单按 kind 唯一，请拆成多个部署单元", kind)
		}
		out[kind] = d.YAML
	}
	return out, nil
}
