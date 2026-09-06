package pipeline

import (
	"fmt"
	"strings"

	"github.com/infraboard/shipdeck/server/flow/pipeline/dag"
	"github.com/infraboard/shipdeck/server/flow/task"
)

// taskDAGNode 将 *task.Task 适配为 dag.DAGNoder。
type taskDAGNode struct {
	t *task.Task
}

func (n *taskDAGNode) NodeName() string {
	if n == nil || n.t == nil {
		return ""
	}
	return n.t.DAGNodeName()
}

func (n *taskDAGNode) DependsNodes() []string {
	if n == nil || n.t == nil {
		return nil
	}
	n.t.InitEmbeddedFields()
	return n.t.DependsTasks
}

func (n *taskDAGNode) GetStatus() dag.NodeStatus {
	if n == nil || n.t == nil {
		return dag.NodeStatusPending
	}
	return MapTaskStatus(n.t.Status)
}

func (n *taskDAGNode) SetStatus(s dag.NodeStatus) {
	if n == nil || n.t == nil {
		return
	}
	n.t.Status = MapDAGNodeStatus(s)
}

func (n *taskDAGNode) IsCompleted() bool {
	return n.GetStatus().IsCompleted()
}

func (n *taskDAGNode) IsSuccess() bool {
	return n.GetStatus().IsSuccess()
}

func (n *taskDAGNode) When() string {
	if n == nil || n.t == nil {
		return ""
	}
	return n.t.WhenCondition
}

// Enabled 恒为 true；业务侧 IgnoreError 在编排层单独处理。
func (n *taskDAGNode) Enabled() bool {
	return true
}

// MapTaskStatus 将 task 中文 STATUS 映射为 dag.NodeStatus。
func MapTaskStatus(s task.STATUS) dag.NodeStatus {
	switch s {
	case task.STATUS_PENDDING:
		return dag.NodeStatusPending
	case task.STATUS_QUEUED, task.STATUS_SCHEDULING, task.STATUS_DISPATCHED, task.STATUS_RUNNING,
		task.STATUS_WAITING, task.STATUS_PENDING_AUDIT:
		return dag.NodeStatusRunning
	case task.STATUS_SUCCESS:
		return dag.NodeStatusSuccess
	case task.STATUS_FAILED:
		return dag.NodeStatusFailed
	case task.STATUS_SKIP:
		return dag.NodeStatusSkipped
	case task.STATUS_CANCELED:
		return dag.NodeStatusCanceled
	default:
		if strings.TrimSpace(string(s)) == "" {
			return dag.NodeStatusPending
		}
		return dag.NodeStatusPending
	}
}

// MapDAGNodeStatus 将 dag.NodeStatus 映射回 task.STATUS。
func MapDAGNodeStatus(s dag.NodeStatus) task.STATUS {
	switch s {
	case dag.NodeStatusPending:
		return task.STATUS_PENDDING
	case dag.NodeStatusRunning:
		return task.STATUS_RUNNING
	case dag.NodeStatusSuccess:
		return task.STATUS_SUCCESS
	case dag.NodeStatusFailed:
		return task.STATUS_FAILED
	case dag.NodeStatusSkipped:
		return task.STATUS_SKIP
	case dag.NodeStatusCanceled:
		return task.STATUS_CANCELED
	default:
		return task.STATUS_PENDDING
	}
}

// MapDAGStatus 将 DAG 整体状态映射为流水线 STATUS。
func MapDAGStatus(s dag.DAGStatus) STATUS {
	switch s {
	case dag.DAGStatusNotStarted:
		return STATUS_PENDDING
	case dag.DAGStatusRunning, dag.DAGStatusPartial:
		return STATUS_RUNNING
	case dag.DAGStatusSuccess:
		return STATUS_SUCCESS
	case dag.DAGStatusFailed:
		return STATUS_FAILED
	case dag.DAGStatusCanceled:
		return STATUS_CANCELED
	default:
		return STATUS_RUNNING
	}
}

// BuildDAGFromTasks 从任务列表构建 DAG（含边与严格依赖校验）。
func BuildDAGFromTasks(tasks []*task.Task, strict bool) (*dag.DAG, error) {
	d := dag.NewDAG().WithStrict(strict).WithEvaluator(dag.NewWhenEvaluator())
	for _, t := range tasks {
		if t == nil {
			continue
		}
		t.InitEmbeddedFields()
		name := t.DAGNodeName()
		if name == "" {
			return nil, fmt.Errorf("task node_name/name is empty (id=%s)", t.Id)
		}
		if err := d.AddNode(&taskDAGNode{t: t}); err != nil {
			return nil, err
		}
	}
	if err := d.BuildEdges(); err != nil {
		return nil, err
	}
	if _, err := d.TopologicalSort(); err != nil {
		return nil, err
	}
	return d, nil
}
