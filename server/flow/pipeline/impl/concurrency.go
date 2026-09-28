package impl

import (
	"context"
	"strings"
	"time"

	"github.com/infraboard/shipdeck/server/flow/pipeline"
	"github.com/infraboard/shipdeck/server/flow/task"
	"github.com/infraboard/shipdeck/server/mcenter/namespace"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var templateBusyStatuses = []pipeline.STATUS{
	pipeline.STATUS_PENDDING,
	pipeline.STATUS_RUNNING,
}

const (
	defaultMaxWaitingPerKey = 20
	defaultMaxWaitingPerNS  = 200
	defaultMaxWaitingGlobal = 5000
	defaultAdmissionWaitSec = 3600
	admissionWaitSecCap     = 86400
)

func (i *PipelineServiceImpl) maxWaitingPerKeyCap() int {
	if i != nil && i.AdmissionMaxWaitingPerKey > 0 {
		return i.AdmissionMaxWaitingPerKey
	}
	return defaultMaxWaitingPerKey
}

func (i *PipelineServiceImpl) maxWaitingPerNS() int {
	if i != nil && i.AdmissionMaxWaitingPerNS > 0 {
		return i.AdmissionMaxWaitingPerNS
	}
	return defaultMaxWaitingPerNS
}

func (i *PipelineServiceImpl) maxWaitingGlobal() int {
	if i != nil && i.AdmissionMaxWaitingGlobal > 0 {
		return i.AdmissionMaxWaitingGlobal
	}
	return defaultMaxWaitingGlobal
}

func (i *PipelineServiceImpl) waitSecDefault() int {
	if i != nil && i.AdmissionWaitSec > 0 {
		return i.AdmissionWaitSec
	}
	return defaultAdmissionWaitSec
}

func (i *PipelineServiceImpl) waitSecCap() int {
	if i != nil && i.AdmissionWaitSecCap > 0 {
		return i.AdmissionWaitSecCap
	}
	return admissionWaitSecCap
}

// maxWaitingPerKey 模板可收紧，不可放宽过全局 per-key cap。
func (i *PipelineServiceImpl) maxWaitingPerKey(req *pipeline.RunPipelineRequest) int {
	capN := i.maxWaitingPerKeyCap()
	if req != nil && req.MaxAdmissionWaiting > 0 {
		if req.MaxAdmissionWaiting < capN {
			return req.MaxAdmissionWaiting
		}
		return capN
	}
	return capN
}

func (i *PipelineServiceImpl) admissionWaitDuration(req *pipeline.RunPipelineRequest) time.Duration {
	sec := i.waitSecDefault()
	if req != nil && req.AdmissionWaitSec > 0 {
		sec = req.AdmissionWaitSec
	}
	if capN := i.waitSecCap(); sec > capN {
		sec = capN
	}
	return time.Duration(sec) * time.Second
}

func (i *PipelineServiceImpl) prepareAdmission(in *pipeline.RunPipelineRequest) {
	if in == nil {
		return
	}
	in.OverlapPolicy = pipeline.NormalizeOverlapPolicy(in.OverlapPolicy)
	in.CoalescePolicy = pipeline.NormalizeCoalescePolicy(in.CoalescePolicy)
	in.TriggerSource = pipeline.NormalizeTriggerSource(in.TriggerSource)
	// 非 manual 禁止真正 replace：降级 queue（设计 §4.2 / A6）
	if in.OverlapPolicy == pipeline.OVERLAP_REPLACE && !pipeline.AllowsAdmissionReplace(in.TriggerSource) {
		in.OverlapPolicy = pipeline.OVERLAP_QUEUE
		if in.Labels == nil {
			in.Labels = map[string]string{}
		}
		in.Labels["admission_replace_degraded"] = "1"
	}
	appKey := pipeline.ResolveAppKey(in.Labels, in.Params)
	in.AdmissionAppKey = appKey
	in.LockScope = pipeline.ResolveLockScope(in.LockScope, in.ConcurrencyGroup)
	// template_app 无 app_key：降级整模板串行（设计 §3.1）
	if in.LockScope == pipeline.LOCK_SCOPE_TEMPLATE_APP && appKey == "" {
		in.LockScope = pipeline.LOCK_SCOPE_TEMPLATE
		if in.Labels == nil {
			in.Labels = map[string]string{}
		}
		in.Labels["admission_app_key_missing"] = "1"
	}
	in.AdmissionKey = pipeline.ComputeAdmissionKey(in.Namespace, in.LockScope, in.TemplateId, in.ConcurrencyGroup, appKey)
	dims := in.CoalesceDims
	if in.CoalescePolicy != pipeline.COALESCE_NONE && len(dims) == 0 {
		dims = pipeline.DefaultCoalesceDims()
		in.CoalesceDims = dims
	}
	in.AdmissionFingerprint = pipeline.ComputeAdmissionFingerprint(
		in.AdmissionKey, in.TriggerSource, dims, in.Labels, in.Params,
	)
	if in.OverlapPolicy == pipeline.OVERLAP_ALLOW {
		in.AdmissionState = pipeline.ADMISSION_STATE_NONE
		return
	}
	in.AdmissionState = pipeline.ADMISSION_STATE_ACQUIRED
}

// findAdmissionHolder 优先按 admission_key；兼容无 key 的历史持锁行。
func (i *PipelineServiceImpl) findAdmissionHolder(ctx context.Context, nsName, admissionKey, templateID, group, excludeID string) (*pipeline.PipelineTask, error) {
	if h, err := i.activeHolderRun(ctx, nsName, admissionKey, excludeID); err != nil || h != nil {
		return h, err
	}
	return i.legacyHolderRun(ctx, nsName, templateID, group, excludeID)
}

func (i *PipelineServiceImpl) legacyHolderRun(ctx context.Context, nsName, templateID, group, excludeID string) (*pipeline.PipelineTask, error) {
	group = strings.TrimSpace(group)
	tid := strings.TrimSpace(templateID)
	if group == "" && tid == "" {
		return nil, nil
	}
	ns := strings.TrimSpace(nsName)
	if ns == "" {
		ns = namespace.DEFAULT_NS_NAME
	}
	query := datasource.DBFromCtx(ctx).Model(&pipeline.PipelineTask{}).
		Where("namespace = ? AND status IN ?", ns, templateBusyStatuses).
		Where("(admission_key = '' OR admission_key IS NULL)").
		Where("(admission_state IS NULL OR admission_state = '' OR admission_state = ? OR admission_state = ?)",
			pipeline.ADMISSION_STATE_NONE, pipeline.ADMISSION_STATE_ACQUIRED).
		Where("admission_state IS NULL OR admission_state <> ?", pipeline.ADMISSION_STATE_WAITING)
	if group != "" {
		query = query.Where("concurrency_group = ?", group)
	} else {
		query = query.Where("template_id = ?", tid)
	}
	if id := strings.TrimSpace(excludeID); id != "" {
		query = query.Where("id <> ?", id)
	}
	got := &pipeline.PipelineTask{}
	err := query.Order("start_at ASC").Take(got).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	got.InitEmbeddedFields()
	return got, nil
}

// activeHolderRun 同 admission_key 下已获锁且未终态的运行（waiting 不算持锁）。
func (i *PipelineServiceImpl) activeHolderRun(ctx context.Context, nsName, admissionKey, excludeID string) (*pipeline.PipelineTask, error) {
	holders, err := i.listAdmissionHolders(ctx, nsName, admissionKey, excludeID)
	if err != nil {
		return nil, err
	}
	if len(holders) == 0 {
		return nil, nil
	}
	return holders[0], nil
}

// listAdmissionHolders 同 key 持锁者，按 start_at、id 升序（最早者优先，用于决胜防双持锁）。
// 含 acquired / materializing；兼容历史 none/空；排除 waiting。
func (i *PipelineServiceImpl) listAdmissionHolders(ctx context.Context, nsName, admissionKey, excludeID string) ([]*pipeline.PipelineTask, error) {
	key := strings.TrimSpace(admissionKey)
	if key == "" {
		return nil, nil
	}
	query := datasource.DBFromCtx(ctx).Model(&pipeline.PipelineTask{}).
		Where("status IN ?", templateBusyStatuses).
		Where("admission_key = ?", key).
		Where("admission_state IS NULL OR admission_state = '' OR admission_state IN ?", []pipeline.ADMISSION_STATE{
			pipeline.ADMISSION_STATE_ACQUIRED,
			pipeline.ADMISSION_STATE_MATERIALIZING,
			pipeline.ADMISSION_STATE_NONE,
		}).
		Where("admission_state IS NULL OR admission_state <> ?", pipeline.ADMISSION_STATE_WAITING)
	if ns := strings.TrimSpace(nsName); ns != "" {
		query = query.Where("namespace = ?", ns)
	}
	if id := strings.TrimSpace(excludeID); id != "" {
		query = query.Where("id <> ?", id)
	}
	var rows []*pipeline.PipelineTask
	if err := query.Order("start_at ASC, id ASC").Find(&rows).Error; err != nil {
		return nil, err
	}
	for _, r := range rows {
		if r != nil {
			r.InitEmbeddedFields()
		}
	}
	return rows, nil
}

// ensureSoleAdmissionHolder 创建/晋升后决胜：仅 start_at+id 最早者可持锁。
func (i *PipelineServiceImpl) ensureSoleAdmissionHolder(ctx context.Context, p *pipeline.PipelineTask) (sole bool, winner *pipeline.PipelineTask, err error) {
	if p == nil || strings.TrimSpace(p.AdmissionKey) == "" {
		return true, p, nil
	}
	holders, err := i.listAdmissionHolders(ctx, p.Namespace, p.AdmissionKey, "")
	if err != nil {
		return false, nil, err
	}
	if len(holders) == 0 {
		return true, p, nil
	}
	winner = holders[0]
	if winner.Id == p.Id {
		return true, winner, nil
	}
	return false, winner, nil
}

func (i *PipelineServiceImpl) peekAdmissionWaitHead(ctx context.Context, admissionKey string) (*pipeline.PipelineTask, error) {
	key := strings.TrimSpace(admissionKey)
	if key == "" {
		return nil, nil
	}
	head := &pipeline.PipelineTask{}
	err := datasource.DBFromCtx(ctx).
		Where("admission_key = ? AND admission_state = ? AND status = ?",
			key, pipeline.ADMISSION_STATE_WAITING, pipeline.STATUS_PENDDING).
		Order("admission_enqueued_at ASC, id ASC").
		Take(head).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	head.InitEmbeddedFields()
	return head, nil
}

func (i *PipelineServiceImpl) countAdmissionWaiting(ctx context.Context, nsName, admissionKey string) (int64, error) {
	ns := strings.TrimSpace(nsName)
	if ns == "" {
		ns = namespace.DEFAULT_NS_NAME
	}
	var n int64
	err := datasource.DBFromCtx(ctx).Model(&pipeline.PipelineTask{}).
		Where("namespace = ? AND admission_key = ? AND admission_state = ? AND status = ?",
			ns, strings.TrimSpace(admissionKey), pipeline.ADMISSION_STATE_WAITING, pipeline.STATUS_PENDDING).
		Count(&n).Error
	return n, err
}

func (i *PipelineServiceImpl) countAdmissionWaitingNS(ctx context.Context, nsName string) (int64, error) {
	ns := strings.TrimSpace(nsName)
	if ns == "" {
		ns = namespace.DEFAULT_NS_NAME
	}
	var n int64
	err := datasource.DBFromCtx(ctx).Model(&pipeline.PipelineTask{}).
		Where("namespace = ? AND admission_state = ? AND status = ?",
			ns, pipeline.ADMISSION_STATE_WAITING, pipeline.STATUS_PENDDING).
		Count(&n).Error
	return n, err
}

func (i *PipelineServiceImpl) countAdmissionWaitingGlobal(ctx context.Context) (int64, error) {
	var n int64
	err := datasource.DBFromCtx(ctx).Model(&pipeline.PipelineTask{}).
		Where("admission_state = ? AND status = ?",
			pipeline.ADMISSION_STATE_WAITING, pipeline.STATUS_PENDDING).
		Count(&n).Error
	return n, err
}

func (i *PipelineServiceImpl) rollbackNewRun(ctx context.Context, p *pipeline.PipelineTask) {
	if p == nil || strings.TrimSpace(p.Id) == "" {
		return
	}
	db := datasource.DBFromCtx(ctx)
	_ = db.Where("pipeline_task_id = ?", p.Id).Delete(&task.Task{}).Error
	_ = db.Where("id = ?", p.Id).Delete(&pipeline.PipelineTask{}).Error
}

// enqueueAdmissionWait 有界入队：预检 → 落库 → 入队后调和（防并发穿透）。
func (i *PipelineServiceImpl) enqueueAdmissionWait(ctx context.Context, p *pipeline.PipelineTask, holderID string) (*pipeline.PipelineTask, error) {
	if err := i.applyAdmissionCoalesce(ctx, p); err != nil {
		return nil, err
	}
	nKey, err := i.countAdmissionWaiting(ctx, p.Namespace, p.AdmissionKey)
	if err != nil {
		return nil, err
	}
	if int(nKey) >= i.maxWaitingPerKey(p.RunPipelineRequest) {
		pipeline.ObserveAdmissionReject(pipeline.AdmissionRejectQueueFull)
		pipeline.RecordAdmissionLifecycle(ctx, pipeline.AdmissionEventQueueFull, p, "同资源组准入等待已满")
		return nil, pipeline.NewAdmissionQueueFull("%s: 同资源组准入等待已满（%d）", pipeline.CodeAdmissionQueueFull, i.maxWaitingPerKey(p.RunPipelineRequest))
	}
	nNS, err := i.countAdmissionWaitingNS(ctx, p.Namespace)
	if err != nil {
		return nil, err
	}
	if int(nNS) >= i.maxWaitingPerNS() {
		pipeline.ObserveAdmissionReject(pipeline.AdmissionRejectQueueFull)
		pipeline.RecordAdmissionLifecycle(ctx, pipeline.AdmissionEventQueueFull, p, "空间准入等待已满")
		return nil, pipeline.NewAdmissionQueueFull("%s: 空间准入等待已满（%d）", pipeline.CodeAdmissionQueueFull, i.maxWaitingPerNS())
	}
	nGlobal, err := i.countAdmissionWaitingGlobal(ctx)
	if err != nil {
		return nil, err
	}
	if int(nGlobal) >= i.maxWaitingGlobal() {
		pipeline.ObserveAdmissionReject(pipeline.AdmissionRejectQueueFull)
		pipeline.RecordAdmissionLifecycle(ctx, pipeline.AdmissionEventQueueFull, p, "平台准入等待已满")
		return nil, pipeline.NewAdmissionQueueFull("%s: 平台准入等待已满（%d）", pipeline.CodeAdmissionQueueFull, i.maxWaitingGlobal())
	}
	if err := i.persistAdmissionWait(ctx, p, holderID); err != nil {
		return nil, err
	}
	if err := i.reconcileAdmissionWaitAfterEnqueue(ctx, p); err != nil {
		return nil, err
	}
	return p, nil
}

// persistAdmissionWait 写入等待行：不 MarkedRunning、不创建步骤行。
func (i *PipelineServiceImpl) persistAdmissionWait(ctx context.Context, p *pipeline.PipelineTask, holderID string) error {
	now := time.Now()
	deadline := now.Add(i.admissionWaitDuration(p.RunPipelineRequest))
	p.Status = pipeline.STATUS_PENDDING
	p.AdmissionState = pipeline.ADMISSION_STATE_WAITING
	p.AdmissionEnqueuedAt = &now
	p.AdmissionDeadline = &deadline
	p.AdmissionWaitsOn = strings.TrimSpace(holderID)
	p.Message = "等待资源组：上一趟运行未结束"
	p.EndAt = nil
	// 快照 DAG，获锁后再落 devops_tasks
	p.TasksSnapshot = p.Tasks
	db := datasource.DBFromCtx(ctx)
	if err := db.Omit("Tasks").Create(p).Error; err != nil {
		return err
	}
	pipeline.ObserveAdmissionEnqueue()
	pipeline.RecordAdmissionLifecycle(ctx, pipeline.AdmissionEventEnqueue, p, "进入准入等待")
	return nil
}

// fillAdmissionQueuePosition 同 key waiting 中的 1-based 排位（近似，可接受）。
func (i *PipelineServiceImpl) fillAdmissionQueuePosition(ctx context.Context, p *pipeline.PipelineTask) error {
	if p == nil || pipeline.NormalizeAdmissionState(p.AdmissionState) != pipeline.ADMISSION_STATE_WAITING {
		return nil
	}
	key := strings.TrimSpace(p.AdmissionKey)
	if key == "" {
		return nil
	}
	var ahead int64
	q := datasource.DBFromCtx(ctx).Model(&pipeline.PipelineTask{}).
		Where("admission_key = ? AND admission_state = ? AND status = ?",
			key, pipeline.ADMISSION_STATE_WAITING, pipeline.STATUS_PENDDING).
		Where("id <> ?", p.Id)
	if p.AdmissionEnqueuedAt != nil {
		q = q.Where(
			"(admission_enqueued_at < ?) OR (admission_enqueued_at = ? AND id < ?)",
			*p.AdmissionEnqueuedAt, *p.AdmissionEnqueuedAt, p.Id,
		)
	} else {
		q = q.Where("id < ?", p.Id)
	}
	if err := q.Count(&ahead).Error; err != nil {
		return err
	}
	p.AdmissionQueuePosition = int(ahead) + 1
	return nil
}

// KickOrphanAdmissionWaits 无持锁仍有 waiting → 补 Kick（崩溃未 Kick 自愈）。
func (i *PipelineServiceImpl) KickOrphanAdmissionWaits(ctx context.Context, batch int) (int, error) {
	if batch <= 0 {
		batch = 50
	}
	var keys []string
	err := datasource.DBFromCtx(ctx).Model(&pipeline.PipelineTask{}).
		Where("admission_state = ? AND status = ? AND admission_key <> '' AND admission_key IS NOT NULL",
			pipeline.ADMISSION_STATE_WAITING, pipeline.STATUS_PENDDING).
		Distinct("admission_key").
		Limit(batch).
		Pluck("admission_key", &keys).Error
	if err != nil {
		return 0, err
	}
	n := 0
	for _, key := range keys {
		key = strings.TrimSpace(key)
		if key == "" {
			continue
		}
		holder, err := i.activeHolderRun(ctx, "", key, "")
		if err != nil {
			return n, err
		}
		if holder != nil {
			continue
		}
		i.KickAdmissionWait(ctx, key)
		n++
	}
	return n, nil
}

// DescribeAdmissionStats 空间准入观测。
func (i *PipelineServiceImpl) DescribeAdmissionStats(ctx context.Context, nsName string) (*pipeline.AdmissionStats, error) {
	ns := strings.TrimSpace(nsName)
	if ns == "" {
		ns = namespace.DEFAULT_NS_NAME
	}
	waiting, err := i.countAdmissionWaitingNS(ctx, ns)
	if err != nil {
		return nil, err
	}
	var holding int64
	err = datasource.DBFromCtx(ctx).Model(&pipeline.PipelineTask{}).
		Where("namespace = ? AND status IN ?", ns, templateBusyStatuses).
		Where("admission_state IS NULL OR admission_state = '' OR admission_state IN ?", []pipeline.ADMISSION_STATE{
			pipeline.ADMISSION_STATE_ACQUIRED,
			pipeline.ADMISSION_STATE_MATERIALIZING,
			pipeline.ADMISSION_STATE_NONE,
		}).
		Where("admission_state IS NULL OR admission_state <> ?", pipeline.ADMISSION_STATE_WAITING).
		Count(&holding).Error
	if err != nil {
		return nil, err
	}
	pipeline.NoteAdmissionWaitingDepth(ns, waiting)
	capNS := i.maxWaitingPerNS()
	return &pipeline.AdmissionStats{
		Namespace:              ns,
		WaitingDepth:           waiting,
		HoldingCount:           holding,
		WaitingNearCap:         waiting*5 >= int64(capNS)*4, // ≥80%
		MaxWaitingPerNamespace: capNS,
		Process:                pipeline.SnapshotAdmissionMetrics(),
	}, nil
}

// ListNamespacesNearAdmissionCap 扫描有 waiting 的空间，返回接近 cap 的统计。
func (i *PipelineServiceImpl) ListNamespacesNearAdmissionCap(ctx context.Context, limit int) ([]*pipeline.AdmissionStats, error) {
	if limit <= 0 {
		limit = 50
	}
	type row struct {
		Namespace string
		Cnt       int64
	}
	var rows []row
	err := datasource.DBFromCtx(ctx).Model(&pipeline.PipelineTask{}).
		Select("namespace, count(*) as cnt").
		Where("admission_state = ? AND status = ?", pipeline.ADMISSION_STATE_WAITING, pipeline.STATUS_PENDDING).
		Group("namespace").
		Having("count(*) > 0").
		Order("cnt DESC").
		Limit(limit * 2).
		Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	capNS := i.maxWaitingPerNS()
	out := make([]*pipeline.AdmissionStats, 0, limit)
	for _, r := range rows {
		if r.Cnt*5 < int64(capNS)*4 {
			continue
		}
		st, err := i.DescribeAdmissionStats(ctx, r.Namespace)
		if err != nil {
			continue
		}
		out = append(out, st)
		if len(out) >= limit {
			break
		}
	}
	return out, nil
}

// demoteAcquiredToWaiting 抢锁竞态失败且策略为 queue：降级为排队，不丢请求。
func (i *PipelineServiceImpl) demoteAcquiredToWaiting(ctx context.Context, p *pipeline.PipelineTask, holderID string) (*pipeline.PipelineTask, error) {
	if p == nil {
		return nil, exception.NewBadRequest("pipeline task required")
	}
	db := datasource.DBFromCtx(ctx)
	_ = db.Where("pipeline_task_id = ?", p.Id).Delete(&task.Task{}).Error

	now := time.Now()
	deadline := now.Add(i.admissionWaitDuration(p.RunPipelineRequest))
	p.Status = pipeline.STATUS_PENDDING
	p.AdmissionState = pipeline.ADMISSION_STATE_WAITING
	p.AdmissionEnqueuedAt = &now
	p.AdmissionDeadline = &deadline
	p.AdmissionWaitsOn = strings.TrimSpace(holderID)
	p.Message = "等待资源组：上一趟运行未结束"
	p.EndAt = nil
	p.CurrentRunningTaskIds = []string{}
	p.CurrentAuditTaskIds = []string{}
	if len(p.TasksSnapshot) == 0 && len(p.Tasks) > 0 {
		p.TasksSnapshot = p.Tasks
	}
	if err := db.Omit("Tasks").Save(p).Error; err != nil {
		return nil, err
	}
	pipeline.ObserveAdmissionEnqueue()
	pipeline.RecordAdmissionLifecycle(ctx, pipeline.AdmissionEventEnqueue, p, "竞态降级进入准入等待")
	if err := i.reconcileAdmissionWaitAfterEnqueue(ctx, p); err != nil {
		return nil, err
	}
	return p, nil
}

// applyAdmissionCoalesce 入队前尽力合并（缩小窗口；最终以 reconcile 为准）。
func (i *PipelineServiceImpl) applyAdmissionCoalesce(ctx context.Context, p *pipeline.PipelineTask) error {
	if p == nil {
		return nil
	}
	policy := pipeline.NormalizeCoalescePolicy(p.CoalescePolicy)
	if policy == pipeline.COALESCE_NONE {
		return nil
	}
	fp := strings.TrimSpace(p.AdmissionFingerprint)
	key := strings.TrimSpace(p.AdmissionKey)
	if fp == "" || key == "" {
		return nil
	}
	existing, err := i.listWaitingByFingerprint(ctx, p.Namespace, key, fp, p.Id)
	if err != nil {
		return err
	}
	if len(existing) == 0 {
		return nil
	}
	switch policy {
	case pipeline.COALESCE_SAME_FINGERPRINT:
		id := existing[0].Id
		pipeline.ObserveAdmissionReject(pipeline.AdmissionRejectCoalesced)
		return exception.NewConflict("%s: 同指纹已有准入等待 %s", pipeline.CodeAdmissionCoalesced, id)
	case pipeline.COALESCE_KEEP_LATEST:
		for _, old := range existing {
			if old == nil {
				continue
			}
			if err := i.cancelWaitingCoalesced(ctx, old); err != nil {
				return err
			}
		}
		return nil
	default:
		return nil
	}
}

// reconcileAdmissionWaitAfterEnqueue 入队后决胜：深度超限自退；同指纹并发插入收口。
func (i *PipelineServiceImpl) reconcileAdmissionWaitAfterEnqueue(ctx context.Context, p *pipeline.PipelineTask) error {
	if p == nil {
		return nil
	}
	nKey, err := i.countAdmissionWaiting(ctx, p.Namespace, p.AdmissionKey)
	if err != nil {
		return err
	}
	if int(nKey) > i.maxWaitingPerKey(p.RunPipelineRequest) {
		_ = i.failWaitingSelf(ctx, p, pipeline.CodeAdmissionQueueFull+": 同资源组准入等待已满（并发收口）")
		pipeline.ObserveAdmissionReject(pipeline.AdmissionRejectQueueFull)
		pipeline.RecordAdmissionLifecycle(ctx, pipeline.AdmissionEventQueueFull, p, "同资源组准入等待已满（并发收口）")
		return pipeline.NewAdmissionQueueFull("%s: 同资源组准入等待已满（%d）", pipeline.CodeAdmissionQueueFull, i.maxWaitingPerKey(p.RunPipelineRequest))
	}
	nNS, err := i.countAdmissionWaitingNS(ctx, p.Namespace)
	if err != nil {
		return err
	}
	if int(nNS) > i.maxWaitingPerNS() {
		_ = i.failWaitingSelf(ctx, p, pipeline.CodeAdmissionQueueFull+": 空间准入等待已满（并发收口）")
		pipeline.ObserveAdmissionReject(pipeline.AdmissionRejectQueueFull)
		pipeline.RecordAdmissionLifecycle(ctx, pipeline.AdmissionEventQueueFull, p, "空间准入等待已满（并发收口）")
		return pipeline.NewAdmissionQueueFull("%s: 空间准入等待已满（%d）", pipeline.CodeAdmissionQueueFull, i.maxWaitingPerNS())
	}
	nGlobal, err := i.countAdmissionWaitingGlobal(ctx)
	if err != nil {
		return err
	}
	if int(nGlobal) > i.maxWaitingGlobal() {
		_ = i.failWaitingSelf(ctx, p, pipeline.CodeAdmissionQueueFull+": 平台准入等待已满（并发收口）")
		pipeline.ObserveAdmissionReject(pipeline.AdmissionRejectQueueFull)
		pipeline.RecordAdmissionLifecycle(ctx, pipeline.AdmissionEventQueueFull, p, "平台准入等待已满（并发收口）")
		return pipeline.NewAdmissionQueueFull("%s: 平台准入等待已满（%d）", pipeline.CodeAdmissionQueueFull, i.maxWaitingGlobal())
	}

	policy := pipeline.NormalizeCoalescePolicy(p.CoalescePolicy)
	fp := strings.TrimSpace(p.AdmissionFingerprint)
	key := strings.TrimSpace(p.AdmissionKey)
	if policy == pipeline.COALESCE_NONE || fp == "" || key == "" {
		return nil
	}
	peers, err := i.listWaitingByFingerprint(ctx, p.Namespace, key, fp, "")
	if err != nil {
		return err
	}
	if len(peers) <= 1 {
		return nil
	}
	switch policy {
	case pipeline.COALESCE_SAME_FINGERPRINT:
		// 保留最早；其余（含自己若非最早）取消
		keeper := peers[0]
		if keeper.Id != p.Id {
			_ = i.cancelWaitingCoalesced(ctx, p)
			pipeline.ObserveAdmissionReject(pipeline.AdmissionRejectCoalesced)
			return exception.NewConflict("%s: 同指纹已有准入等待 %s", pipeline.CodeAdmissionCoalesced, keeper.Id)
		}
		for _, peer := range peers[1:] {
			_ = i.cancelWaitingCoalesced(ctx, peer)
		}
		return nil
	case pipeline.COALESCE_KEEP_LATEST:
		keeper := peers[0]
		for _, peer := range peers {
			if peer == nil {
				continue
			}
			if admissionEnqueuedAfter(peer, keeper) {
				keeper = peer
			}
		}
		if keeper.Id != p.Id {
			_ = i.cancelWaitingCoalesced(ctx, p)
			pipeline.ObserveAdmissionReject(pipeline.AdmissionRejectCoalesced)
			return exception.NewConflict("%s: 已被更新的同指纹等待 %s 替换", pipeline.CodeAdmissionCoalesced, keeper.Id)
		}
		for _, peer := range peers {
			if peer == nil || peer.Id == p.Id {
				continue
			}
			_ = i.cancelWaitingCoalesced(ctx, peer)
		}
		return nil
	default:
		return nil
	}
}

func admissionEnqueuedAfter(a, b *pipeline.PipelineTask) bool {
	if a == nil {
		return false
	}
	if b == nil {
		return true
	}
	at, bt := a.AdmissionEnqueuedAt, b.AdmissionEnqueuedAt
	switch {
	case at == nil && bt == nil:
		return a.Id > b.Id
	case at == nil:
		return false
	case bt == nil:
		return true
	case at.After(*bt):
		return true
	case at.Equal(*bt):
		return a.Id > b.Id
	default:
		return false
	}
}

func (i *PipelineServiceImpl) listWaitingByFingerprint(ctx context.Context, ns, admissionKey, fingerprint, excludeID string) ([]*pipeline.PipelineTask, error) {
	var rows []*pipeline.PipelineTask
	q := datasource.DBFromCtx(ctx).
		Where("namespace = ? AND admission_key = ? AND admission_fingerprint = ? AND admission_state = ? AND status = ?",
			ns, admissionKey, fingerprint, pipeline.ADMISSION_STATE_WAITING, pipeline.STATUS_PENDDING)
	if id := strings.TrimSpace(excludeID); id != "" {
		q = q.Where("id <> ?", id)
	}
	if err := q.Order("admission_enqueued_at ASC, id ASC").Find(&rows).Error; err != nil {
		return nil, err
	}
	for _, r := range rows {
		if r != nil {
			r.InitEmbeddedFields()
		}
	}
	return rows, nil
}

func (i *PipelineServiceImpl) cancelWaitingCoalesced(ctx context.Context, p *pipeline.PipelineTask) error {
	if p == nil || strings.TrimSpace(p.Id) == "" {
		return nil
	}
	now := time.Now()
	msg := pipeline.CodeAdmissionCoalesced + ": 被更新的同指纹等待替换"
	res := datasource.DBFromCtx(ctx).Model(&pipeline.PipelineTask{}).
		Where("id = ? AND admission_state = ? AND status = ?",
			p.Id, pipeline.ADMISSION_STATE_WAITING, pipeline.STATUS_PENDDING).
		Updates(map[string]any{
			"status":             pipeline.STATUS_CANCELED,
			"admission_state":    pipeline.ADMISSION_STATE_NONE,
			"admission_waits_on": "",
			"message":            msg,
			"end_at":             &now,
		})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected > 0 {
		pipeline.ObserveAdmissionReject(pipeline.AdmissionRejectCoalesced)
		p.Status = pipeline.STATUS_CANCELED
		p.AdmissionState = pipeline.ADMISSION_STATE_NONE
		p.Message = msg
		pipeline.RecordAdmissionLifecycle(ctx, pipeline.AdmissionEventCoalesced, p, msg)
	}
	return nil
}

func (i *PipelineServiceImpl) failWaitingSelf(ctx context.Context, p *pipeline.PipelineTask, msg string) error {
	if p == nil || strings.TrimSpace(p.Id) == "" {
		return nil
	}
	now := time.Now()
	res := datasource.DBFromCtx(ctx).Model(&pipeline.PipelineTask{}).
		Where("id = ? AND admission_state = ? AND status = ?",
			p.Id, pipeline.ADMISSION_STATE_WAITING, pipeline.STATUS_PENDDING).
		Updates(map[string]any{
			"status":          pipeline.STATUS_FAILED,
			"admission_state": pipeline.ADMISSION_STATE_NONE,
			"message":        msg,
			"end_at":          &now,
		})
	if res.Error != nil {
		return res.Error
	}
	p.Status = pipeline.STATUS_FAILED
	p.AdmissionState = pipeline.ADMISSION_STATE_NONE
	p.Message = msg
	p.EndAt = &now
	return nil
}

// replaceAdmissionHolder 取消同 key 持锁运行（不 Kick，避免 waiting 抢跑），本请求立即获锁。
func (i *PipelineServiceImpl) replaceAdmissionHolder(ctx context.Context, p *pipeline.PipelineTask, holder *pipeline.PipelineTask) (*pipeline.PipelineTask, error) {
	if p == nil || holder == nil {
		return nil, exception.NewBadRequest("replace requires holder")
	}
	full, err := i.loadPipelineWithTasks(ctx, holder.Id, holder.Namespace)
	if err != nil {
		return nil, err
	}
	if !pipeline.AllowReplaceAfterGate(p.ReplaceAfterGate) && holderHasManualGate(full) {
		return i.enqueueAdmissionWait(ctx, p, full.Id)
	}

	holders, err := i.listAdmissionHolders(ctx, p.Namespace, p.AdmissionKey, "")
	if err != nil {
		return nil, err
	}
	if len(holders) == 0 {
		holders = []*pipeline.PipelineTask{full}
	}
	reason := pipeline.CodeAdmissionReplaced + ": 被新的同资源组运行替换"
	for _, h := range holders {
		if h == nil || strings.TrimSpace(h.Id) == "" {
			continue
		}
		cur, err := i.loadPipelineWithTasks(ctx, h.Id, h.Namespace)
		if err != nil {
			return nil, err
		}
		if cur.IsComplete() {
			continue
		}
		// skipKick：防止 Kick 把 waiting 晋升到与本 replace 抢锁
		if err := i.stopPipelineTasks(ctx, cur, reason, true, false, true); err != nil {
			return nil, err
		}
		pipeline.ObserveAdmissionReject(pipeline.AdmissionRejectReplaced)
		pipeline.RecordAdmissionLifecycle(ctx, pipeline.AdmissionEventReplaced, cur, reason)
	}

	p.AdmissionState = pipeline.ADMISSION_STATE_MATERIALIZING
	return i.startPipelineAcquired(ctx, p)
}

func holderHasManualGate(p *pipeline.PipelineTask) bool {
	if p == nil {
		return false
	}
	p.InitEmbeddedFields()
	if len(p.CurrentAuditTaskIds) > 0 {
		return true
	}
	for _, t := range p.Tasks {
		if t != nil && t.Status == task.STATUS_PENDING_AUDIT {
			return true
		}
	}
	return false
}

// materializeAndStart 获锁后：先落步骤（仍 materializing），再 acquired + Advance。
// 禁止先 MarkedRunning 再写步骤，避免崩溃后 Reconcile 空 DAG 假成功。
func (i *PipelineServiceImpl) materializeAndStart(ctx context.Context, p *pipeline.PipelineTask) error {
	if p == nil {
		return exception.NewBadRequest("pipeline task required")
	}
	p.InitEmbeddedFields()
	if len(p.Tasks) == 0 && len(p.TasksSnapshot) > 0 {
		p.Tasks = p.TasksSnapshot
	}
	hasTask := false
	for _, t := range p.Tasks {
		if t != nil {
			hasTask = true
			break
		}
	}
	if !hasTask {
		return i.failMaterializingEmptyDAG(ctx, p)
	}
	p.GenTaskID()

	db := datasource.DBFromCtx(ctx)
	// 仍保持 materializing + pending，直到步骤全部落库
	p.AdmissionState = pipeline.ADMISSION_STATE_MATERIALIZING
	p.Status = pipeline.STATUS_PENDDING
	p.AdmissionWaitsOn = ""
	p.Message = "获锁落步骤中"
	if err := db.Omit("Tasks").Save(p).Error; err != nil {
		return err
	}
	for _, t := range p.Tasks {
		if t == nil {
			continue
		}
		t.InitEmbeddedFields()
		t.Status = task.STATUS_PENDDING
		t.PipelineTaskId = p.Id
		if err := db.Clauses(clause.OnConflict{DoNothing: true}).Create(t).Error; err != nil {
			return err
		}
	}
	_ = db.Model(p).Update("tasks_snapshot", nil).Error
	p.TasksSnapshot = nil

	p.AdmissionState = pipeline.ADMISSION_STATE_ACQUIRED
	p.MarkedRunning()
	p.Message = ""
	if p.AdmissionEnqueuedAt != nil {
		pipeline.ObserveAdmissionAcquire(time.Since(*p.AdmissionEnqueuedAt))
	} else {
		pipeline.ObserveAdmissionAcquire(0)
	}
	if err := db.Omit("Tasks").Save(p).Error; err != nil {
		return err
	}

	pipeline.RecordAdmissionLifecycle(ctx, pipeline.AdmissionEventAcquire, p, "准入获锁并落步骤")

	if i.orch != nil {
		if err := i.orch.Advance(ctx, p); err != nil {
			if i.log != nil {
				i.log.Error().Err(err).Str("pipeline_task_id", p.Id).Msg("advance after admission acquire failed")
			}
			return err
		}
	}
	return nil
}

func (i *PipelineServiceImpl) failMaterializingEmptyDAG(ctx context.Context, p *pipeline.PipelineTask) error {
	if p == nil {
		return exception.NewBadRequest("pipeline task required")
	}
	msg := pipeline.CodeAdmissionEmptyDAG + ": 获锁后无步骤可执行"
	end := time.Now()
	key := strings.TrimSpace(p.AdmissionKey)
	res := datasource.DBFromCtx(ctx).Model(&pipeline.PipelineTask{}).
		Where("id = ? AND status IN ?", p.Id, templateBusyStatuses).
		Updates(map[string]any{
			"status":          pipeline.STATUS_FAILED,
			"admission_state": pipeline.ADMISSION_STATE_NONE,
			"message":         msg,
			"end_at":          &end,
			"tasks_snapshot":  nil,
		})
	if res.Error != nil {
		return res.Error
	}
	p.Status = pipeline.STATUS_FAILED
	p.AdmissionState = pipeline.ADMISSION_STATE_NONE
	p.Message = msg
	pipeline.RecordAdmissionLifecycle(ctx, pipeline.AdmissionEventEmptyDAG, p, msg)
	if key != "" {
		i.KickAdmissionWait(ctx, key)
	}
	return exception.NewInternalServerError("%s", msg)
}

// KickAdmissionWait 持锁释放后唤醒队首。
// 调用方 ctx 已绑事务/DB（单测、同请求）时同步晋升；否则用全局 DB 异步 Kick，避免拖住调用方事务。
func (i *PipelineServiceImpl) KickAdmissionWait(ctx context.Context, admissionKey string) {
	key := strings.TrimSpace(admissionKey)
	if key == "" {
		return
	}
	if tx := datasource.GetTransactionFromCtx(ctx); tx != nil {
		if err := i.tryPromoteAdmissionHead(ctx, key); err != nil && i.log != nil {
			i.log.Warn().Err(err).Str("admission_key", key).Msg("KickAdmissionWait promote failed")
		}
		return
	}
	if datasource.DB() == nil {
		return
	}
	go func() {
		c, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		if err := i.tryPromoteAdmissionHead(c, key); err != nil && i.log != nil {
			i.log.Warn().Err(err).Str("admission_key", key).Msg("KickAdmissionWait promote failed")
		}
	}()
}

func (i *PipelineServiceImpl) tryPromoteAdmissionHead(ctx context.Context, admissionKey string) error {
	key := strings.TrimSpace(admissionKey)
	if key == "" {
		return nil
	}
	// 仍有 holder 则不晋升
	holder, err := i.activeHolderRun(ctx, "", key, "")
	if err != nil {
		return err
	}
	if holder != nil {
		return nil
	}

	db := datasource.DBFromCtx(ctx)
	head := &pipeline.PipelineTask{}
	err = db.Where("admission_key = ? AND admission_state = ? AND status = ?",
		key, pipeline.ADMISSION_STATE_WAITING, pipeline.STATUS_PENDDING).
		Order("admission_enqueued_at ASC, id ASC").
		Take(head).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil
		}
		return err
	}
	head.InitEmbeddedFields()

	// CAS waiting → materializing（获锁落 DAG 窗口；Reconcile 不得 Advance）
	nowMat := time.Now()
	res := db.Model(&pipeline.PipelineTask{}).
		Where("id = ? AND admission_state = ?", head.Id, pipeline.ADMISSION_STATE_WAITING).
		Updates(map[string]any{
			"admission_state": pipeline.ADMISSION_STATE_MATERIALIZING,
			"message":         "获锁落步骤中",
			"update_at":       &nowMat, // FailStuckMaterializing 按进入 materializing 的时间计龄
		})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return nil
	}
	head.AdmissionState = pipeline.ADMISSION_STATE_MATERIALIZING
	head.UpdateAt = &nowMat

	// 再确认唯一持锁（防与新请求抢锁并发）
	sole, winner, err := i.ensureSoleAdmissionHolder(ctx, head)
	if err != nil {
		return err
	}
	if !sole {
		hid := ""
		if winner != nil {
			hid = winner.Id
		}
		_ = db.Model(head).Updates(map[string]any{
			"admission_state":  pipeline.ADMISSION_STATE_WAITING,
			"admission_waits_on": hid,
			"message":        "等待资源组：上一趟运行未结束",
		})
		return nil
	}

	p := head
	if len(p.TasksSnapshot) > 0 {
		p.Tasks = p.TasksSnapshot
	}
	return i.materializeAndStart(ctx, p)
}

// FailAdmissionWaitTimeouts 准入等待超时收口。
func (i *PipelineServiceImpl) FailAdmissionWaitTimeouts(ctx context.Context, batch int) (int, error) {
	if batch <= 0 {
		batch = 50
	}
	now := time.Now()
	var rows []*pipeline.PipelineTask
	err := datasource.DBFromCtx(ctx).
		Where("admission_state = ? AND status = ? AND admission_deadline IS NOT NULL AND admission_deadline <= ?",
			pipeline.ADMISSION_STATE_WAITING, pipeline.STATUS_PENDDING, now).
		Order("admission_deadline ASC").
		Limit(batch).
		Find(&rows).Error
	if err != nil {
		return 0, err
	}
	n := 0
	for _, p := range rows {
		if p == nil {
			continue
		}
		msg := pipeline.CodeAdmissionWaitTimeout + ": 准入等待超时"
		end := time.Now()
		res := datasource.DBFromCtx(ctx).Model(&pipeline.PipelineTask{}).
			Where("id = ? AND admission_state = ? AND status = ?",
				p.Id, pipeline.ADMISSION_STATE_WAITING, pipeline.STATUS_PENDDING).
			Updates(map[string]any{
				"status":          pipeline.STATUS_FAILED,
				"admission_state": pipeline.ADMISSION_STATE_NONE,
				"message":        msg,
				"end_at":          &end,
			})
		if res.Error != nil {
			if i.log != nil {
				i.log.Warn().Err(res.Error).Str("id", p.Id).Msg("fail admission wait timeout save")
			}
			continue
		}
		if res.RowsAffected == 0 {
			continue
		}
		pipeline.ObserveAdmissionReject(pipeline.AdmissionRejectTimeout)
		p.AdmissionState = pipeline.ADMISSION_STATE_NONE
		p.Status = pipeline.STATUS_FAILED
		p.Message = msg
		pipeline.RecordAdmissionLifecycle(ctx, pipeline.AdmissionEventWaitTimeout, p, msg)
		n++
		i.KickAdmissionWait(ctx, p.AdmissionKey)
	}
	return n, nil
}

const stuckMaterializingAge = 5 * time.Minute

// FailStuckMaterializing 收口卡死的 materializing（崩溃半成品；timeout_second=0 也会卡死）。
func (i *PipelineServiceImpl) FailStuckMaterializing(ctx context.Context, batch int) (int, error) {
	if batch <= 0 {
		batch = 50
	}
	cutoff := time.Now().Add(-stuckMaterializingAge)
	var rows []*pipeline.PipelineTask
	err := datasource.DBFromCtx(ctx).
		Where("admission_state = ? AND status IN ?",
			pipeline.ADMISSION_STATE_MATERIALIZING, templateBusyStatuses).
		Where("update_at IS NOT NULL AND update_at <= ?", cutoff).
		Order("update_at ASC").
		Limit(batch).
		Find(&rows).Error
	if err != nil {
		return 0, err
	}
	n := 0
	for _, row := range rows {
		if row == nil {
			continue
		}
		p, err := i.loadPipelineWithTasks(ctx, row.Id, "")
		if err != nil || p == nil || p.IsComplete() {
			continue
		}
		if pipeline.NormalizeAdmissionState(p.AdmissionState) != pipeline.ADMISSION_STATE_MATERIALIZING {
			continue
		}
		// 已有步骤则只补 acquired，交给 Reconcile/Advance
		hasTask := false
		for _, t := range p.Tasks {
			if t != nil {
				hasTask = true
				break
			}
		}
		if hasTask {
			_ = datasource.DBFromCtx(ctx).Model(p).Updates(map[string]any{
				"admission_state": pipeline.ADMISSION_STATE_ACQUIRED,
				"message":         "",
			})
			continue
		}
		reason := pipeline.CodeAdmissionEmptyDAG + ": materializing 超时未落步骤"
		if err := i.stopPipelineTasks(ctx, p, reason, false, true, false); err != nil {
			if i.log != nil {
				i.log.Warn().Err(err).Str("id", p.Id).Msg("fail stuck materializing")
			}
			continue
		}
		pipeline.RecordAdmissionLifecycle(ctx, pipeline.AdmissionEventEmptyDAG, p, reason)
		n++
	}
	return n, nil
}

const longHoldWarnAge = 30 * time.Minute

// WarnLongAdmissionHolders 持锁过久告警（不杀进程；§10）。
func (i *PipelineServiceImpl) WarnLongAdmissionHolders(ctx context.Context, batch int) (int, error) {
	if batch <= 0 {
		batch = 50
	}
	cutoff := time.Now().Add(-longHoldWarnAge)
	var rows []*pipeline.PipelineTask
	err := datasource.DBFromCtx(ctx).Model(&pipeline.PipelineTask{}).
		Where("status IN ?", templateBusyStatuses).
		Where("admission_state IS NULL OR admission_state = '' OR admission_state IN ?", []pipeline.ADMISSION_STATE{
			pipeline.ADMISSION_STATE_ACQUIRED,
			pipeline.ADMISSION_STATE_MATERIALIZING,
			pipeline.ADMISSION_STATE_NONE,
		}).
		Where("admission_state IS NULL OR admission_state <> ?", pipeline.ADMISSION_STATE_WAITING).
		Where("start_at IS NOT NULL AND start_at <= ?", cutoff).
		Order("start_at ASC").
		Limit(batch).
		Find(&rows).Error
	if err != nil {
		return 0, err
	}
	n := 0
	for _, p := range rows {
		if p == nil || i.log == nil {
			continue
		}
		i.log.Warn().
			Str("namespace", p.Namespace).
			Str("pipeline_task_id", p.Id).
			Str("admission_key", p.AdmissionKey).
			Str("admission_state", string(p.AdmissionState)).
			Time("start_at", p.StartAt).
			Msg("admission holder held too long")
		n++
	}
	return n, nil
}

// legacy: keep name used by older tests — map to admission busy on computed key.
func (i *PipelineServiceImpl) errIfTemplateBusy(ctx context.Context, nsName, templateID, group, excludeID string) error {
	key := pipeline.ComputeAdmissionKey(nsName, "", templateID, group, "")
	got, err := i.findAdmissionHolder(ctx, nsName, key, templateID, group, excludeID)
	if err != nil {
		return err
	}
	if got == nil {
		return nil
	}
	return exception.NewConflict("%s", pipeline.AdmissionBusyMessage("", got.Id))
}
