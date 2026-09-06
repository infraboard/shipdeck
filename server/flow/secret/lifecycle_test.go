package secret

import (
	"strings"
	"testing"
	"time"
)

func TestEffectiveExpiresAtAndState(t *testing.T) {
	now := time.Date(2026, 9, 5, 12, 0, 0, 0, time.UTC)
	exp := now.AddDate(0, 0, 5)
	sec := &Secret{
		CreateAt: now.AddDate(0, 0, -10),
		CreateSecretSpec: CreateSecretSpec{
			SecretName: "demo",
			UpdateSecretSpec: UpdateSecretSpec{
				LifecyclePolicy: LifecyclePolicy{
					ExpiresAt: &exp,
					Notify: NotifyPolicy{
						Enabled:          true,
						RemindBeforeDays: []int{30, 14, 7, 1},
					},
				},
				RotationPolicy: RotationPolicy{Mode: ROTATION_MANUAL},
			},
		},
	}
	got := EffectiveExpiresAt(sec)
	if got == nil || !got.Equal(exp.UTC()) {
		t.Fatalf("effective expires: %v", got)
	}
	state, days, _ := ComputeExpiryState(sec, now)
	if state != ExpiryStateRemind || days == nil || *days != 5 {
		t.Fatalf("state=%s days=%v", state, days)
	}
}

func TestExpiryMessageBranches(t *testing.T) {
	exp := time.Now().UTC().AddDate(0, 0, 3)
	sec := &Secret{
		CreateSecretSpec: CreateSecretSpec{
			SecretName: "ak",
			UpdateSecretSpec: UpdateSecretSpec{
				LifecyclePolicy: LifecyclePolicy{
					ExpiresAt: &exp,
				},
				RotationPolicy: RotationPolicy{Mode: ROTATION_MANUAL},
			},
		},
	}
	_, body, hint := BuildExpiryNotifyMessage(sec, ExpiryStateRemind, nil, "", "")
	if hint != ActionHintManualRequired || !strings.Contains(body, "手动轮转") {
		t.Fatalf("manual branch: hint=%s body=%s", hint, body)
	}

	sec.RotationPolicy = RotationPolicy{
		Mode:       ROTATION_AUTOMATIC,
		JobId:      "job-1",
		ScheduleId: "sch-1",
	}
	next := time.Now().UTC().Add(24 * time.Hour)
	_, body, hint = BuildExpiryNotifyMessage(sec, ExpiryStateRemind, &next, "@every 1d", "rotate-job")
	if hint != ActionHintAutoScheduled || !strings.Contains(body, "自动轮转") || !strings.Contains(body, "下次计划执行时间") {
		t.Fatalf("auto branch: hint=%s body=%s", hint, body)
	}
}

func TestValidateLifecycleL4(t *testing.T) {
	lc := &LifecyclePolicy{}
	rot := &RotationPolicy{Mode: ROTATION_MANUAL}
	if err := ValidateLifecycleForLevel(SECURITY_L4, lc, rot); err == nil {
		t.Fatal("L4 without expiry/auto should fail")
	}
	days := 90
	lc.MaxAgeDays = &days
	if err := ValidateLifecycleForLevel(SECURITY_L4, lc, rot); err != nil {
		t.Fatalf("L4 with max_age should pass: %v", err)
	}
}

func TestUpcomingLeadWindow(t *testing.T) {
	now := time.Date(2026, 9, 5, 12, 0, 0, 0, time.UTC)
	next := now.Add(6 * time.Hour)
	if !InUpcomingLeadWindow(now, &next, 24) {
		t.Fatal("should be in lead window")
	}
	far := now.Add(48 * time.Hour)
	if InUpcomingLeadWindow(now, &far, 24) {
		t.Fatal("should be outside lead window")
	}
	past := now.Add(-time.Hour)
	if InUpcomingLeadWindow(now, &past, 24) {
		t.Fatal("past next_run should be outside")
	}
}

func TestUpcomingAndPendingMessages(t *testing.T) {
	next := time.Now().UTC().Add(2 * time.Hour)
	sec := &Secret{
		CreateSecretSpec: CreateSecretSpec{
			SecretName: "ak",
			UpdateSecretSpec: UpdateSecretSpec{
				RotationPolicy: RotationPolicy{
					Mode:       ROTATION_AUTOMATIC,
					JobId:      "job-1",
					ScheduleId: "sch-1",
				},
			},
		},
	}
	title, body, hint := BuildRotationUpcomingMessage(sec, &next, "@every 1d", "job-1")
	if hint != ActionHintAutoScheduled || !strings.Contains(body, "自动轮转") || title == "" {
		t.Fatalf("upcoming: %s %s %s", title, body, hint)
	}
	title, body = BuildPendingStaleMessage(sec, 10)
	if !strings.Contains(title, "待补值") || !strings.Contains(body, "10") {
		t.Fatalf("pending: %s %s", title, body)
	}
}

func TestNotifyPreviewAndRefMessage(t *testing.T) {
	exp := time.Now().UTC().AddDate(0, 0, 5)
	sec := &Secret{
		CreateSecretSpec: CreateSecretSpec{
			SecretName: "demo",
			UpdateSecretSpec: UpdateSecretSpec{
				OwnerUser: "alice",
				LifecyclePolicy: LifecyclePolicy{
					ExpiresAt: &exp,
					Notify: NotifyPolicy{
						Enabled:            true,
						RemindBeforeDays:   []int{30, 7},
						NotifyRefConsumers: true,
					},
				},
				RotationPolicy: RotationPolicy{Mode: ROTATION_MANUAL},
			},
		},
	}
	sec.SecretStatus.Status = STATUS_ACTIVE
	prev := BuildNotifyPreview(sec, time.Now().UTC(), nil, "", "")
	if prev == nil || prev.EventType != NotifyEventExpiryRemind || !strings.Contains(prev.Body, "手动") {
		t.Fatalf("preview: %+v", prev)
	}
	if !strings.Contains(prev.Note, "通知引用方") {
		t.Fatalf("preview note should mention ref consumers: %s", prev.Note)
	}
	consumer := &Secret{CreateSecretSpec: CreateSecretSpec{SecretName: "ptr"}}
	title, body := BuildRefTargetNotifyMessage(consumer, sec, ExpiryStateRemind)
	if !strings.Contains(title, "即将到期") || !strings.Contains(body, "ptr") {
		t.Fatalf("ref msg: %s %s", title, body)
	}
	title, body = BuildEscalationMessage(sec, 6, 3)
	if !strings.Contains(title, "升级") || !strings.Contains(body, "6") {
		t.Fatalf("escalate: %s %s", title, body)
	}
}
