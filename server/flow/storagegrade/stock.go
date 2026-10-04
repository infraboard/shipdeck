package storagegrade

import (
	"context"
	"fmt"
	"regexp"
	"time"

	"github.com/infraboard/mcube/v2/ioc/config/datasource"
)

// StockRow 一种数据在一个存储等级上的存量。
type StockRow struct {
	Kind          string `json:"kind" description:"数据种类"`
	KindLabel     string `json:"kind_label" description:"数据种类名称"`
	Priority      string `json:"priority" description:"存储等级"`
	PriorityLabel string `json:"priority_label" description:"存储等级名称"`
	RetentionDays int    `json:"retention_days" description:"保留天数，-1 表示不按时间清理"`
	Total         int64  `json:"total" description:"现存条数"`
	Expired       int64  `json:"expired" description:"已过期、本策略会删除的条数"`
}

// StockReport 当前可被数据保留策略覆盖的存量。
type StockReport struct {
	CountedAt time.Time  `json:"counted_at" description:"统计时间"`
	Total     int64      `json:"total" description:"现存合计"`
	Expired   int64      `json:"expired" description:"已过期合计"`
	Items     []StockRow `json:"items" description:"按数据种类与等级"`
}

type kindMeta struct {
	Kind  string
	Label string
}

var stockKindOrder = []kindMeta{
	{Kind: "event", Label: "操作事件"},
	{Kind: "task", Label: "任务"},
	{Kind: "pipeline_task", Label: "流水线运行"},
	{Kind: "cron_record", Label: "定时触发记录"},
}

var stockTimeColumn = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)

// CollectStock 按当前保留策略统计现存与已过期数量。
func CollectStock(ctx context.Context) (*StockReport, error) {
	cfg := ResolveConfig(ctx)
	now := time.Now()
	cutoffs := StockCutoffs{
		Low:    cutoffAt(cfg.DaysFor(StoragePriorityLow), now),
		Medium: cutoffAt(cfg.DaysFor(StoragePriorityMedium), now),
		High:   cutoffAt(cfg.DaysFor(StoragePriorityHigh), now),
	}
	byKind := map[string][]PriorityCount{}
	for _, c := range ListCleanables() {
		if c == nil {
			continue
		}
		rows, err := c.Stock(ctx, cutoffs)
		if err != nil {
			return nil, fmt.Errorf("统计 %s 失败: %w", c.ResourceKind(), err)
		}
		byKind[c.ResourceKind()] = rows
	}

	report := &StockReport{CountedAt: now, Items: make([]StockRow, 0, len(stockKindOrder)*4)}
	seen := map[string]bool{}
	for _, meta := range stockKindOrder {
		seen[meta.Kind] = true
		appendKind(report, meta, byKind[meta.Kind], cfg)
	}
	for kind, rows := range byKind {
		if seen[kind] {
			continue
		}
		appendKind(report, kindMeta{Kind: kind, Label: kind}, rows, cfg)
	}
	return report, nil
}

func cutoffAt(days int, now time.Time) time.Time {
	if days < 0 {
		return time.Time{}
	}
	return now.Add(-time.Duration(days) * 24 * time.Hour)
}

func appendKind(report *StockReport, meta kindMeta, rows []PriorityCount, cfg RetentionConfig) {
	indexed := map[StoragePriority]PriorityCount{}
	for _, row := range rows {
		p := Normalize(row.Priority)
		cur := indexed[p]
		cur.Priority = p
		cur.Total += row.Total
		cur.Expired += row.Expired
		indexed[p] = cur
	}
	for _, p := range []StoragePriority{
		StoragePriorityLow,
		StoragePriorityMedium,
		StoragePriorityHigh,
		StoragePriorityPermanent,
	} {
		cur := indexed[p]
		if p == StoragePriorityPermanent {
			cur.Expired = 0
		}
		report.Total += cur.Total
		report.Expired += cur.Expired
		report.Items = append(report.Items, StockRow{
			Kind:          meta.Kind,
			KindLabel:     meta.Label,
			Priority:      p.String(),
			PriorityLabel: priorityLabel(p),
			RetentionDays: cfg.DaysFor(p),
			Total:         cur.Total,
			Expired:       cur.Expired,
		})
	}
}

func priorityLabel(p StoragePriority) string {
	switch Normalize(p) {
	case StoragePriorityLow:
		return "Low"
	case StoragePriorityMedium:
		return "Medium"
	case StoragePriorityHigh:
		return "High"
	default:
		return "Permanent"
	}
}

type priorityScan struct {
	Priority int16 `gorm:"column:priority"`
	Total    int64 `gorm:"column:total"`
	Expired  int64 `gorm:"column:expired"`
}

// QueryPriorityStock 一次分组统计某张表的现存与已过期。
// extra 只能是调用方写死的条件，例如 " AND status IN ?"；时间列只允许标识符。
func QueryPriorityStock(
	ctx context.Context,
	model any,
	timeColumn, extra string,
	extraArgs []any,
	cutoffs StockCutoffs,
) ([]PriorityCount, error) {
	if !stockTimeColumn.MatchString(timeColumn) {
		return nil, fmt.Errorf("invalid stock time column %q", timeColumn)
	}
	when := fmt.Sprintf("WHEN storage_priority = ? AND `%s` < ?%s THEN 1", timeColumn, extra)
	expired := fmt.Sprintf("CAST(SUM(CASE %s %s %s ELSE 0 END) AS SIGNED)", when, when, when)
	args := make([]any, 0, 12)
	for _, pair := range []struct {
		p StoragePriority
		t time.Time
	}{
		{StoragePriorityLow, cutoffs.Low},
		{StoragePriorityMedium, cutoffs.Medium},
		{StoragePriorityHigh, cutoffs.High},
	} {
		args = append(args, int16(pair.p), pair.t)
		args = append(args, extraArgs...)
	}
	var scanned []priorityScan
	err := datasource.DBFromCtx(ctx).Model(model).
		Select("storage_priority AS priority, COUNT(*) AS total, "+expired+" AS expired", args...).
		Group("storage_priority").
		Scan(&scanned).Error
	if err != nil {
		return nil, err
	}
	out := make([]PriorityCount, 0, len(scanned))
	for _, row := range scanned {
		out = append(out, PriorityCount{
			Priority: StoragePriority(row.Priority),
			Total:    row.Total,
			Expired:  row.Expired,
		})
	}
	return out, nil
}
