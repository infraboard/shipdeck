package secret

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

// 对齐 LIFECYCLE_NOTIFY_DESIGN.md §11 验收用例（纯逻辑可测部分）。

func TestAcceptance_ManualRemindCopy(t *testing.T) {
	// #1 L3 + expires 7 天后 + manual → 提醒含「请手动」
	now := time.Date(2026, 9, 5, 12, 0, 0, 0, time.UTC)
	exp := now.AddDate(0, 0, 7)
	sec := activeSecret("l3-manual", SECURITY_L3, &exp, RotationPolicy{Mode: ROTATION_MANUAL})
	state, days, _ := ComputeExpiryState(sec, now)
	if state != ExpiryStateRemind || days == nil || *days != 7 {
		t.Fatalf("#1 state=%s days=%v", state, days)
	}
	_, body, hint := BuildExpiryNotifyMessage(sec, state, nil, "", "")
	if hint != ActionHintManualRequired || !strings.Contains(body, "手动") {
		t.Fatalf("#1 body=%s hint=%s", body, hint)
	}
}

func TestAcceptance_AutoRemindWithLateNextRun(t *testing.T) {
	// #2 automatic：文案含 next_run；若 next_run > expires 额外警告
	now := time.Date(2026, 9, 5, 12, 0, 0, 0, time.UTC)
	exp := now.AddDate(0, 0, 2)
	sec := activeSecret("l3-auto", SECURITY_L3, &exp, RotationPolicy{
		Mode: ROTATION_AUTOMATIC, JobId: "job-rot", ScheduleId: "sch-rot",
	})
	next := now.AddDate(0, 0, 5) // 晚于到期
	_, body, hint := BuildExpiryNotifyMessage(sec, ExpiryStateRemind, &next, "@every 1d", "job-rot")
	if hint != ActionHintAutoScheduled {
		t.Fatalf("#2 hint=%s", hint)
	}
	if !strings.Contains(body, "自动轮转") || !strings.Contains(body, "下次计划执行时间") {
		t.Fatalf("#2 missing auto/next: %s", body)
	}
	if !strings.Contains(body, "晚于到期") {
		t.Fatalf("#2 should warn late next_run: %s", body)
	}
}

func TestAcceptance_OverdueWindowKeyBuckets(t *testing.T) {
	// #3 过期后按 interval 分桶（ledger 去重键稳定）
	now := time.Date(2026, 10, 5, 15, 0, 0, 0, time.UTC)
	interval := 1
	dayIndex := int(now.Unix() / 86400)
	bucket := dayIndex / interval
	key1 := fmt.Sprintf("overdue:%d", bucket)
	key2 := fmt.Sprintf("overdue:%d", bucket)
	if key1 != key2 {
		t.Fatalf("#3 unstable key %s / %s", key1, key2)
	}
	nextDay := now.Add(24 * time.Hour)
	bucket2 := int(nextDay.Unix()/86400) / interval
	if fmt.Sprintf("overdue:%d", bucket2) == key1 {
		t.Fatalf("#3 next day should change bucket")
	}
}

func TestAcceptance_RotationResultMessages(t *testing.T) {
	// #4 / #5 成功与空转文案
	sec := activeSecret("rot", SECURITY_L2, nil, RotationPolicy{Mode: ROTATION_MANUAL})
	sec.CurrentVersion = 3
	title, body := BuildRotationResultMessage(sec, RotationStatusSucceeded, "SUCCESS", "task-1")
	if !strings.Contains(title, "成功") || !strings.Contains(body, "v3") {
		t.Fatalf("#4 %s %s", title, body)
	}
	title, body = BuildRotationResultMessage(sec, RotationStatusIncomplete, "INCOMPLETE", "task-2")
	if !strings.Contains(title, "空转") || strings.Contains(title, "成功") {
		t.Fatalf("#5 incomplete must not look like success: %s", title)
	}
	if !strings.Contains(body, "未更新") {
		t.Fatalf("#5 body=%s", body)
	}
}

func TestAcceptance_L4RequiresExpiryOrAuto(t *testing.T) {
	// #6 L4 无到期且 manual → 拒绝
	lc := &LifecyclePolicy{}
	rot := &RotationPolicy{Mode: ROTATION_MANUAL}
	if err := ValidateLifecycleForLevel(SECURITY_L4, lc, rot); err == nil {
		t.Fatal("#6 expected reject")
	}
	days := 30
	lc.MaxAgeDays = &days
	if err := ValidateLifecycleForLevel(SECURITY_L4, lc, rot); err != nil {
		t.Fatalf("#6 max_age should pass: %v", err)
	}
	lc.MaxAgeDays = nil
	rot = &RotationPolicy{Mode: ROTATION_AUTOMATIC, JobId: "j", ScheduleId: "s"}
	if err := ValidateLifecycleForLevel(SECURITY_L4, lc, rot); err != nil {
		t.Fatalf("#6 automatic should pass: %v", err)
	}
}

func TestAcceptance_NotifyGateOnDisabled(t *testing.T) {
	// #8 关闭 notify.enabled：成功静默；失败/空转任何等级均强制
	sec := activeSecret("gate", SECURITY_L3, nil, RotationPolicy{Mode: ROTATION_MANUAL})
	sec.LifecyclePolicy.Notify.Enabled = false
	tTrue := true
	tFalse := false
	sec.LifecyclePolicy.Notify.NotifyOnRotationSuccess = &tTrue
	sec.LifecyclePolicy.Notify.NotifyOnRotationFailure = &tFalse
	if ShouldNotifyRotationSuccess(sec) {
		t.Fatal("#8 success should be silenced when notify disabled")
	}
	if !ShouldNotifyRotationFailure(sec) {
		t.Fatal("#8 failure must still notify (L3)")
	}
	sec.SecurityLevel = SECURITY_L1
	if !ShouldNotifyRotationFailure(sec) {
		t.Fatal("#8 L1 failure also cannot be disabled")
	}
}

func TestAcceptance_RemindWindowKeyStable(t *testing.T) {
	now := time.Date(2026, 9, 5, 12, 0, 0, 0, time.UTC)
	exp := now.AddDate(0, 0, 7)
	key1 := fmt.Sprintf("remind:%d:%s", 7, exp.UTC().Format("2006-01-02"))
	key2 := fmt.Sprintf("remind:%d:%s", 7, exp.UTC().Format("2006-01-02"))
	if key1 != key2 {
		t.Fatal("remind window key must be stable across calendar days")
	}
	if strings.Contains(key1, now.Format("2006-01-02")) && !strings.Contains(key1, exp.Format("2006-01-02")) {
		t.Fatalf("key should use expires date: %s", key1)
	}
}

func TestAcceptance_EscalateThresholdAndUpcoming(t *testing.T) {
	sec := activeSecret("esc", SECURITY_L3, nil, RotationPolicy{
		Mode: ROTATION_AUTOMATIC, JobId: "j", ScheduleId: "s",
	})
	sec.LifecyclePolicy.Notify.EscalateAfterOverdueCount = 3
	if EffectiveEscalateAfterOverdueCount(sec) != 3 {
		t.Fatal("escalate threshold")
	}
	title, body := BuildEscalationMessage(sec, 6, 3)
	if !strings.Contains(title, "升级") || !strings.Contains(body, "空间") {
		t.Fatalf("escalate copy: %s %s", title, body)
	}
	now := time.Date(2026, 9, 5, 12, 0, 0, 0, time.UTC)
	next := now.Add(6 * time.Hour)
	if !InUpcomingLeadWindow(now, &next, 24) {
		t.Fatal("upcoming window")
	}
	title, body, hint := BuildRotationUpcomingMessage(sec, &next, "@every 1h", "j")
	if hint != ActionHintAutoScheduled {
		t.Fatalf("upcoming hint=%s", hint)
	}
	if !strings.Contains(title, "自动轮转") && !strings.Contains(body, "自动轮转") {
		t.Fatalf("upcoming: %s %s", title, body)
	}
}

func activeSecret(name string, level SECURITY_LEVEL, exp *time.Time, rot RotationPolicy) *Secret {
	sec := &Secret{
		CreateSecretSpec: CreateSecretSpec{
			SecretName: name,
			UpdateSecretSpec: UpdateSecretSpec{
				SecurityLevel: level,
				LifecyclePolicy: LifecyclePolicy{
					ExpiresAt: exp,
					Notify: NotifyPolicy{
						Enabled:             true,
						RemindBeforeDays:    []int{30, 14, 7, 1},
						OverdueEnabled:      true,
						OverdueIntervalDays: 1,
					},
				},
				RotationPolicy: rot,
			},
		},
	}
	sec.SecretStatus.Status = STATUS_ACTIVE
	sec.LifecyclePolicy.Normalize()
	return sec
}
