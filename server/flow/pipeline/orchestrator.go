package pipeline

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/infraboard/shipdeck/server/flow/agent"
	"github.com/infraboard/shipdeck/server/flow/pipeline/dag"
	"github.com/infraboard/shipdeck/server/flow/task"

	"github.com/infraboard/mcube/v2/ioc/config/log"
)

// TaskRunner 抽象任务调度，便于单测注入。
type TaskRunner interface {
	RunTask(ctx context.Context, in *task.Task) (*task.Task, error)
}

// TaskPersister 持久化任务状态变更（跳过/失败忽略等）。
type TaskPersister interface {
	SaveTask(ctx context.Context, t *task.Task) error
}

// TaskClaimer 原子领取 pending→running，防止并发 Advance 双调度。
type TaskClaimer interface {
	ClaimTaskRunning(ctx context.Context, t *task.Task) (claimed bool, err error)
}

// PipelinePersister 持久化流水线状态。
type PipelinePersister interface {
	SavePipeline(ctx context.Context, p *PipelineTask) error
}

// Orchestrator 基于 DAG 推进流水线。
type Orchestrator struct {
	Runner    TaskRunner
	Tasks     TaskPersister
	Pipelines PipelinePersister
}

// Advance 建 DAG → 可跑批次 → InjectOutputParams → ResolveWorkspaceAffinity → RunTask；无更多可调度节点则终态。
func (o *Orchestrator) Advance(ctx context.Context, p *PipelineTask) error {
	if o == nil || p == nil {
		return fmt.Errorf("orchestrator or pipeline is nil")
	}
	p.InitEmbeddedFields()
	if err := EnsureWorkspaceAnchorFromTasks(ctx, o, p); err != nil {
		p.MarkedFailed("workspace affinity: %s", err)
		return o.persistPipeline(ctx, p)
	}

	const maxRounds = 64
	for round := 0; round < maxRounds; round++ {
		if p.IsComplete() {
			return nil
		}
		if p.Status == STATUS_CANCELED {
			return nil
		}

		d, err := BuildDAGFromTasks(p.Tasks, p.StrictValue())
		if err != nil {
			p.MarkedFailed("build dag: %s", err)
			return o.persistPipeline(ctx, p)
		}

		evalCtx := &dag.EvalContext{Params: p.Params.ToAnyMap()}
		before := make(map[string]task.STATUS, len(p.Tasks))
		for _, t := range p.Tasks {
			if t == nil {
				continue
			}
			before[t.Id] = t.Status
		}
		next := d.GetNextRunnableTasks(evalCtx)

		// when 评估只改本轮被跳过的节点。全量 Save 会用这份过期快照盖掉并行步骤刚写入的终态和输出。
		changed := make([]*task.Task, 0)
		for _, t := range p.Tasks {
			if t == nil {
				continue
			}
			if before[t.Id] != t.Status {
				changed = append(changed, t)
			}
		}
		if err := o.persistTaskStatuses(ctx, changed); err != nil {
			return err
		}

		if len(next) == 0 {
			return o.finalizeFromDAG(ctx, p, d)
		}

		runningIDs := collectActiveTaskIDs(p)
		anchorFlightTaken := false
		for _, node := range next {
			t := p.getTaskByName(node.NodeName())
			if t == nil {
				p.MarkedFailed("runnable task %q not found in pipeline", node.NodeName())
				return o.persistPipeline(ctx, p)
			}
			if t.Status != task.STATUS_PENDDING {
				continue
			}
			p.InjectOutputParams(t)
			InjectWorkspaceEnv(p, t)
			aff, affErr := ResolveWorkspaceAffinity(p, t, anchorFlightTaken)
			if affErr != nil {
				t.Failedf("workspace affinity: %s", affErr)
				_ = o.persistTaskStatuses(ctx, []*task.Task{t})
				continue
			}
			if aff.Defer {
				continue
			}
			claimed := true
			if claimer, ok := o.Tasks.(TaskClaimer); ok {
				var err error
				claimed, err = claimer.ClaimTaskRunning(ctx, t)
				if err != nil {
					return err
				}
			} else if o.Tasks != nil {
				t.MarkedRunning()
				if err := o.Tasks.SaveTask(ctx, t); err != nil {
					return err
				}
			} else {
				t.MarkedRunning()
			}
			if !claimed {
				continue
			}
			if aff.NeedAnchor {
				anchorFlightTaken = true
			}
			ts := time.Now().Format("2006-01-02 15:04:05")
			_ = task.AppendTaskLog(ctx, t.Id, fmt.Sprintf("[INFO] %s - 步骤已领取，进入排队\n", ts))
			if o.Runner == nil {
				return fmt.Errorf("task runner is nil")
			}
			out, err := o.Runner.RunTask(ctx, t)
			if err != nil && aff.Soft && strings.TrimSpace(t.ScheduleAgent) != "" {
				pinned := t.ScheduleAgent
				t.ScheduleAgent = ""
				t.LogInfo(fmt.Sprintf("workspace soft affinity: 钉死 Agent %s 失败，降级自由调度: %v", pinned, err))
				out, err = o.Runner.RunTask(ctx, t)
			}
			if err != nil {
				applyRunTaskError(t, err)
				if t.ShouldContinueOnFailure() || TaskIgnoreError(t) {
					t.Skipf("ignore error: %s", err)
				}
				_ = o.persistTaskStatuses(ctx, []*task.Task{t})
				continue
			}
			if out != nil {
				t.Status = out.Status
				t.WaitReason = out.WaitReason
				t.QueueDeadline = out.QueueDeadline
				t.WaitQueuedAt = out.WaitQueuedAt
				t.Message = out.Message
				t.ScheduledAgentId = out.ScheduledAgentId
			}
			if aff.NeedAnchor {
				agentID := t.GetScheduledAgentId()
				if agentID == "" {
					agentID = strings.TrimSpace(t.ScheduleAgent)
				}
				if agentID != "" {
					if err := RememberWorkspaceAnchor(ctx, o, p, agentID); err != nil {
						t.Failedf("workspace affinity: 写入锚点失败: %s", err)
						_ = o.persistTaskStatuses(ctx, []*task.Task{t})
						continue
					}
					t.LogInfo(fmt.Sprintf("workspace affinity: 锚点 Agent=%s", agentID))
				}
			}
			runningIDs = append(runningIDs, t.Id)
		}

		if len(runningIDs) == 0 {
			// 本批未拉起任何任务：区分「全部 skip 可继续推进」与「claim 失败仍 pending」
			stillPending := false
			for _, node := range next {
				t := p.getTaskByName(node.NodeName())
				if t != nil && t.Status == task.STATUS_PENDDING {
					stillPending = true
					break
				}
			}
			if stillPending {
				// 并发侧已领取：退出本轮等待上报，避免空转至 max rounds 误失败
				return o.persistRunning(ctx, p, collectActiveTaskIDs(p))
			}
			// 本批 runnable 均已变为非 pending（如 ignore→skip / 调度失败），继续找下一批
			continue
		}

		return o.persistRunning(ctx, p, uniqueIDs(runningIDs))
	}
	p.MarkedFailed("advance exceeded max rounds")
	return o.persistPipeline(ctx, p)
}

// ApplyReportedStatus 将上报结果合并到任务；失败且 continue 策略时改为 skip。
// 保留调度侧字段（scheduled_agent / confirmed），避免 Agent 结果覆盖为空。
func ApplyReportedStatus(t *task.Task, st *task.TaskStatus) {
	if t == nil || st == nil {
		return
	}
	keepAgent := t.ScheduledAgentId
	keepConfirmed := t.ScheduledConfirmed
	keepScheduledAt := t.ScheduledAt
	keepTTL := t.ScheduledConfirmTTL
	keepStart := t.StartAt
	keepState := t.TaskState
	keepWake := t.WakeAt

	t.TaskStatus = *st
	if t.ScheduledAgentId == nil {
		t.ScheduledAgentId = keepAgent
	}
	if t.ScheduledConfirmed == nil {
		t.ScheduledConfirmed = keepConfirmed
	}
	if t.ScheduledAt == nil {
		t.ScheduledAt = keepScheduledAt
	}
	if t.ScheduledConfirmTTL == 0 {
		t.ScheduledConfirmTTL = keepTTL
	}
	if t.StartAt == nil {
		t.StartAt = keepStart
	}
	if len(t.TaskState) == 0 {
		t.TaskState = keepState
	}
	if t.WakeAt == nil {
		t.WakeAt = keepWake
	}

	if t.Status == task.STATUS_FAILED && t.ShouldContinueOnFailure() {
		msg := t.Message
		if strings.TrimSpace(msg) == "" {
			msg = "ignored failure"
		}
		t.Skipf("ignore error: %s", msg)
	}
}

func applyRunTaskError(t *task.Task, err error) {
	if t == nil {
		return
	}
	if err == nil {
		t.Failedf("run task error")
		return
	}
	if code := agent.CodeOf(err); code != "" {
		t.FailedCode(code, "%s", err.Error())
		return
	}
	t.Failedf("run task error, %s", err)
}

func (o *Orchestrator) persistRunning(ctx context.Context, p *PipelineTask, runningIDs []string) error {
	p.Status = STATUS_RUNNING
	p.CurrentRunningTaskIds = uniqueIDs(runningIDs)
	p.CurrentAuditTaskIds = collectAuditTaskIDs(p)
	if len(p.CurrentAuditTaskIds) > 0 {
		p.Message = "等待人工审核"
	} else {
		p.Message = ""
	}
	return o.persistPipeline(ctx, p)
}

func (o *Orchestrator) finalizeFromDAG(ctx context.Context, p *PipelineTask, d *dag.DAG) error {
	// 并发批次：仍有子任务占槽/排队时不得误终态
	if runningIDs := collectActiveTaskIDs(p); len(runningIDs) > 0 {
		return o.persistRunning(ctx, p, runningIDs)
	}
	// 待审核 / 等待中不算 IsActive，但整单必须保持 running
	if auditIDs := collectAuditTaskIDs(p); len(auditIDs) > 0 {
		return o.persistRunning(ctx, p, nil)
	}
	if waitingIDs := collectWaitingTaskIDs(p); len(waitingIDs) > 0 {
		return o.persistRunning(ctx, p, nil)
	}

	st := MapDAGStatus(d.GetDAGStatus())
	switch st {
	case STATUS_SUCCESS:
		p.MarkedSuccess()
	case STATUS_FAILED:
		p.MarkedFailed("%s", summarizeFailedTasks(p))
	case STATUS_CANCELED:
		p.MarkedCanceled("%s", "pipeline canceled")
	case STATUS_PENDDING:
		if len(p.Tasks) == 0 {
			// 有准入锁的空 DAG 绝不能假成功（崩溃半成品 / 错误 Advance）
			if strings.TrimSpace(p.AdmissionKey) != "" {
				p.MarkedFailed("%s: 获锁后无步骤可执行", CodeAdmissionEmptyDAG)
			} else {
				p.MarkedSuccess()
			}
		} else {
			p.MarkedFailed("no runnable tasks")
		}
	default:
		p.Status = STATUS_RUNNING
		p.CurrentRunningTaskIds = []string{}
		log.L().Warn().
			Str("pipeline_task_id", p.Id).
			Str("dag_status", string(d.GetDAGStatus())).
			Msg("pipeline advance: no runnable tasks but dag not final")
		return o.persistPipeline(ctx, p)
	}
	if err := o.persistPipeline(ctx, p); err != nil {
		return err
	}
	// 蓝图等上层：流水线终态且带 ref_blueprint_id 时回写状态
	notifyAfterTerminal(ctx, p)
	return nil
}

func collectActiveTaskIDs(p *PipelineTask) []string {
	if p == nil {
		return nil
	}
	out := make([]string, 0)
	for _, t := range p.Tasks {
		if t != nil && t.Status.IsActive() {
			out = append(out, t.Id)
		}
	}
	return out
}

func collectWaitingTaskIDs(p *PipelineTask) []string {
	if p == nil {
		return nil
	}
	out := make([]string, 0)
	for _, t := range p.Tasks {
		if t != nil && t.Status == task.STATUS_WAITING {
			out = append(out, t.Id)
		}
	}
	return out
}

func collectAuditTaskIDs(p *PipelineTask) []string {
	if p == nil {
		return nil
	}
	out := make([]string, 0)
	for _, t := range p.Tasks {
		if t != nil && t.Status == task.STATUS_PENDING_AUDIT {
			out = append(out, t.Id)
		}
	}
	return out
}

func collectRunningTaskIDs(p *PipelineTask) []string {
	return collectActiveTaskIDs(p)
}

func uniqueIDs(ids []string) []string {
	seen := map[string]struct{}{}
	out := make([]string, 0, len(ids))
	for _, id := range ids {
		if id == "" {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		out = append(out, id)
	}
	return out
}

func summarizeFailedTasks(p *PipelineTask) string {
	if p == nil {
		return "pipeline failed"
	}
	for _, t := range p.Tasks {
		if t != nil && t.Status == task.STATUS_FAILED {
			name := t.DAGNodeName()
			if t.Message != "" {
				return fmt.Sprintf("%s: %s", name, t.Message)
			}
			return fmt.Sprintf("task %s failed", name)
		}
	}
	return "pipeline failed"
}

func (o *Orchestrator) persistPipeline(ctx context.Context, p *PipelineTask) error {
	if o.Pipelines == nil {
		return nil
	}
	return o.Pipelines.SavePipeline(ctx, p)
}

func (o *Orchestrator) persistTaskStatuses(ctx context.Context, tasks []*task.Task) error {
	if o.Tasks == nil {
		return nil
	}
	for _, t := range tasks {
		if t == nil {
			continue
		}
		if err := o.Tasks.SaveTask(ctx, t); err != nil {
			return err
		}
	}
	return nil
}
