package impl

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/infraboard/shipdeck/server/flow/blueprint"
	"github.com/infraboard/shipdeck/server/flow/job"
	"github.com/infraboard/shipdeck/server/flow/pipeline"
	"github.com/infraboard/shipdeck/server/flow/storagegrade"
	"github.com/infraboard/shipdeck/server/flow/task"
	"github.com/infraboard/shipdeck/server/flow/template"
	"github.com/infraboard/shipdeck/server/mcenter/namespace"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"github.com/infraboard/mcube/v2/types"
	"gorm.io/gorm"
)

func (i *PipelineServiceImpl) RunPipeline(ctx context.Context, in *pipeline.RunPipelineRequest) (*pipeline.PipelineTask, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request required")
	}
	in.Namespace = strings.TrimSpace(in.Namespace)
	if in.Namespace == "" {
		in.Namespace = namespace.DEFAULT_NS_NAME
	}
	if in.Labels == nil {
		in.Labels = map[string]string{}
	}
	if in.Params == nil {
		in.Params = pipeline.PipelineRunParams{}
	}
	if in.IsPublic == nil {
		f := false
		in.IsPublic = &f
	} else {
		f := false
		in.IsPublic = &f
	}
	in.StoragePriority = int16(storagegrade.Normalize(storagegrade.StoragePriority(in.StoragePriority)))
	in.TriggerSource = pipeline.NormalizeTriggerSource(in.TriggerSource)
	var tplSnapshot *template.Template
	if len(in.Tasks) == 0 {
		tid := strings.TrimSpace(in.TemplateId)
		if tid == "" {
			return nil, exception.NewBadRequest("tasks required")
		}
		callerSource := in.TriggerSource
		callerRunBy := in.RunBy
		callerTriggerRefId := in.TriggerRefId
		callerStoragePriority := in.StoragePriority
		callerTimeout := in.TimeoutSecond
		expanded, tpl, err := expandFromTemplate(ctx, in)
		if err != nil {
			return nil, err
		}
		tplSnapshot = tpl
		expanded.TriggerSource = callerSource
		expanded.RunBy = callerRunBy
		expanded.TriggerRefId = callerTriggerRefId
		if callerStoragePriority != 0 {
			expanded.StoragePriority = callerStoragePriority
		}
		if callerTimeout > 0 {
			expanded.TimeoutSecond = callerTimeout
		}
		in = expanded
		// 人机 run_roles 由 api 层 AuthorizeTemplateRun；此处仅校验模板启用（系统触发器也需）
		if tplSnapshot != nil && !tplSnapshot.EnabledValue() {
			return nil, exception.NewBadRequest("template is disabled")
		}
	} else {
		// 内联 Tasks：若仅声明 RefJobName 未物化，则按 Job 补齐 runner
		hydrated, err := hydrateInlineTasks(ctx, in)
		if err != nil {
			return nil, err
		}
		in.Tasks = hydrated
	}
	for idx, t := range in.Tasks {
		if t == nil {
			return nil, exception.NewBadRequest("tasks[%d] is nil", idx)
		}
		t.InitEmbeddedFields()
		if t.StoragePriority == 0 {
			t.StoragePriority = in.StoragePriority
		} else {
			t.StoragePriority = int16(storagegrade.Normalize(storagegrade.StoragePriority(t.StoragePriority)))
		}
		if strings.TrimSpace(t.DAGNodeName()) == "" {
			return nil, exception.NewBadRequest("tasks[%d].node_name/name required", idx)
		}
		if strings.TrimSpace(t.AgentLable["env_name"]) == "" {
			return nil, exception.NewBadRequest("tasks[%d].agent_lable.env_name required", idx)
		}
	}

	p := pipeline.NewPipelineTask(in)
	p.InitEmbeddedFields()
	if tplSnapshot != nil {
		p.RunRolesSnapshot = pipeline.SnapshotRunRoles(tplSnapshot.RunRoles)
		p.AuditRolesSnapshot = pipeline.SnapshotAuditRoles(tplSnapshot.AuditRoles)
		p.NotifyWebhookURL = strings.TrimSpace(tplSnapshot.NotifyWebhookURL)
	}
	if rb := strings.TrimSpace(in.RunBy); rb != "" {
		p.RunBy = rb
		p.CreateBy = rb
	}
	if bp := strings.TrimSpace(in.RefBlueprintId); bp != "" {
		p.RefBlueprintId = bp
	}
	p.SeedOutputFromRunParams()
	i.prepareAdmission(p.RunPipelineRequest)
	if p.Labels != nil && p.Labels["admission_replace_degraded"] == "1" {
		pipeline.RecordAdmissionLifecycle(ctx, pipeline.AdmissionEventReplaceDegraded, p, "非 manual replace 已降级为 queue")
	}
	p.GenTaskID()

	if _, err := pipeline.BuildDAGFromTasks(p.Tasks, p.StrictValue()); err != nil {
		return nil, exception.NewBadRequest("invalid task dag: %s", err)
	}

	policy := pipeline.NormalizeOverlapPolicy(p.OverlapPolicy)

	if policy == pipeline.OVERLAP_ALLOW || strings.TrimSpace(p.AdmissionKey) == "" {
		p.AdmissionState = pipeline.ADMISSION_STATE_NONE
		return i.startPipelineAcquired(ctx, p)
	}

	holder, err := i.findAdmissionHolder(ctx, p.Namespace, p.AdmissionKey, p.TemplateId, p.ConcurrencyGroup, "")
	if err != nil {
		return nil, err
	}
	if holder == nil {
		// 防插队：锁空闲但已有 waiting 时，forbid/queue 不得抢锁；replace 可插队获锁
		nWait, err := i.countAdmissionWaiting(ctx, p.Namespace, p.AdmissionKey)
		if err != nil {
			return nil, err
		}
		if nWait > 0 {
			switch policy {
			case pipeline.OVERLAP_QUEUE:
				return i.enqueueAdmissionWait(ctx, p, "")
			case pipeline.OVERLAP_REPLACE:
				p.AdmissionState = pipeline.ADMISSION_STATE_ACQUIRED
				return i.startPipelineAcquired(ctx, p)
			default:
				head, _ := i.peekAdmissionWaitHead(ctx, p.AdmissionKey)
				hid := ""
				if head != nil {
					hid = head.Id
				}
				pipeline.ObserveAdmissionReject(pipeline.AdmissionRejectBusy)
				return nil, exception.NewConflict("%s: 资源组有准入等待排队中 %s，禁止插队", pipeline.CodeAdmissionBusy, hid)
			}
		}
		p.AdmissionState = pipeline.ADMISSION_STATE_ACQUIRED
		return i.startPipelineAcquired(ctx, p)
	}

	switch policy {
	case pipeline.OVERLAP_QUEUE:
		return i.enqueueAdmissionWait(ctx, p, holder.Id)
	case pipeline.OVERLAP_REPLACE:
		return i.replaceAdmissionHolder(ctx, p, holder)
	default:
		pipeline.ObserveAdmissionReject(pipeline.AdmissionRejectBusy)
		return nil, exception.NewConflict("%s", pipeline.AdmissionBusyMessage("", holder.Id))
	}
}

func (i *PipelineServiceImpl) startPipelineAcquired(ctx context.Context, p *pipeline.PipelineTask) (*pipeline.PipelineTask, error) {
	needsLock := strings.TrimSpace(p.AdmissionKey) != "" &&
		pipeline.NormalizeAdmissionState(p.AdmissionState) != pipeline.ADMISSION_STATE_NONE

	if needsLock {
		// materializing：落库到写步骤之间禁止 Reconcile 空推进
		p.AdmissionState = pipeline.ADMISSION_STATE_MATERIALIZING
		p.Message = "获锁落步骤中"
		now := time.Now()
		p.UpdateAt = &now
	} else {
		p.AdmissionState = pipeline.ADMISSION_STATE_NONE
	}
	p.Status = pipeline.STATUS_PENDDING
	if p.StartAt.IsZero() {
		p.StartAt = time.Now()
	}
	db := datasource.DBFromCtx(ctx)
	if err := db.Omit("Tasks").Create(p).Error; err != nil {
		return nil, err
	}

	if needsLock {
		sole, winner, err := i.ensureSoleAdmissionHolder(ctx, p)
		if err != nil {
			i.rollbackNewRun(ctx, p)
			return nil, err
		}
		if !sole {
			policy := pipeline.NormalizeOverlapPolicy(p.OverlapPolicy)
			if policy == pipeline.OVERLAP_QUEUE || policy == pipeline.OVERLAP_REPLACE {
				hid := ""
				if winner != nil {
					hid = winner.Id
				}
				return i.demoteAcquiredToWaiting(ctx, p, hid)
			}
			i.rollbackNewRun(ctx, p)
			hid := ""
			if winner != nil {
				hid = winner.Id
			}
			return nil, exception.NewConflict("%s", pipeline.AdmissionBusyMessage("", hid))
		}
		if err := i.materializeAndStart(ctx, p); err != nil {
			return p, err
		}
		return p, nil
	}

	p.MarkedRunning()
	if err := db.Omit("Tasks").Save(p).Error; err != nil {
		i.rollbackNewRun(ctx, p)
		return nil, err
	}
	for _, t := range p.Tasks {
		if t == nil {
			continue
		}
		t.InitEmbeddedFields()
		t.Status = task.STATUS_PENDDING
		if err := db.Create(t).Error; err != nil {
			i.rollbackNewRun(ctx, p)
			return nil, fmt.Errorf("create task %s: %w", t.Name, err)
		}
	}

	if err := i.orch.Advance(ctx, p); err != nil {
		i.log.Error().Err(err).Str("pipeline_task_id", p.Id).Msg("advance after RunPipeline failed")
		return p, err
	}
	return p, nil
}

func (i *PipelineServiceImpl) ReportTaskResult(ctx context.Context, in *pipeline.UpdateTaskRequest) (*task.Task, error) {
	if in == nil || strings.TrimSpace(in.TaskId) == "" {
		return nil, exception.NewBadRequest("task_id required")
	}
	pipelineTaskId := strings.TrimSpace(in.PipelineTaskId)
	if pipelineTaskId == "" {
		return nil, exception.NewBadRequest("pipeline_task_id required")
	}

	p, err := i.loadPipelineWithTasks(ctx, pipelineTaskId, "")
	if err != nil {
		return nil, err
	}
	if p.Status == pipeline.STATUS_CANCELED {
		t := p.GetTaskById(in.TaskId)
		if t == nil {
			return nil, exception.NewNotFound("task %s not found in pipeline %s", in.TaskId, pipelineTaskId)
		}
		return t, nil
	}
	t := p.GetTaskById(in.TaskId)
	if t == nil {
		return nil, exception.NewNotFound("task %s not found in pipeline %s", in.TaskId, pipelineTaskId)
	}
	if in.TaskStatus != nil {
		pipeline.ApplyReportedStatus(t, in.TaskStatus)
		if err := i.SaveTask(ctx, t); err != nil {
			return nil, err
		}
	}

	// 从当前运行列表移除已完成/停泊任务
	remain := make([]string, 0, len(p.CurrentRunningTaskIds))
	for _, id := range p.CurrentRunningTaskIds {
		if id != t.Id {
			remain = append(remain, id)
		}
	}
	p.CurrentRunningTaskIds = remain

	// 待审核：记下 audit 列表；Advance 只挡住依赖该步的下游，旁路并行仍可跑
	if t.Status == task.STATUS_PENDING_AUDIT {
		p.CurrentAuditTaskIds = uniqueStrings(append(p.CurrentAuditTaskIds, t.Id))
		p.Status = pipeline.STATUS_RUNNING
		p.Message = fmt.Sprintf("等待人工审核：步骤 %s — %s", t.DAGNodeName(), t.Message)
		if err := i.SavePipeline(ctx, p); err != nil {
			return t, err
		}
		if err := i.orch.Advance(ctx, p); err != nil {
			return t, err
		}
		return t, nil
	}
	// 等待中：不推进下游，保持 running
	if t.Status == task.STATUS_WAITING {
		p.Status = pipeline.STATUS_RUNNING
		p.Message = ""
		if err := i.SavePipeline(ctx, p); err != nil {
			return t, err
		}
		// 仍尝试 Advance：可能有与本步骤无关的并行分支可跑
		if err := i.orch.Advance(ctx, p); err != nil {
			return t, err
		}
		return t, nil
	}

	// 审核结案后清理 audit 列表
	if t.Status.IsComplete() && len(p.CurrentAuditTaskIds) > 0 {
		filtered := make([]string, 0, len(p.CurrentAuditTaskIds))
		for _, id := range p.CurrentAuditTaskIds {
			if id != t.Id {
				filtered = append(filtered, id)
			}
		}
		p.CurrentAuditTaskIds = filtered
	}

	if err := i.orch.Advance(ctx, p); err != nil {
		return t, err
	}
	return t, nil
}

func uniqueStrings(ids []string) []string {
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

func (i *PipelineServiceImpl) QueryPipelineTask(ctx context.Context, in *pipeline.QueryPipelineTaskRequest) (*types.Set[*pipeline.PipelineTask], error) {
	if in == nil {
		in = pipeline.NewQueryPipelineTaskRequest()
	}
	set := types.New[*pipeline.PipelineTask]()
	query := datasource.DBFromCtx(ctx).Model(&pipeline.PipelineTask{})

	if ns := strings.TrimSpace(in.Namespace); ns != "" {
		query = query.Where("namespace = ?", ns)
	}
	if in.IsPublic != nil {
		query = query.Where("is_public = ?", *in.IsPublic)
	}
	if len(in.Status) > 0 {
		query = query.Where("status IN ?", in.Status)
	}
	if kw := strings.TrimSpace(in.Keywords); kw != "" {
		like := "%" + kw + "%"
		query = query.Where("id LIKE ? OR description LIKE ? OR create_by LIKE ? OR run_by LIKE ?", like, like, like, like)
	}
	if rb := strings.TrimSpace(in.RunBy); rb != "" {
		query = query.Where("run_by = ?", rb)
	}
	if len(in.PipelineTaskIds) > 0 {
		query = query.Where("id IN ?", in.PipelineTaskIds)
	}
	if bp := strings.TrimSpace(in.RefBlueprintId); bp != "" {
		query = query.Where("ref_blueprint_id = ?", bp)
	}
	if tid := strings.TrimSpace(in.TemplateId); tid != "" {
		query = query.Where("template_id = ?", tid)
	}
	if g := strings.TrimSpace(in.ConcurrencyGroup); g != "" {
		query = query.Where("concurrency_group = ?", g)
	}
	if ts := strings.TrimSpace(string(in.TriggerSource)); ts != "" {
		query = query.Where("trigger_source = ?", ts)
	}
	if as := strings.TrimSpace(string(in.AdmissionState)); as != "" {
		query = query.Where("admission_state = ?", as)
	}
	if since, ok := task.ResolveListSince(in.Window, in.Since, time.Now()); ok {
		query = query.Where("start_at >= ?", since)
	}
	if in.MinRunMs > 0 {
		query = query.Where(pipeline.SQLExprRunMs+" >= ?", in.MinRunMs)
	}
	switch strings.ToLower(strings.TrimSpace(in.Parked)) {
	case "audit":
		query = query.Where(
			`EXISTS (SELECT 1 FROM devops_tasks t WHERE t.pipeline_task_id = devops_pipeline_records.id AND t.status = ?)`,
			task.STATUS_PENDING_AUDIT,
		)
	case "waiting":
		query = query.Where(
			`EXISTS (SELECT 1 FROM devops_tasks t WHERE t.pipeline_task_id = devops_pipeline_records.id AND t.status = ?)`,
			task.STATUS_WAITING,
		)
	}
	query = applyAnomalyFilter(query, in.Anomaly)
	for k, v := range in.Label {
		switch datasource.DBFromCtx(ctx).Dialector.Name() {
		case "postgres":
			query = query.Where("labels->>? = ?", k, v)
		case "mysql", "sqlite":
			query = query.Where("JSON_UNQUOTE(JSON_EXTRACT(labels, ?)) = ?", "$."+k, v)
		default:
			return nil, fmt.Errorf("unsupported dialect for label filter: %s", datasource.DBFromCtx(ctx).Dialector.Name())
		}
	}

	query = applyPipelineDurationOrder(query, in.OrderBy)
	if err := query.Count(&set.Total).Error; err != nil {
		return nil, err
	}
	if !in.SkipPage {
		query = query.Offset(int(in.ComputeOffset())).Limit(int(in.PageSize))
	}
	if err := query.Find(&set.Items).Error; err != nil {
		return nil, err
	}
	now := time.Now()
	for _, item := range set.Items {
		if item != nil {
			item.InitEmbeddedFields()
			item.FillDuration(now)
		}
	}
	if in.WithBlueprintName {
		hydrateBlueprintNames(ctx, set.Items)
	}
	if in.WithTemplateName {
		hydrateTemplateNames(ctx, set.Items)
	}
	if in.WithTasks {
		if err := hydratePipelineTasksBatch(ctx, set.Items); err != nil {
			return nil, err
		}
	}
	return set, nil
}

func (i *PipelineServiceImpl) DescribePipelineTask(ctx context.Context, in *pipeline.DescribePipelineTask) (*pipeline.PipelineTask, error) {
	if in == nil || strings.TrimSpace(in.PipelineTaskId) == "" {
		return nil, exception.NewBadRequest("pipeline_task_id required")
	}
	p, err := i.loadPipelineWithTasks(ctx, in.PipelineTaskId, in.Namespace)
	if err != nil {
		return nil, err
	}
	if in.WithBlueprintName {
		hydrateBlueprintNames(ctx, []*pipeline.PipelineTask{p})
	}
	if in.WithTemplateName {
		hydrateTemplateNames(ctx, []*pipeline.PipelineTask{p})
	}
	_ = i.fillAdmissionQueuePosition(ctx, p)
	p.FillDuration(time.Now())
	return p, nil
}

// hydrateBlueprintNames 按 ref_blueprint_id + namespace 批量填充 BlueprintName（不落库）。
func hydrateBlueprintNames(ctx context.Context, items []*pipeline.PipelineTask) {
	type bpKey struct{ id, ns string }
	keys := map[bpKey]struct{}{}
	for _, p := range items {
		if p == nil {
			continue
		}
		id := strings.TrimSpace(p.RefBlueprintId)
		if id == "" {
			continue
		}
		ns := strings.TrimSpace(p.Namespace)
		if ns == "" {
			ns = namespace.DEFAULT_NS_NAME
		}
		keys[bpKey{id: id, ns: ns}] = struct{}{}
	}
	if len(keys) == 0 {
		return
	}
	svc, ok := safeBlueprintService()
	if !ok {
		return
	}
	names := map[bpKey]string{}
	for k := range keys {
		bp, err := svc.DescribeBlueprint(ctx, &blueprint.DescribeBlueprintRequest{
			BlueprintId:          k.id,
			Namespace:            k.ns,
			WithRefPipelineTasks: false,
		})
		if err != nil || bp == nil {
			continue
		}
		names[k] = bp.Name
	}
	for _, p := range items {
		if p == nil {
			continue
		}
		id := strings.TrimSpace(p.RefBlueprintId)
		ns := strings.TrimSpace(p.Namespace)
		if ns == "" {
			ns = namespace.DEFAULT_NS_NAME
		}
		if n, ok := names[bpKey{id: id, ns: ns}]; ok {
			p.BlueprintName = n
		}
	}
}

func safeBlueprintService() (svc blueprint.Service, ok bool) {
	defer func() {
		if recover() != nil {
			svc = nil
			ok = false
		}
	}()
	svc = blueprint.GetService()
	ok = svc != nil
	return
}

func (i *PipelineServiceImpl) SyncPipeline(ctx context.Context, in *pipeline.SyncPipelineRequest) error {
	if in == nil || len(in.PipelineTaskIds) == 0 {
		return exception.NewBadRequest("pipeline_task_ids required")
	}
	for _, id := range in.PipelineTaskIds {
		id = strings.TrimSpace(id)
		if id == "" {
			continue
		}
		p, err := i.loadPipelineWithTasks(ctx, id, in.Namespace)
		if err != nil {
			return err
		}
		if p.IsComplete() {
			continue
		}
		if err := i.orch.Advance(ctx, p); err != nil {
			i.log.Error().Err(err).Str("pipeline_task_id", id).Msg("sync pipeline advance failed")
			return err
		}
	}
	return nil
}

func (i *PipelineServiceImpl) RerunTask(ctx context.Context, in *pipeline.RerunTaskRequest) (*task.Task, error) {
	if in == nil || strings.TrimSpace(in.TaskId) == "" {
		return nil, exception.NewBadRequest("task_id required")
	}
	old, err := task.GetService().DescribeTask(ctx, task.NewDescribeTaskRequest(in.TaskId))
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(old.PipelineTaskId) == "" {
		return nil, exception.NewBadRequest("task is not part of a pipeline")
	}
	p, err := i.loadPipelineWithTasks(ctx, old.PipelineTaskId, in.Namespace)
	if err != nil {
		return nil, err
	}
	t := p.GetTaskById(old.Id)
	if t == nil {
		return nil, exception.NewNotFound("task %s not in pipeline", old.Id)
	}

	if in.Clone {
		return nil, exception.NewBadRequest("pipeline tasks do not support clone rerun; use clone=false")
	}
	t.ResetForRerun()
	t.ClearStatefulFields()
	if err := i.SaveTask(ctx, t); err != nil {
		return nil, err
	}

	p.MarkedRunning()
	if err := i.SavePipeline(ctx, p); err != nil {
		return nil, err
	}
	if err := i.orch.Advance(ctx, p); err != nil {
		return t, err
	}
	return t, nil
}

func (i *PipelineServiceImpl) RerunFromCheckpoint(ctx context.Context, in *pipeline.RerunFromCheckpointRequest) (*task.Task, error) {
	if in == nil || strings.TrimSpace(in.FailedTaskId) == "" || strings.TrimSpace(in.CheckpointName) == "" {
		return nil, exception.NewBadRequest("failed_task_id and checkpoint_name required")
	}
	failed, err := task.GetService().DescribeTask(ctx, task.NewDescribeTaskRequest(in.FailedTaskId))
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(failed.PipelineTaskId) == "" {
		return nil, exception.NewBadRequest("task is not part of a pipeline")
	}
	p, err := i.loadPipelineWithTasks(ctx, failed.PipelineTaskId, in.Namespace)
	if err != nil {
		return nil, err
	}
	d, err := pipeline.BuildDAGFromTasks(p.Tasks, p.StrictValue())
	if err != nil {
		return nil, exception.NewBadRequest("invalid dag: %s", err)
	}
	failedNode := failed.DAGNodeName()
	if failedNode == "" {
		return nil, exception.NewBadRequest("failed task has empty node name")
	}
	if !d.IsAncestor(in.CheckpointName, failedNode) {
		return nil, exception.NewBadRequest("checkpoint %q is not an ancestor of %q", in.CheckpointName, failedNode)
	}
	names, err := d.NodesBetween(in.CheckpointName, failedNode)
	if err != nil {
		return nil, exception.NewBadRequest("%s", err.Error())
	}
	nameSet := map[string]struct{}{}
	for _, n := range names {
		nameSet[n] = struct{}{}
	}
	var checkpointTask *task.Task
	for _, t := range p.Tasks {
		if t == nil {
			continue
		}
		t.InitEmbeddedFields()
		node := t.DAGNodeName()
		if node == "" {
			continue
		}
		if _, ok := nameSet[node]; !ok {
			continue
		}
		t.ResetForRerun()
		t.ClearStatefulFields()
		if err := i.SaveTask(ctx, t); err != nil {
			return nil, err
		}
		if node == in.CheckpointName {
			checkpointTask = t
		}
	}
	if checkpointTask == nil {
		return nil, exception.NewNotFound("checkpoint task %q not found", in.CheckpointName)
	}

	p.MarkedRunning()
	if err := i.SavePipeline(ctx, p); err != nil {
		return nil, err
	}
	if err := i.orch.Advance(ctx, p); err != nil {
		return checkpointTask, err
	}
	return checkpointTask, nil
}

func (i *PipelineServiceImpl) loadPipelineWithTasks(ctx context.Context, id, ns string) (*pipeline.PipelineTask, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return nil, exception.NewBadRequest("pipeline_task_id required")
	}
	p := &pipeline.PipelineTask{}
	query := datasource.DBFromCtx(ctx).Model(&pipeline.PipelineTask{}).Where("id = ?", id)
	if n := strings.TrimSpace(ns); n != "" {
		query = query.Where("namespace = ?", n)
	}
	if err := query.First(p).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, exception.NewNotFound("pipeline task %s not found", id)
		}
		return nil, err
	}
	p.InitEmbeddedFields()

	var rows []*task.Task
	tq := datasource.DBFromCtx(ctx).Model(&task.Task{}).
		Where("pipeline_task_id = ?", p.Id).
		Order("create_at ASC")
	if n := strings.TrimSpace(p.Namespace); n != "" {
		tq = tq.Where("namespace = ?", n)
	}
	if err := tq.Find(&rows).Error; err != nil {
		return nil, err
	}
	pipeline.HydratePipelineTasksFromChildRows(p, rows)
	return p, nil
}

// hydratePipelineTasksBatch 为列表页批量填充子 Task（单次 IN 查询，避免 N+1）。
func hydratePipelineTasksBatch(ctx context.Context, items []*pipeline.PipelineTask) error {
	if len(items) == 0 {
		return nil
	}
	ids := make([]string, 0, len(items))
	byID := make(map[string]*pipeline.PipelineTask, len(items))
	for _, p := range items {
		if p == nil {
			continue
		}
		p.InitEmbeddedFields()
		id := strings.TrimSpace(p.Id)
		if id == "" {
			continue
		}
		ids = append(ids, id)
		byID[id] = p
		p.Tasks = []*task.Task{}
	}
	if len(ids) == 0 {
		return nil
	}
	var rows []*task.Task
	if err := datasource.DBFromCtx(ctx).Model(&task.Task{}).
		Where("pipeline_task_id IN ?", ids).
		Order("create_at ASC").
		Find(&rows).Error; err != nil {
		return err
	}
	grouped := make(map[string][]*task.Task, len(ids))
	for _, row := range rows {
		if row == nil {
			continue
		}
		row.InitEmbeddedFields()
		pid := strings.TrimSpace(row.PipelineTaskId)
		if pid == "" {
			continue
		}
		grouped[pid] = append(grouped[pid], row)
	}
	for id, p := range byID {
		pipeline.HydratePipelineTasksFromChildRows(p, grouped[id])
	}
	return nil
}

func expandFromTemplate(ctx context.Context, in *pipeline.RunPipelineRequest) (*pipeline.RunPipelineRequest, *template.Template, error) {
	callerNS := strings.TrimSpace(in.Namespace)
	tpl, err := template.ResolveForRun(ctx, strings.TrimSpace(in.TemplateId), callerNS)
	if err != nil {
		return nil, nil, err
	}
	tpl.InitDefaults()

	// 运行时 namespace 恒为调用方业务空间（platform_ref：定义在 system，任务记业务 ns）
	runNS := callerNS
	if runNS == "" {
		runNS = strings.TrimSpace(tpl.Namespace)
	}
	if runNS == "" {
		runNS = namespace.DEFAULT_NS_NAME
	}
	in.Namespace = runNS

	// Job 物化从模板所在空间取（平台 Job 在 system）
	jobNS := strings.TrimSpace(tpl.Namespace)
	if jobNS == "" {
		jobNS = runNS
	}

	overlay := map[string]any{}
	for _, p := range in.Params {
		if p == nil || strings.TrimSpace(p.Name) == "" {
			continue
		}
		overlay[p.Name] = p.Value
	}
	agentLabel := map[string]string{}
	if env := strings.TrimSpace(in.Labels["env_name"]); env != "" {
		agentLabel["env_name"] = env
	}
	req, err := template.ExpandToRunPipelineRequest(ctx, tpl, &template.ExpandOptions{
		ParamOverlay: overlay,
		LabelOverlay: in.Labels,
		Namespace:    runNS,
		JobNamespace: jobNS,
		Description:  in.Description,
		AgentLabel:   agentLabel,
	})
	if err != nil {
		return nil, nil, exception.NewBadRequest("expand template: %s", err)
	}
	if in.Strict != nil {
		req.Strict = in.Strict
	}
	req.RefBlueprintId = strings.TrimSpace(in.RefBlueprintId)
	if key := strings.TrimSpace(in.BlueprintPlanKey); key != "" {
		req.BlueprintPlanKey = key
	} else if in.Labels != nil {
		req.BlueprintPlanKey = strings.TrimSpace(in.Labels["blueprint_plan_key"])
	}
	return req, tpl, nil
}

func hydrateInlineTasks(ctx context.Context, in *pipeline.RunPipelineRequest) ([]*task.Task, error) {
	out := make([]*task.Task, 0, len(in.Tasks))
	for idx, t := range in.Tasks {
		if t == nil {
			return nil, exception.NewBadRequest("tasks[%d] is nil", idx)
		}
		t.InitEmbeddedFields()
		if !pipeline.NeedsJobHydrate(t) {
			if strings.TrimSpace(t.NodeName) == "" {
				t.NodeName = t.Name
			}
			out = append(out, t)
			continue
		}
		ref := strings.TrimSpace(t.RefJobName)
		if ref == "" {
			return nil, exception.NewBadRequest("tasks[%d].ref_job_name required for job hydrate", idx)
		}
		node := t.DAGNodeName()
		if node == "" {
			node = ref
		}
		j, err := job.GetService().DescribeJob(ctx, job.NewDescribeJobRequest(ref).SetNamespace(in.Namespace))
		if err != nil {
			return nil, exception.NewBadRequest("tasks[%d] describe job %q: %s", idx, ref, err)
		}
		built, err := job.BuildTaskFromJob(j, &job.BuildTaskOptions{
			NodeName:        node,
			Namespace:       in.Namespace,
			Description:     t.Description,
			InputParams:     t.InputParams,
			RunnerValues:    t.RunnerSpec, // 步骤 runner_spec 覆盖/追加 Job 默认（如 cache_langs）
			AgentLabel:      t.AgentLable,
			DependsTasks:    t.DependsTasks,
			WhenCondition:   t.WhenCondition,
			IgnoreError:     t.IgnoreError,
			OnFailurePolicy: t.OnFailurePolicy,
			TimeoutSecond:   t.TimeoutSecond,
			Label:           t.Label,
		})
		if err != nil {
			return nil, exception.NewBadRequest("tasks[%d] build from job: %s", idx, err)
		}
		if strings.TrimSpace(t.Id) != "" {
			built.Id = t.Id
		}
		out = append(out, built)
	}
	return out, nil
}
