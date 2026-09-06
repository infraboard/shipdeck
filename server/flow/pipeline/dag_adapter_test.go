package pipeline

import (
	"testing"

	"github.com/infraboard/shipdeck/server/flow/pipeline/dag"
	"github.com/infraboard/shipdeck/server/flow/task"
)

func TestMapTaskStatusRoundTrip(t *testing.T) {
	cases := []struct {
		task task.STATUS
		node dag.NodeStatus
	}{
		{task.STATUS_PENDDING, dag.NodeStatusPending},
		{task.STATUS_RUNNING, dag.NodeStatusRunning},
		{task.STATUS_SUCCESS, dag.NodeStatusSuccess},
		{task.STATUS_FAILED, dag.NodeStatusFailed},
		{task.STATUS_SKIP, dag.NodeStatusSkipped},
		{task.STATUS_CANCELED, dag.NodeStatusCanceled},
	}
	for _, c := range cases {
		if got := MapTaskStatus(c.task); got != c.node {
			t.Fatalf("MapTaskStatus(%s)=%s want %s", c.task, got, c.node)
		}
	}
	for _, st := range []task.STATUS{task.STATUS_QUEUED, task.STATUS_SCHEDULING, task.STATUS_DISPATCHED} {
		if got := MapTaskStatus(st); got != dag.NodeStatusRunning {
			t.Fatalf("MapTaskStatus(%s)=%s want running", st, got)
		}
	}
	if got := MapDAGNodeStatus(dag.NodeStatusRunning); got != task.STATUS_RUNNING {
		t.Fatalf("MapDAGNodeStatus(running)=%s", got)
	}
}

func TestBuildDAGFromTasks_OrderAndDeps(t *testing.T) {
	tasks := []*task.Task{
		{TaskSpec: task.TaskSpec{Name: "build", DependsTasks: nil}, TaskStatus: task.TaskStatus{Status: task.STATUS_PENDDING}},
		{TaskSpec: task.TaskSpec{Name: "deploy", DependsTasks: []string{"build"}}, TaskStatus: task.TaskStatus{Status: task.STATUS_PENDDING}},
	}
	d, err := BuildDAGFromTasks(tasks, true)
	if err != nil {
		t.Fatal(err)
	}
	next := d.GetNextRunnableTasks(&dag.EvalContext{})
	if len(next) != 1 || next[0].NodeName() != "build" {
		t.Fatalf("want [build], got %#v", nodeNames(next))
	}
	_ = d.UpdateNodeStatus("build", dag.NodeStatusSuccess)
	next = d.GetNextRunnableTasks(&dag.EvalContext{})
	if len(next) != 1 || next[0].NodeName() != "deploy" {
		t.Fatalf("want [deploy], got %#v", nodeNames(next))
	}
}

func TestBuildDAGFromTasks_MissingDepStrict(t *testing.T) {
	tasks := []*task.Task{
		{TaskSpec: task.TaskSpec{Name: "a", DependsTasks: []string{"missing"}}},
	}
	if _, err := BuildDAGFromTasks(tasks, true); err == nil {
		t.Fatal("expected missing dependency error")
	}
}

func TestBuildDAGFromTasks_PrefersNodeNameOverRunnerName(t *testing.T) {
	tasks := []*task.Task{
		{
			TaskSpec: task.TaskSpec{
				Name:         "docker_runner",
				NodeName:     "build",
				DependsTasks: nil,
			},
			TaskStatus: task.TaskStatus{Status: task.STATUS_SUCCESS},
		},
		{
			TaskSpec: task.TaskSpec{
				Name:         "k8s_runner",
				NodeName:     "deploy",
				DependsTasks: []string{"build"},
			},
			TaskStatus: task.TaskStatus{Status: task.STATUS_FAILED},
		},
	}
	d, err := BuildDAGFromTasks(tasks, true)
	if err != nil {
		t.Fatal(err)
	}
	if !d.IsAncestor("build", "deploy") {
		t.Fatal("build should be ancestor of deploy when deps use node_name")
	}
	names, err := d.NodesBetween("build", "deploy")
	if err != nil {
		t.Fatal(err)
	}
	if len(names) != 2 || names[0] != "build" || names[1] != "deploy" {
		t.Fatalf("NodesBetween=%v", names)
	}
}

func nodeNames(nodes []dag.DAGNoder) []string {
	out := make([]string, len(nodes))
	for i, n := range nodes {
		out[i] = n.NodeName()
	}
	return out
}
