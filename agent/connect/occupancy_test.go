package connect

import (
	"errors"
	"testing"

	"github.com/infraboard/shipdeck/server/flow/agent"
)

func TestEffectiveMaxRunning(t *testing.T) {
	if effectiveMaxRunning(nil) != 1 {
		t.Fatal("nil hint defaults to 1")
	}
	z := 0
	if effectiveMaxRunning(&z) != 0 {
		t.Fatal("0 means unlimited")
	}
	n := 3
	if effectiveMaxRunning(&n) != 3 {
		t.Fatal("explicit max")
	}
}

func TestShouldRejectOccupancy(t *testing.T) {
	if shouldRejectOccupancy(1, 1) {
		t.Fatal("first slot after add should accept")
	}
	if !shouldRejectOccupancy(2, 1) {
		t.Fatal("over max after add should reject")
	}
	if shouldRejectOccupancy(5, 0) {
		t.Fatal("max 0 is unlimited")
	}
}

func TestRejectNewTaskRunDraining(t *testing.T) {
	err := rejectNewTaskRun(true, 0, 1)
	if agent.CodeOf(err) != agent.CodeAgentDraining {
		t.Fatalf("got %v", err)
	}
	if err := rejectNewTaskRun(false, 0, 1); err != nil {
		t.Fatal(err)
	}
	if err := rejectNewTaskRun(false, 2, 1); agent.CodeOf(err) != agent.CodeAgentOccupancyReject {
		t.Fatalf("got %v", err)
	}
}

func TestClaimExecutingBlocksDuplicate(t *testing.T) {
	c := &Client{}
	if err := c.claimExecuting("t1", "docker_runner"); err != nil {
		t.Fatal(err)
	}
	if err := c.claimExecuting("t1", "docker_runner"); !errors.Is(err, errTaskAlreadyExecuting) {
		t.Fatalf("got %v", err)
	}
	if c.executingCount() != 1 {
		t.Fatalf("count=%d", c.executingCount())
	}
	c.releaseExecuting("t1")
	if c.executingCount() != 0 {
		t.Fatal("release should clear")
	}
}

func TestDumpTaskIDsFromExecuting(t *testing.T) {
	c := &Client{}
	if err := c.claimExecuting("t-keep", "docker_runner"); err != nil {
		t.Fatal(err)
	}
	ids := c.dumpTaskIDs()
	found := false
	for _, id := range ids {
		if id == "t-keep" {
			found = true
		}
	}
	if !found {
		t.Fatalf("Dump 必须含正在执行的 task_id, got %v", ids)
	}
}
