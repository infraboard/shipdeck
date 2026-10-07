// Package integrity 提供"平台记录 ↔ 实际存储"的一致性判定。
//
// 为什么需要它：dev Vault 数据丢失过一次，结果 **22 条密钥记录里只有 2 条有数据**，
// 而故障在**完全无关的功能**（灰度白名单）里以 `vault 路径不存在` 出现 —— 延迟、难关联。
// 这类"记录还在、数据没了"的漂移必须能**被巡检发现**，而不是等某个功能偶然踩到。
//
// 本包只做**纯判定**（两份清单进、差异出）：取清单的责任留给调用方（平台记录来自 DB、
// 实际路径来自存储后端），这样判定逻辑可以被单测与回放。
package integrity

import (
	"fmt"
	"sort"
	"strings"
)

// Record 一条平台密钥记录（判定所需的最小信息）。
type Record struct {
	SecretId string
	// Namespace 密钥所属空间（存储路径的一部分）。
	Namespace string
	Name      string
	// StorageKind 存储后端类型（vault / db …）；非 vault 的不参与 Vault 路径比对。
	StorageKind string
}

// StorageKey 该记录在存储后端里应有的路径键。
//
// 与平台的既有约定一致：`<namespace>/<secretId>`（调用方负责补前缀，例如 devops/mflow）。
func (r Record) StorageKey() string {
	return fmt.Sprintf("%s/%s", strings.TrimSpace(r.Namespace), strings.TrimSpace(r.SecretId))
}

// Gap 一条"记录存在、存储里没有"的缺口。
type Gap struct {
	Record Record
	// Key 期望的存储路径键。
	Key string
}

// Diff 比对平台记录与实际存储键集合，返回**缺失**项（纯函数）。
//
// existing 是存储里实际存在的键集合（同一命名规则，由调用方构造）。
// 只比 vault 后端：其它后端（db 等）的数据就在平台库里，不存在"路径丢失"这种漂移。
func Diff(records []Record, existing map[string]bool) []Gap {
	out := []Gap{}
	for _, r := range records {
		if kind := strings.ToLower(strings.TrimSpace(r.StorageKind)); kind != "" && kind != "vault" {
			continue
		}
		key := r.StorageKey()
		if existing[key] {
			continue
		}
		out = append(out, Gap{Record: r, Key: key})
	}
	// 稳定排序：报告可复现（排障时两次运行的顺序应一致）
	sort.SliceStable(out, func(i, j int) bool { return out[i].Key < out[j].Key })
	return out
}

// Summary 缺口的一句话描述（用于告警正文）。
func Summary(gaps []Gap) string {
	if len(gaps) == 0 {
		return "密钥存储一致"
	}
	names := make([]string, 0, len(gaps))
	for _, g := range gaps {
		label := strings.TrimSpace(g.Record.Name)
		if label == "" {
			label = g.Record.SecretId
		}
		names = append(names, label)
	}
	head := names
	if len(head) > 5 {
		head = head[:5]
	}
	// 只列出前几条，避免告警正文过长；条数如实给出
	return fmt.Sprintf("有 %d 条密钥在平台有记录、但存储里没有数据（%s%s）—— 读写它们会报「路径不存在」",
		len(gaps), strings.Join(head, "、"), map[bool]string{true: " 等", false: ""}[len(names) > 5])
}

// ProbeResult 对一条记录做"读一次"探测的结果。
type ProbeResult struct {
	Record Record
	// Err 读取返回的错误；nil 表示读到了。
	Err error
}

// Classify 判定一条探测结果是否构成缺口（纯函数）。
//
// **必须把"存储里没有"与"后端不可用"分开**：
// Vault 抖动一次就报一堆缺口，会把真正的"数据丢了"淹没在噪声里
// （真实教训：这次事故里 22 条记录只有 1 条有数据，如果连不上就当成缺失，
// 告警会彻底失去意义）。
//
// isNotFound 由调用方注入（把具体后端的错误翻译成"不存在"），
// 于是本函数保持纯函数、可单测、可回放。
func Classify(r ProbeResult, isNotFound func(error) bool) (Gap, bool) {
	if r.Err == nil {
		return Gap{}, false
	}
	if isNotFound != nil && isNotFound(r.Err) {
		return Gap{Record: r.Record, Key: r.Record.StorageKey()}, true
	}
	// 其它错误（连不上/权限/超时）⇒ **不算缺口**，由调用方另行上报为"巡检未完成"，
	// 避免把基础设施抖动误报成数据丢失。
	return Gap{}, false
}

// Gaps 从一批探测结果里汇总缺口（稳定排序，便于报告可复现）。
func Gaps(results []ProbeResult, isNotFound func(error) bool) []Gap {
	out := []Gap{}
	for _, r := range results {
		if g, ok := Classify(r, isNotFound); ok {
			out = append(out, g)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Key < out[j].Key })
	return out
}
