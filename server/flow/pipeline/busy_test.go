package pipeline

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/infraboard/mcube/v2/exception"
)

func TestAnnotateBusyConflict(t *testing.T) {
	plain := fmt.Errorf("boom")
	if got := AnnotateBusyConflict(plain); got != plain {
		t.Fatalf("non-conflict should pass through")
	}

	busy := exception.NewConflict("该模板已有未结束的运行 x，请等待结束或先取消")
	got := AnnotateBusyConflict(busy)
	if !exception.IsConflictError(got) {
		t.Fatalf("want still conflict, got %v", got)
	}
	if !strings.Contains(got.Error(), "流水线未启动：该模板已有未结束的运行 x") {
		t.Fatalf("got %q", got.Error())
	}
	if strings.Count(got.Error(), busyNotStartedPrefix) != 1 {
		t.Fatalf("prefix duplicated: %q", got.Error())
	}

	again := AnnotateBusyConflict(got)
	if strings.Count(again.Error(), busyNotStartedPrefix) != 1 {
		t.Fatalf("should be idempotent: %q", again.Error())
	}
}

func TestNewAdmissionQueueFull(t *testing.T) {
	err := NewAdmissionQueueFull("%s: full", CodeAdmissionQueueFull)
	if !IsAdmissionQueueFullError(err) {
		t.Fatalf("want queue full, got %v", err)
	}
	var api *exception.ApiException
	if !exception.IsConflictError(err) {
		t.Fatalf("underlying still conflict code")
	}
	if errors.As(err, &api) && api.GetHttpCode() != 429 {
		t.Fatalf("want http 429, got %d", api.GetHttpCode())
	}
	ann := AnnotateBusyConflict(err)
	if !IsAdmissionQueueFullError(ann) {
		t.Fatalf("annotate must keep 429, got %v", ann)
	}
}

