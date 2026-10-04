package apprelease

import (
	"context"
	"strings"

	"github.com/infraboard/shipdeck/server/flow/event"

	"github.com/infraboard/mcube/v2/tools/diff"
)

// 事件类型（P2 收口最小集）
const (
	EventTypeCreated            = "application_release.created"
	EventTypeStarted            = "application_release.started"
	EventTypeExecutionOpened    = "application_release.execution_opened"
	EventTypeAdmissionPassed    = "application_release.admission_passed"
	EventTypeAdmissionFailed    = "application_release.admission_failed"
	EventTypeStageAdvanced      = "application_release.stage_advanced"
	EventTypeStageRetreated     = "application_release.stage_retreated"
	EventTypeClosed             = "application_release.closed"
	EventTypePromoteRequested   = "application_release.promote_requested"
	EventTypePreReleaseInited   = "application_release.pre_release_inited"
	EventTypeReleaseSlotsInited = "application_release.release_slots_inited"
)

const ResourceKindApplicationRelease = event.ResourceKindApplicationRelease

func RecordReleaseEvent(ctx context.Context, rel *ApplicationRelease, typ, message, operator string, extra map[string]string) {
	if rel == nil {
		return
	}
	spec := event.NewEventSpec().
		SetNamespace(rel.Namespace).
		SetOperator(strings.TrimSpace(operator)).
		SetType(typ).
		SetLevel(diff.LevelInfo).
		SetMessage(message).
		SetResourceKind(event.ResourceKindApplicationRelease).
		SetResourceName(firstNonEmptyLabel(rel.Name, rel.Id)).
		SetLabel("application_release_id", rel.Id).
		SetLabel("application_id", rel.ApplicationId).
		SetLabel("status", string(rel.Status))
	if rel.CurrentStageKey != "" {
		spec.SetLabel("current_stage_key", rel.CurrentStageKey)
	}
	for k, v := range extra {
		if strings.TrimSpace(k) != "" && strings.TrimSpace(v) != "" {
			spec.SetLabel(k, v)
		}
	}
	event.Record(ctx, spec)
	NotifyReleaseWebhookAsync(rel, typ, message, operator, extra)
}

func firstNonEmptyLabel(values ...string) string {
	for _, v := range values {
		if s := strings.TrimSpace(v); s != "" {
			return s
		}
	}
	return ""
}
