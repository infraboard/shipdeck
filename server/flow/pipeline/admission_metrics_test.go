package pipeline_test

import (
	"testing"

	"github.com/infraboard/shipdeck/server/flow/pipeline"
)

func TestAdmissionMetrics_Observe(t *testing.T) {
	pipeline.ObserveAdmissionReject(pipeline.AdmissionRejectBusy)
	pipeline.ObserveAdmissionEnqueue()
	pipeline.ObserveAdmissionAcquire(0)
	snap := pipeline.SnapshotAdmissionMetrics()
	if snap.RejectBusy < 1 {
		t.Fatalf("reject_busy=%d", snap.RejectBusy)
	}
	if snap.EnqueueTotal < 1 {
		t.Fatalf("enqueue=%d", snap.EnqueueTotal)
	}
	if snap.AcquireTotal < 1 {
		t.Fatalf("acquire=%d", snap.AcquireTotal)
	}
}
