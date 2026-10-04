package storagegrade

import (
	"context"
	"fmt"
	"time"
)

// PurgeDetail 单次清理明细。
type PurgeDetail struct {
	Kind     string `json:"kind" description:"类型/形态"`
	Priority string `json:"priority" description:"优先级"`
	Deleted  int64  `json:"deleted" description:"deleted"`
	Error    string `json:"error,omitempty" description:"错误信息"`
}

// PurgeResult 一轮清理结果。
type PurgeResult struct {
	TotalDeleted int64         `json:"total_deleted" description:"total deleted"`
	Details      []PurgeDetail `json:"details,omitempty" description:"details"`
	StartedAt    time.Time     `json:"started_at" description:"started 时间"`
	FinishedAt   time.Time     `json:"finished_at" description:"finished 时间"`
}

// PurgeAccepted 手动清理已接单。积压多时在后台按批删到没有过期数据，结果写入清理记录。
type PurgeAccepted struct {
	Accepted bool   `json:"accepted" description:"是否已开始"`
	Message  string `json:"message" description:"提示"`
}

// ExecutePurge 按当前保留配置执行一轮清理（不加锁；由调用方持锁）。
func ExecutePurge(ctx context.Context) *PurgeResult {
	cfg := ResolveConfig(ctx)
	batch := cfg.PurgeBatch
	if batch <= 0 {
		batch = 5000
	}
	res := &PurgeResult{
		StartedAt: time.Now().UTC(),
		Details:   make([]PurgeDetail, 0),
	}
	now := res.StartedAt
	for _, p := range PurgeablePriorities() {
		days := cfg.DaysFor(p)
		if days < 0 {
			continue
		}
		olderThan := now.Add(-time.Duration(days) * 24 * time.Hour)
		for _, c := range ListCleanables() {
			d := PurgeDetail{Kind: c.ResourceKind(), Priority: p.String()}
			n, err := c.PurgeBatch(ctx, p, olderThan, batch)
			if err != nil {
				d.Error = err.Error()
				res.Details = append(res.Details, d)
				continue
			}
			d.Deleted = n
			res.TotalDeleted += n
			if n > 0 || d.Error != "" {
				res.Details = append(res.Details, d)
			}
		}
	}
	res.FinishedAt = time.Now().UTC()
	return res
}

func (r *PurgeResult) SummaryMessage() string {
	if r == nil {
		return "数据保留清理未执行"
	}
	if r.TotalDeleted > 0 {
		return fmt.Sprintf("数据保留清理完成，共删除 %d 条", r.TotalDeleted)
	}
	return "数据保留清理已执行，本轮无删除"
}
