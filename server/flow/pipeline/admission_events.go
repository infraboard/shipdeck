package pipeline

import (
	"context"
	"strings"

	"github.com/infraboard/shipdeck/server/flow/event"

	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/ioc/config/log"
)

// 准入生命周期事件类型（一等公民审计）。
const (
	AdmissionEventEnqueue         = "pipeline_admission.enqueue"
	AdmissionEventAcquire         = "pipeline_admission.acquire"
	AdmissionEventWaitTimeout     = "pipeline_admission.wait_timeout"
	AdmissionEventCoalesced       = "pipeline_admission.coalesced"
	AdmissionEventReplaced        = "pipeline_admission.replaced"
	AdmissionEventQueueFull       = "pipeline_admission.queue_full"
	AdmissionEventEmptyDAG        = "pipeline_admission.empty_dag"
	AdmissionEventReplaceDegraded = "pipeline_admission.replace_degraded"
)

// RecordAdmissionLifecycle 记录准入闸审计事件（失败不影响主路径；无 event 服务时静默跳过）。
func RecordAdmissionLifecycle(ctx context.Context, typ string, p *PipelineTask, message string) {
	if p == nil || strings.TrimSpace(typ) == "" {
		return
	}
	raw := ioc.Controller().Get(event.APP_NAME)
	svc, ok := raw.(event.Service)
	if !ok || svc == nil {
		return
	}
	msg := strings.TrimSpace(message)
	if msg == "" {
		msg = typ
	}
	ns := strings.TrimSpace(p.Namespace)
	spec := event.NewEventSpec().
		SetNamespace(ns).
		SetType(typ).
		SetResourceKind(event.ResourceKindPipelineTask).
		SetResourceName(strings.TrimSpace(p.Id)).
		SetMessage(msg).
		SetLabel(event.LabelPipelineTaskID, p.Id)
	if key := strings.TrimSpace(p.AdmissionKey); key != "" {
		spec.SetLabel("admission_key", key)
	}
	if st := strings.TrimSpace(string(p.AdmissionState)); st != "" {
		spec.SetLabel("admission_state", st)
	}
	if _, err := svc.AddEventSync(ctx, spec); err != nil {
		log.Sub("pipeline_admission").Warn().Err(err).
			Str("type", typ).
			Str("pipeline_task_id", p.Id).
			Msg("record admission event failed")
	}
}
