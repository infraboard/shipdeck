package event

import (
	"context"
	"fmt"
	"strings"

	"github.com/infraboard/mcube/v2/tools/diff"
)

func maxDiffLevel(records []diff.DiffRecord) diff.DiffLevel {
	max := diff.LevelInfo
	for _, r := range records {
		if r.Level > max {
			max = r.Level
		}
	}
	return max
}

func cloneEventSpec(base *EventSpec) *EventSpec {
	if base == nil {
		return nil
	}
	spec := *base
	if base.Label != nil {
		spec.Label = make(map[string]string, len(base.Label))
		for k, v := range base.Label {
			spec.Label[k] = v
		}
	}
	if base.Meta != nil {
		spec.Meta = make(map[string]string, len(base.Meta))
		for k, v := range base.Meta {
			spec.Meta[k] = v
		}
	}
	return &spec
}

func fieldTitle(r diff.DiffRecord) string {
	title := strings.TrimSpace(r.FieldDesc)
	if title == "" {
		title = strings.TrimSpace(r.FieldPath)
	}
	// 去掉匿名嵌入前缀，便于前端直接展示
	title = strings.TrimPrefix(title, "应用.")
	title = strings.TrimPrefix(title, "服务.")
	title = strings.TrimPrefix(title, "环境.")
	title = strings.TrimPrefix(title, "密钥.")
	title = strings.TrimPrefix(title, "JobStatus.")
	title = strings.TrimPrefix(title, "CreateJobSpec.")
	title = strings.TrimPrefix(title, "CreateJobRequest.")
	return title
}

func appendPrefixedLines(b *strings.Builder, prefix, value string) {
	if value == "" {
		b.WriteString(prefix)
		b.WriteByte('\n')
		return
	}
	lines := strings.Split(value, "\n")
	for _, line := range lines {
		b.WriteString(prefix)
		b.WriteString(line)
		b.WriteByte('\n')
	}
}

// formatUnifiedDiff 生成 IDE/Git 风格 unified diff，便于前端按行着色。
func formatUnifiedDiff(records []diff.DiffRecord) string {
	var b strings.Builder
	for i, r := range records {
		if i > 0 {
			b.WriteByte('\n')
		}
		b.WriteString("@@ ")
		b.WriteString(fieldTitle(r))
		b.WriteString(" @@\n")
		appendPrefixedLines(&b, "- ", r.GetOldValue())
		appendPrefixedLines(&b, "+ ", r.GetNewValue())
	}
	return strings.TrimRight(b.String(), "\n")
}

// BuildDiffEventSpec 将一次资源变更的 diff 合并为单条 EventSpec（纯函数，不落库）。
// 无变更时返回 base 的浅拷贝（无 IsDiff，保留原 StoragePriority）。
func BuildDiffEventSpec(base *EventSpec, records []diff.DiffRecord) *EventSpec {
	if base == nil {
		return nil
	}
	if len(records) == 0 {
		return cloneEventSpec(base)
	}

	spec := cloneEventSpec(base)
	spec.SetLevel(maxDiffLevel(records))
	if len(records) == 1 {
		r := records[0]
		field := fieldTitle(r)
		spec.SetMessage(fmt.Sprintf("%s（变更 %s）", base.Message, field))
		spec.SetDiffDetail(field, r.GetOldValue(), r.GetNewValue())
	} else {
		spec.SetMessage(fmt.Sprintf("%s（%d 项变更）", base.Message, len(records)))
		spec.SetDetail(diff.Summary(records))
		// before 留空，after 存 unified diff（兼容前端按行渲染）
		spec.SetDiffDetail("变更内容", "", formatUnifiedDiff(records))
	}
	spec.SetStoragePriority(StoragePriorityPermanent)
	return spec
}

// RecordResourceDiffs 将一次资源变更的 diff 合并为单条事件并落库（避免同一次保存产生多条 updated）。
func RecordResourceDiffs(ctx context.Context, base *EventSpec, records []diff.DiffRecord) {
	Record(ctx, BuildDiffEventSpec(base, records))
}

// RecordResourceChange 对比 before/after（先归一化 nil 容器）后记录变更事件。
func RecordResourceChange[T any](ctx context.Context, base *EventSpec, before, after T, opts ...*diff.Options) {
	RecordResourceDiffs(ctx, base, diff.CompareNormalized(before, after, opts...))
}
