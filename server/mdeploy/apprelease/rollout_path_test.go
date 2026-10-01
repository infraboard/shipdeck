package apprelease_test

import (
	"strings"
	"testing"

	"github.com/infraboard/shipdeck/server/mdeploy/apprelease"
)

func TestAssertOneRolloutPath(t *testing.T) {
	separate := &apprelease.ReleaseStage{
		Bindings: []apprelease.ServiceBinding{{ServiceId: "a", SessionId: "s1"}},
	}
	if err := apprelease.AssertOneRolloutPath(separate, false); err != nil {
		t.Fatalf("another separate service should be allowed: %v", err)
	}
	if err := apprelease.AssertOneRolloutPath(separate, true); err == nil || !strings.Contains(err.Error(), "不能再开全链路") {
		t.Fatalf("full link after separate sessions: %v", err)
	}

	program := &apprelease.ReleaseStage{
		ExecutionRef: &apprelease.ExecutionRef{ReleaseProgramId: "prog-1"},
	}
	if err := apprelease.AssertOneRolloutPath(program, true); err != nil {
		t.Fatalf("reopening full link is not blocked here: %v", err)
	}
	if err := apprelease.AssertOneRolloutPath(program, false); err == nil || !strings.Contains(err.Error(), "不能再单独去发布") {
		t.Fatalf("single open after full link: %v", err)
	}

	phased := &apprelease.ReleaseStage{
		RequiredPhases: []string{"pre", "gray", "formal"},
		Bindings:       []apprelease.ServiceBinding{{ServiceId: "a", SessionId: "s1"}},
	}
	if err := apprelease.AssertOneRolloutPath(phased, true); err != nil {
		t.Fatalf("formal wave may adopt existing sessions: %v", err)
	}
}
