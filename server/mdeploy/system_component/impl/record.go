package impl

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"gorm.io/gorm"

	systemcomponent "github.com/infraboard/shipdeck/server/mdeploy/system_component"
)

// StartInstall 物化成功、真正开始部署前落一条 running 记录。
//
// 顺序很重要：**先校验入参、再落记录** —— 参数不对就失败的话不该留下安装历史，
// 否则「已安装组件」列表里会出现一堆从没装过东西的垃圾记录。
func StartInstall(ctx context.Context, in InstallTarget, comp *systemcomponent.Component, params systemcomponent.Params, contentDigest string, snapshot []systemcomponent.UnitSpec) (*systemcomponent.InstallRecord, error) {
	if comp == nil {
		return nil, fmt.Errorf("component is nil")
	}
	rec := &systemcomponent.InstallRecord{
		Id:              uuid.NewString(),
		CreateAt:        time.Now(),
		CreateBy:        operatorOr(in.Operator),
		ComponentId:     comp.Id,
		ComponentName:   comp.Name,
		Namespace:       in.Namespace,
		EnvironmentId:   in.EnvironmentId,
		TargetNamespace: strings.TrimSpace(params["namespace"]),
		Params:          map[string]string(params),
		ContentDigest:   strings.TrimSpace(contentDigest),
		Snapshot:        snapshot,
		Status:          systemcomponent.INSTALL_STATUS_RUNNING,
	}
	// 落点必须落库：安装**之后**的初始化、寻址、设施登记、回滚、周期对账
	// 都要知道"当初装到哪了"。只靠命名空间推断是 k8s 时代的假设。
	if placement, perr := systemcomponent.PlacementFromParams(params); perr == nil {
		_ = rec.SetPlacement(placement)
	}
	// 先把同一目标上残留的 running 记录收尾。
	//
	// 同一组件+环境不可能有两个安装同时在跑（单元级部署已被平台互斥拦住），
	// 所以残留的 running 只可能是「进程中断/请求被掐断」留下的。
	// 不收尾的后果（真实出现）："已安装组件"列表里永远挂着几条进行中的幽灵记录。
	if err := closeStaleInstalls(ctx, rec); err != nil {
		return nil, err
	}

	if err := datasource.DBFromCtx(ctx).Create(rec).Error; err != nil {
		return nil, fmt.Errorf("create install record: %w", err)
	}
	return rec, nil
}

// closeStaleInstalls 把同一目标上残留的 running 记录标记为失败（被新安装取代）。
func closeStaleInstalls(ctx context.Context, rec *systemcomponent.InstallRecord) error {
	now := time.Now()
	return datasource.DBFromCtx(ctx).
		Model(&systemcomponent.InstallRecord{}).
		Where("namespace = ? AND component_id = ? AND environment_id = ? AND status = ? AND id <> ?",
			rec.Namespace, rec.ComponentId, rec.EnvironmentId,
			systemcomponent.INSTALL_STATUS_RUNNING, rec.Id).
		Updates(map[string]any{
			"status":    systemcomponent.INSTALL_STATUS_FAILED,
			"message":   "已被新的安装取代（上一次安装中断，未正常收尾）",
			"update_at": &now,
		}).Error
}

// FinishInstall 写入终态与本次展开出来的单元列表。
func FinishInstall(ctx context.Context, id string, status systemcomponent.INSTALL_STATUS, message string, unitIds []string, timings ...systemcomponent.InstallTimings) error {
	if strings.TrimSpace(id) == "" {
		return nil
	}
	now := time.Now()
	// 用「结构体 + Select」而不是 map：unit_ids 是 serializer:json 列，
	// map 更新是否会走序列化在仓库里没有先例（既有 map 更新只用于标量列）。
	// Select 同时保证零值也会被写入（结构体更新默认跳过零值）。
	rec := &systemcomponent.InstallRecord{
		Status:   status,
		Message:  shortMsg(message),
		UnitIds:  unitIds,
		UpdateAt: &now,
	}
	if len(timings) > 0 {
		rec.TotalMs = timings[0].TotalMs
		rec.PhaseMs = timings[0].PhaseMs
	}
	// Select 列清单必须包含所有要写的字段：漏一个就"看起来写了、其实没落库"
	// （真实踩到：total_ms/phase_ms 加进来后忘了加进这里，记录一直是 NULL）。
	cols := []string{"status", "message", "unit_ids", "update_at"}
	if len(timings) > 0 {
		cols = append(cols, "total_ms", "phase_ms")
	}
	return datasource.DBFromCtx(ctx).
		Model(rec).
		Where("id = ?", id).
		Select(cols).
		Updates(rec).Error
}

// LinkInstallFacility 把登记出来的设施挂到安装记录上，形成「组件 ↔ 设施」的可追溯关联。
func LinkInstallFacility(ctx context.Context, id, facilityId string) error {
	if strings.TrimSpace(id) == "" || strings.TrimSpace(facilityId) == "" {
		return nil
	}
	now := time.Now()
	rec := &systemcomponent.InstallRecord{FacilityId: facilityId, UpdateAt: &now}
	return datasource.DBFromCtx(ctx).
		Model(rec).
		Where("id = ?", id).
		Select("facility_id", "update_at").
		Updates(rec).Error
}

// DescribeInstall 按 Id 取安装记录。
func DescribeInstall(ctx context.Context, id string) (*systemcomponent.InstallRecord, error) {
	out := &systemcomponent.InstallRecord{}
	err := datasource.DBFromCtx(ctx).Where("id = ?", id).First(out).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return out, nil
}

// QueryInstalls 列出某空间下的安装记录（最新在前）。
func QueryInstalls(ctx context.Context, namespace string) ([]*systemcomponent.InstallRecord, error) {
	out := []*systemcomponent.InstallRecord{}
	err := datasource.DBFromCtx(ctx).
		Where("namespace = ?", strings.TrimSpace(namespace)).
		Order("create_at desc").
		Find(&out).Error
	if err != nil {
		return nil, err
	}
	fillDrift(out)
	return out, nil
}

// fillDrift 给每条安装记录算出"与平台当前版本是否一致"。
//
// 用记录里保存的**参数快照**重算当前摘要：这样即使安装时的上下文已经不可考，
// 也能准确回答"这个网关现在落后了没有" —— 这是发现"平台升级了、网关还跑旧插件"的关键。
func fillDrift(items []*systemcomponent.InstallRecord) {
	for _, it := range items {
		if it == nil {
			continue
		}
		comp, err := systemcomponent.Describe(it.ComponentId)
		if err != nil {
			continue
		}
		current, err := systemcomponent.ContentDigest(comp, systemcomponent.Params(it.Params))
		if err != nil {
			continue
		}
		it.CurrentDigest = current
		drift := systemcomponent.EvaluateDrift(it.ContentDigest, current)
		it.Drift = &drift
	}
}

// markRollbackSource 标记这条安装记录是回滚到哪一条产生的。
func markRollbackSource(ctx context.Context, installId, fromInstallId string) error {
	now := time.Now()
	rec := &systemcomponent.InstallRecord{RollbackFromInstallId: fromInstallId, UpdateAt: &now}
	return datasource.DBFromCtx(ctx).
		Model(rec).
		Where("id = ?", installId).
		Select("rollback_from_install_id", "update_at").
		Updates(rec).Error
}

// ListAllInstalls 取出所有空间的安装记录（巡检用）。
//
// 与 QueryInstalls 的区别：不按空间过滤 —— 巡检要覆盖全部空间，
// 否则"某个空间的网关落后了"永远不会被发现。
func ListAllInstalls(ctx context.Context) ([]*systemcomponent.InstallRecord, error) {
	out := []*systemcomponent.InstallRecord{}
	err := datasource.DBFromCtx(ctx).
		Order("create_at desc").
		Limit(listAllPageSize).
		Find(&out).Error
	if err != nil {
		return nil, err
	}
	return out, nil
}

// UpdateInstallTimings 只刷新耗时字段（登记/隧道结束后再补一次）。
//
// 为什么需要：安装记录在"部署就绪"时就收尾了，而隧道与设施登记还在后面 ——
// 不补这一刀，列表里的总耗时会比响应里的小，看起来像统计错了。
func UpdateInstallTimings(ctx context.Context, id string, t systemcomponent.InstallTimings) error {
	if strings.TrimSpace(id) == "" {
		return nil
	}
	now := time.Now()
	rec := &systemcomponent.InstallRecord{TotalMs: t.TotalMs, PhaseMs: t.PhaseMs, UpdateAt: &now}
	return datasource.DBFromCtx(ctx).
		Model(rec).
		Where("id = ?", id).
		Select("total_ms", "phase_ms", "update_at").
		Updates(rec).Error
}
