package task

import (
	"testing"
	"time"
)

func TestMarkCapacityWaitFIFO(t *testing.T) {
	st := NewTaskStatus()
	queuedAt := time.UnixMilli(1000)
	deadline := time.UnixMilli(2000)
	st.MarkCapacityWait(WaitReasonOccupancy, deadline, queuedAt)
	if st.Status != STATUS_QUEUED || st.WaitReason != WaitReasonOccupancy {
		t.Fatalf("status=%s reason=%s", st.Status, st.WaitReason)
	}
	if st.WaitQueuedAt == nil || !st.WaitQueuedAt.Equal(queuedAt) {
		t.Fatal("queued_at")
	}
	st.MarkCapacityWait(WaitReasonOccupancy, deadline.Add(time.Hour), time.UnixMilli(9999))
	if !st.WaitQueuedAt.Equal(queuedAt) {
		t.Fatal("queued_at must stick for FIFO")
	}
	st.ClearCapacityWait()
	if st.HasCapacityWait() || st.WaitReason != "" {
		t.Fatal("cleared")
	}
}
