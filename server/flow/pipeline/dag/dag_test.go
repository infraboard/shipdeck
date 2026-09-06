package dag

import (
	"slices"
	"strings"
	"testing"
)

func mustDAG(t *testing.T, nodes ...*DAGNode) *DAG {
	t.Helper()
	d := NewDAG().WithEvaluator(NewWhenEvaluator())
	for _, n := range nodes {
		if err := d.AddNode(n); err != nil {
			t.Fatalf("AddNode: %v", err)
		}
	}
	if err := d.BuildEdges(); err != nil {
		t.Fatalf("BuildEdges: %v", err)
	}
	return d
}

func TestDetectCycle(t *testing.T) {
	d := NewDAG()
	_ = d.AddNode(
		&DAGNode{Name: "a", Dependencies: []string{"b"}},
		&DAGNode{Name: "b", Dependencies: []string{"a"}},
	)
	if err := d.BuildEdges(); err == nil {
		t.Fatal("expected cycle error")
	}
}

func TestTopologicalSort_Linear(t *testing.T) {
	d := mustDAG(t,
		&DAGNode{Name: "build"},
		&DAGNode{Name: "test", Dependencies: []string{"build"}},
		&DAGNode{Name: "deploy", Dependencies: []string{"test"}},
	)
	ordered, err := d.TopologicalSort()
	if err != nil {
		t.Fatal(err)
	}
	names := make([]string, len(ordered))
	for i, n := range ordered {
		names[i] = n.NodeName()
	}
	want := []string{"build", "test", "deploy"}
	for i := range want {
		if names[i] != want[i] {
			t.Fatalf("order=%v want=%v", names, want)
		}
	}
}

func TestGetNextRunnableTasks_BasicAndSkipFailedBranch(t *testing.T) {
	d := mustDAG(t,
		&DAGNode{Name: "a"},
		&DAGNode{Name: "b", Dependencies: []string{"a"}},
		&DAGNode{Name: "c", Dependencies: []string{"a"}, WhenCondition: "on_failure"},
		&DAGNode{Name: "d", Dependencies: []string{"b"}},
	)

	runnable := d.GetNextRunnableTasks(nil)
	if len(runnable) != 1 || runnable[0].NodeName() != "a" {
		t.Fatalf("first wave=%v", nodeNames(runnable))
	}

	_ = d.UpdateNodeStatus("a", NodeStatusFailed)
	runnable = d.GetNextRunnableTasks(&EvalContext{})
	if mustStatus(t, d, "b") != NodeStatusSkipped {
		t.Fatalf("b should be skipped, got %s", mustStatus(t, d, "b"))
	}
	names := nodeNames(runnable)
	if !slices.Contains(names, "c") {
		t.Fatalf("c on_failure should run, got %v", names)
	}
	// b 被 skip 后视作成功，d 可能同波次变为可跑
}

func TestGetNextRunnableTasks_SiblingDepsIsolation(t *testing.T) {
	// 共享 EvalContext 时，兄弟分支失败不应污染另一分支的 on_success
	d := mustDAG(t,
		&DAGNode{Name: "root"},
		&DAGNode{Name: "ok", Dependencies: []string{"root"}},
		&DAGNode{Name: "fail", Dependencies: []string{"root"}},
		&DAGNode{Name: "after_ok", Dependencies: []string{"ok"}, WhenCondition: "on_success"},
	)
	_ = d.UpdateNodeStatus("root", NodeStatusSuccess)
	_ = d.UpdateNodeStatus("ok", NodeStatusSuccess)
	_ = d.UpdateNodeStatus("fail", NodeStatusFailed)

	ctx := &EvalContext{
		Params: map[string]any{},
		Deps: map[string]*DepNodeInfo{
			"fail": {Status: NodeStatusFailed}, // 残留兄弟依赖
		},
	}
	runnable := d.GetNextRunnableTasks(ctx)
	if len(runnable) != 1 || runnable[0].NodeName() != "after_ok" {
		t.Fatalf("after_ok should run, got %v", nodeNames(runnable))
	}
}

func TestGetNextRunnableTasks_WhenParams(t *testing.T) {
	d := mustDAG(t,
		&DAGNode{Name: "deploy", WhenCondition: "params.env == 'prod'"},
	)
	if got := d.GetNextRunnableTasks(&EvalContext{Params: map[string]any{"env": "dev"}}); len(got) != 0 {
		t.Fatalf("should skip, got %v", nodeNames(got))
	}
	if mustStatus(t, d, "deploy") != NodeStatusSkipped {
		t.Fatalf("status=%s", mustStatus(t, d, "deploy"))
	}

	d.ResetAllStatus()
	if got := d.GetNextRunnableTasks(&EvalContext{Params: map[string]any{"env": "prod"}}); len(got) != 1 {
		t.Fatalf("should run, got %v", nodeNames(got))
	}
}

func TestGetNextRunnableTasks_Disabled(t *testing.T) {
	d := mustDAG(t, &DAGNode{Name: "x", Disabled: true})
	if got := d.GetNextRunnableTasks(nil); len(got) != 0 {
		t.Fatalf("disabled should not run: %v", nodeNames(got))
	}
	if mustStatus(t, d, "x") != NodeStatusSkipped {
		t.Fatalf("status=%s", mustStatus(t, d, "x"))
	}
}

func TestSaveLoad_PreservesWhenAndDisabled(t *testing.T) {
	d := mustDAG(t,
		&DAGNode{Name: "a", WhenCondition: "params.env == 'prod'", Disabled: true, Status: NodeStatusSuccess},
		&DAGNode{Name: "b", Dependencies: []string{"a"}},
	)
	raw, err := d.Save()
	if err != nil {
		t.Fatal(err)
	}
	loaded, err := LoadFromJSON(raw)
	if err != nil {
		t.Fatal(err)
	}
	a := loaded.GetNode("a").(*DAGNode)
	if a.WhenCondition != "params.env == 'prod'" {
		t.Fatalf("when=%q", a.WhenCondition)
	}
	if !a.Disabled || a.Status != NodeStatusSuccess {
		t.Fatalf("disabled=%v status=%s", a.Disabled, a.Status)
	}
	if len(loaded.GetNode("b").DependsNodes()) != 1 {
		t.Fatal("deps lost")
	}
}

func TestDAGStatus(t *testing.T) {
	d := mustDAG(t,
		&DAGNode{Name: "a"},
		&DAGNode{Name: "b", Dependencies: []string{"a"}},
	)
	if d.GetDAGStatus() != DAGStatusNotStarted {
		t.Fatalf("status=%s", d.GetDAGStatus())
	}
	_ = d.UpdateNodeStatus("a", NodeStatusRunning)
	if d.GetDAGStatus() != DAGStatusRunning {
		t.Fatalf("status=%s", d.GetDAGStatus())
	}
	_ = d.UpdateNodeStatus("a", NodeStatusSuccess)
	_ = d.UpdateNodeStatus("b", NodeStatusSuccess)
	if !d.IsSuccess() || d.GetDAGStatus() != DAGStatusSuccess {
		t.Fatalf("want success, got %s", d.GetDAGStatus())
	}
}

func TestValidateDependencies_Strict(t *testing.T) {
	d := NewDAG().WithStrict(true)
	_ = d.AddNode(&DAGNode{Name: "a", Dependencies: []string{"missing"}})
	_ = d.BuildEdges()
	if _, err := d.TopologicalSort(); err == nil {
		t.Fatal("expected undefined dependency error")
	}
}

func TestAddNode_RejectEmptyAndDup(t *testing.T) {
	d := NewDAG()
	if err := d.AddNode(&DAGNode{Name: ""}); err == nil {
		t.Fatal("empty name")
	}
	_ = d.AddNode(&DAGNode{Name: "a"})
	if err := d.AddNode(&DAGNode{Name: "a"}); err == nil {
		t.Fatal("dup")
	}
	if err := d.AddNode(nil); err == nil {
		t.Fatal("nil")
	}
}

func nodeNames(nodes []DAGNoder) []string {
	out := make([]string, len(nodes))
	for i, n := range nodes {
		out[i] = n.NodeName()
	}
	return out
}

func mustStatus(t *testing.T, d *DAG, name string) NodeStatus {
	t.Helper()
	st, err := d.GetNodeStatus(name)
	if err != nil {
		t.Fatal(err)
	}
	return st
}

func TestPrintGraph_ContainsStages(t *testing.T) {
	d := mustDAG(t,
		&DAGNode{Name: "a"},
		&DAGNode{Name: "b", Dependencies: []string{"a"}},
	)
	out := d.PrintGraph()
	if !strings.Contains(out, "Stage 1") || !strings.Contains(out, "Stage 2") {
		t.Fatalf("print=%s", out)
	}
}
