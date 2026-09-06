package crontab

import (
	"fmt"
	"strings"
	"time"
)

// OVERLAP_POLICY 重叠策略。
type OVERLAP_POLICY string

const (
	OVERLAP_ALLOW  OVERLAP_POLICY = "allow"
	OVERLAP_FORBID OVERLAP_POLICY = "forbid"
)

func NormalizeOverlapPolicy(v OVERLAP_POLICY) OVERLAP_POLICY {
	s := OVERLAP_POLICY(strings.ToLower(strings.TrimSpace(string(v))))
	switch s {
	case "", OVERLAP_FORBID:
		return OVERLAP_FORBID
	case OVERLAP_ALLOW:
		return OVERLAP_ALLOW
	default:
		return s
	}
}

func (p OVERLAP_POLICY) Validate() error {
	switch NormalizeOverlapPolicy(p) {
	case OVERLAP_ALLOW, OVERLAP_FORBID:
		return nil
	default:
		return fmt.Errorf("overlap_policy 无效: %s", p)
	}
}

// MISFIRE_POLICY 漏跑策略。
type MISFIRE_POLICY string

const (
	MISFIRE_SKIP      MISFIRE_POLICY = "skip"
	MISFIRE_FIRE_ONCE MISFIRE_POLICY = "fire_once"
	MISFIRE_FIRE_ALL  MISFIRE_POLICY = "fire_all"
)

func NormalizeMisfirePolicy(v MISFIRE_POLICY) MISFIRE_POLICY {
	s := MISFIRE_POLICY(strings.ToLower(strings.TrimSpace(string(v))))
	switch s {
	case "", MISFIRE_SKIP:
		return MISFIRE_SKIP
	case MISFIRE_FIRE_ONCE, MISFIRE_FIRE_ALL:
		return s
	default:
		return s
	}
}

func (p MISFIRE_POLICY) Validate() error {
	switch NormalizeMisfirePolicy(p) {
	case MISFIRE_SKIP, MISFIRE_FIRE_ONCE, MISFIRE_FIRE_ALL:
		return nil
	default:
		return fmt.Errorf("misfire_policy 无效: %s", p)
	}
}

// HISTORY_FAILED_PRIORITY 失败记录清理优先级。
type HISTORY_FAILED_PRIORITY string

const (
	HISTORY_FAILED_PREFER_PURGE HISTORY_FAILED_PRIORITY = "prefer_purge"
	HISTORY_FAILED_PROTECT      HISTORY_FAILED_PRIORITY = "protect"
)

func NormalizeHistoryFailedPriority(v HISTORY_FAILED_PRIORITY) HISTORY_FAILED_PRIORITY {
	s := HISTORY_FAILED_PRIORITY(strings.ToLower(strings.TrimSpace(string(v))))
	switch s {
	case "", HISTORY_FAILED_PREFER_PURGE:
		return HISTORY_FAILED_PREFER_PURGE
	case HISTORY_FAILED_PROTECT:
		return s
	default:
		return s
	}
}

func (p HISTORY_FAILED_PRIORITY) Validate() error {
	switch NormalizeHistoryFailedPriority(p) {
	case HISTORY_FAILED_PREFER_PURGE, HISTORY_FAILED_PROTECT:
		return nil
	default:
		return fmt.Errorf("history_failed_priority 无效: %s", p)
	}
}

// DefaultMaxCatchUp fire_all 默认补跑上限。
const DefaultMaxCatchUp = 5

// HistoryDefaults 全局清理默认（可由 IOC 覆盖）。
type HistoryDefaults struct {
	RetentionDays  int
	RetentionMax   int
	KeepFailedMax  int
	FailedPriority HISTORY_FAILED_PRIORITY
}

func DefaultHistoryDefaults() HistoryDefaults {
	return HistoryDefaults{
		RetentionDays:  30,
		RetentionMax:   500,
		KeepFailedMax:  20,
		FailedPriority: HISTORY_FAILED_PREFER_PURGE,
	}
}

// EffectiveHistory 解析 Schedule 字段 0→全局后的生效配置。
type EffectiveHistory struct {
	RetentionDays  int // -1 = 不按时间
	RetentionMax   int // -1 = 不按条数
	KeepFailedMax  int // -1 = 不保护；>=0 为条数
	FailedPriority HISTORY_FAILED_PRIORITY
}

func ResolveEffectiveHistory(spec *ScheduleSpec, global HistoryDefaults) EffectiveHistory {
	if global.RetentionDays == 0 {
		global.RetentionDays = 30
	}
	if global.RetentionMax == 0 {
		global.RetentionMax = 500
	}
	if global.KeepFailedMax == 0 && global.FailedPriority == "" {
		global.KeepFailedMax = 20
	}
	global.FailedPriority = NormalizeHistoryFailedPriority(global.FailedPriority)

	out := EffectiveHistory{
		FailedPriority: global.FailedPriority,
		KeepFailedMax:  global.KeepFailedMax,
	}
	if spec == nil {
		out.RetentionDays = global.RetentionDays
		out.RetentionMax = global.RetentionMax
		return out
	}
	if spec.HistoryRetentionDays == 0 {
		out.RetentionDays = global.RetentionDays
	} else {
		out.RetentionDays = spec.HistoryRetentionDays
	}
	if spec.HistoryRetentionMax == 0 {
		out.RetentionMax = global.RetentionMax
	} else {
		out.RetentionMax = spec.HistoryRetentionMax
	}
	if spec.HistoryKeepFailedMax == 0 {
		out.KeepFailedMax = global.KeepFailedMax
	} else {
		out.KeepFailedMax = spec.HistoryKeepFailedMax
	}
	if spec.HistoryFailedPriority == "" {
		out.FailedPriority = global.FailedPriority
	} else {
		out.FailedPriority = NormalizeHistoryFailedPriority(spec.HistoryFailedPriority)
	}
	return out
}

// NormalizeSchedulePolicies 规范化策略字段默认值。
func NormalizeSchedulePolicies(spec *ScheduleSpec) {
	if spec == nil {
		return
	}
	spec.OverlapPolicy = NormalizeOverlapPolicy(spec.OverlapPolicy)
	spec.MisfirePolicy = NormalizeMisfirePolicy(spec.MisfirePolicy)
	spec.HistoryFailedPriority = NormalizeHistoryFailedPriority(spec.HistoryFailedPriority)
	if spec.MaxCatchUp <= 0 {
		spec.MaxCatchUp = DefaultMaxCatchUp
	}
}

// ValidateSchedulePolicies 校验策略字段。
func ValidateSchedulePolicies(spec *ScheduleSpec) error {
	if spec == nil {
		return nil
	}
	NormalizeSchedulePolicies(spec)
	if err := spec.OverlapPolicy.Validate(); err != nil {
		return err
	}
	if err := spec.MisfirePolicy.Validate(); err != nil {
		return err
	}
	if err := spec.HistoryFailedPriority.Validate(); err != nil {
		return err
	}
	if spec.MaxCatchUp < 1 || spec.MaxCatchUp > 100 {
		return fmt.Errorf("max_catch_up 须在 1～100")
	}
	if spec.HistoryRetentionDays < -1 {
		return fmt.Errorf("history_retention_days 无效")
	}
	if spec.HistoryRetentionMax < -1 {
		return fmt.Errorf("history_retention_max 无效")
	}
	if spec.HistoryKeepFailedMax < -1 {
		return fmt.Errorf("history_keep_failed_max 无效")
	}
	return nil
}

// MisfirePlan tick 抢占后的执行计划。
type MisfirePlan struct {
	FireCount int // 需要投递的次数
	Next      *time.Time
	Truncated bool
}

// ResolveMisfirePlan 根据策略计算补跑次数与新的 next（from=now）。
// planned 为抢占前的 next_triggered_at（应 ≤ now）。
func ResolveMisfirePlan(spec *ScheduleSpec, planned *time.Time, now time.Time) (*MisfirePlan, error) {
	if spec == nil {
		return nil, fmt.Errorf("schedule spec required")
	}
	NormalizeSchedulePolicies(spec)
	now = now.UTC()
	plan := &MisfirePlan{FireCount: 1}

	switch NormalizeMisfirePolicy(spec.MisfirePolicy) {
	case MISFIRE_FIRE_ALL:
		if planned == nil {
			next, err := ResolveNextTriggeredAt(spec, now)
			plan.Next = next
			return plan, err
		}
		sched, loc, err := ParseCronSchedule(spec.CronExpr, spec.Timezone)
		if err != nil {
			return nil, err
		}
		max := spec.MaxCatchUp
		if max <= 0 {
			max = DefaultMaxCatchUp
		}
		cursor := planned.UTC()
		count := 0
		var lastFire time.Time
		for count < max {
			if cursor.After(now) {
				break
			}
			count++
			lastFire = cursor
			nextT := sched.Next(cursor.In(loc))
			if nextT.IsZero() {
				break
			}
			cursor = nextT.UTC()
		}
		if count >= max && !cursor.After(now) {
			plan.Truncated = true
		}
		if count == 0 {
			count = 1
			lastFire = now
		}
		plan.FireCount = count
		next, err := ComputeNextTriggeredAt(spec.CronExpr, spec.Timezone, lastFire)
		plan.Next = next
		return plan, err

	case MISFIRE_FIRE_ONCE, MISFIRE_SKIP:
		fallthrough
	default:
		next, err := ResolveNextTriggeredAt(spec, now)
		plan.Next = next
		plan.FireCount = 1
		return plan, err
	}
}
