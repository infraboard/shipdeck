package crontab

import (
	"fmt"
	"strings"
	"time"

	cron "github.com/robfig/cron/v3"
)

// ParseCronSchedule 解析 cron 表达式；timezone 为 IANA 名称，空则 UTC。
func ParseCronSchedule(expr, timezone string) (cron.Schedule, *time.Location, error) {
	expr = strings.TrimSpace(expr)
	if expr == "" {
		return nil, nil, fmt.Errorf("cron_expr 不能为空")
	}
	loc, err := resolveTimezone(timezone)
	if err != nil {
		return nil, nil, err
	}
	parser := cron.NewParser(cron.SecondOptional | cron.Minute | cron.Hour | cron.Dom | cron.Month | cron.Dow | cron.Descriptor)
	sched, err := parser.Parse(expr)
	if err != nil {
		return nil, nil, fmt.Errorf("cron_expr 无效: %w", err)
	}
	return sched, loc, nil
}

// resolveTimezone 解析 IANA 时区名；空或 UTC 返回 time.UTC。
func resolveTimezone(tz string) (*time.Location, error) {
	tz = strings.TrimSpace(tz)
	if tz == "" || strings.EqualFold(tz, "UTC") {
		return time.UTC, nil
	}
	loc, err := time.LoadLocation(tz)
	if err != nil {
		return nil, fmt.Errorf("timezone 无效: %s", tz)
	}
	return loc, nil
}

// ResolveNextTriggeredAt 禁用时返回 nil；启用时计算下次触发时间。
func ResolveNextTriggeredAt(spec *ScheduleSpec, from time.Time) (*time.Time, error) {
	if spec == nil || !spec.EnabledValue() {
		return nil, nil
	}
	return ComputeNextTriggeredAt(spec.CronExpr, spec.Timezone, from)
}

// ComputeNextTriggeredAt 计算下一次触发时间（严格大于 from）。
func ComputeNextTriggeredAt(expr, timezone string, from time.Time) (*time.Time, error) {
	sched, loc, err := ParseCronSchedule(expr, timezone)
	if err != nil {
		return nil, err
	}
	base := from.In(loc)
	next := sched.Next(base)
	if next.IsZero() {
		return nil, fmt.Errorf("无法计算下次触发时间")
	}
	utc := next.UTC()
	return &utc, nil
}
