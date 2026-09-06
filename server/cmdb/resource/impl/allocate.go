package impl

import (
	"context"
	"sort"
	"strings"
	"time"

	"github.com/infraboard/shipdeck/server/cmdb/resource"
	"github.com/infraboard/shipdeck/server/flow/application"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"gorm.io/gorm"
)

// allocDecision 自动分配计算结果。
type allocDecision struct {
	Mode      resource.ALLOC_MODE
	Namespace string
	Message   string
	By        string
}

// computeAutoAllocation 按规则计算自动归属（不读/不写 DB 中的 manual 状态）。
// 优先 labels.namespace；否则扫 SyncPolicy（OR）；多空间命中 → conflict。
func (i *ResourceServiceImpl) computeAutoAllocation(ctx context.Context, labels map[string]string) (*allocDecision, error) {
	if labels == nil {
		labels = map[string]string{}
	}
	if ns := strings.TrimSpace(labels[resource.LABEL_NAMESPACE]); ns != "" {
		return &allocDecision{
			Mode:      resource.ALLOC_AUTO,
			Namespace: ns,
			Message:   "标准标签 namespace",
			By:        "auto:label.namespace",
		}, nil
	}

	var policies []resource.NamespaceSyncPolicy
	if err := datasource.DBFromCtx(ctx).
		Where("enabled = ?", true).
		Find(&policies).Error; err != nil {
		return nil, err
	}

	matched := map[string]struct{}{}
	for _, p := range policies {
		if p.Matches(labels) {
			matched[p.Namespace] = struct{}{}
		}
	}
	if len(matched) == 0 {
		return &allocDecision{
			Mode:      resource.ALLOC_NONE,
			Namespace: "",
			Message:   "",
			By:        "",
		}, nil
	}
	list := make([]string, 0, len(matched))
	for ns := range matched {
		list = append(list, ns)
	}
	sort.Strings(list)
	if len(list) > 1 {
		return &allocDecision{
			Mode:      resource.ALLOC_CONFLICT,
			Namespace: "",
			Message:   "多空间候选冲突: " + strings.Join(list, ","),
			By:        "auto:sync_policy",
		}, nil
	}
	return &allocDecision{
		Mode:      resource.ALLOC_AUTO,
		Namespace: list[0],
		Message:   "空间同步策略命中",
		By:        "auto:sync_policy",
	}, nil
}

// resolveAndPersistAllocation 对资源重算自动分配并落库。
// skipManual=true 时不覆盖 manual；仍可用 decision.Message 写提示（不改 namespace）。
func (i *ResourceServiceImpl) resolveAndPersistAllocation(ctx context.Context, ins *resource.Resource, skipManual bool) error {
	if ins == nil {
		return exception.NewBadRequest("resource is required")
	}
	decision, err := i.computeAutoAllocation(ctx, ins.Labels)
	if err != nil {
		return err
	}

	now := time.Now()
	if skipManual && ins.AllocMode == resource.ALLOC_MANUAL {
		// 手动优先：不改归属；若自动侧本应冲突，仅记 message
		if decision.Mode == resource.ALLOC_CONFLICT {
			ins.AllocMessage = decision.Message + "（手动分配未覆盖）"
			ins.UpdateAt = now
			return datasource.DBFromCtx(ctx).Model(ins).
				Select("alloc_message", "update_at").
				Updates(map[string]any{
					"alloc_message": ins.AllocMessage,
					"update_at":     now,
				}).Error
		}
		return nil
	}

	applyAllocDecision(ins, decision, now)
	ins.UpdateAt = now
	return datasource.DBFromCtx(ctx).Model(ins).
		Select(
			"namespace", "alloc_mode", "alloc_message", "allocated_at", "allocated_by",
			"usage", "application_id", "application_name", "update_at",
		).
		Updates(map[string]any{
			"namespace":         ins.Namespace,
			"alloc_mode":        ins.AllocMode,
			"alloc_message":     ins.AllocMessage,
			"allocated_at":      ins.AllocatedAt,
			"allocated_by":      ins.AllocatedBy,
			"usage":             ins.Usage,
			"application_id":    ins.ApplicationId,
			"application_name":  ins.ApplicationName,
			"update_at":         now,
		}).Error
}

func applyAllocDecision(ins *resource.Resource, d *allocDecision, now time.Time) {
	if ins == nil || d == nil {
		return
	}
	ins.AllocMode = d.Mode
	ins.AllocMessage = d.Message
	ins.AllocatedBy = d.By
	switch d.Mode {
	case resource.ALLOC_AUTO:
		ins.Namespace = d.Namespace
		ins.AllocatedAt = &now
		if ins.Usage == "" {
			ins.Usage = resource.USAGE_SHARED
		}
	case resource.ALLOC_CONFLICT, resource.ALLOC_NONE:
		ins.Namespace = ""
		ins.AllocatedAt = nil
		ins.AllocatedBy = d.By
		// 回池时清二次分配
		ins.Usage = resource.USAGE_SHARED
		ins.ApplicationId = ""
		ins.ApplicationName = ""
	}
}

// applyUsage 写入二次分配；exclusive 时校验应用归属空间，并镜像 app 标签。
func (i *ResourceServiceImpl) applyUsage(ctx context.Context, ins *resource.Resource, usage resource.USAGE_MODE, appID, operator string) error {
	if ins.Namespace == "" {
		return exception.NewBadRequest("资源尚未分配到空间，无法二次分配")
	}
	usage = resource.USAGE_MODE(strings.ToLower(strings.TrimSpace(string(usage))))
	appID = strings.TrimSpace(appID)

	now := time.Now()
	ins.UpdateAt = now
	switch usage {
	case resource.USAGE_SHARED, "":
		ins.Usage = resource.USAGE_SHARED
		ins.ApplicationId = ""
		ins.ApplicationName = ""
		if ins.Labels != nil {
			delete(ins.Labels, resource.LABEL_APP)
		}
	case resource.USAGE_EXCLUSIVE:
		app, err := i.requireApplicationInNamespace(ctx, appID, ins.Namespace)
		if err != nil {
			return err
		}
		ins.Usage = resource.USAGE_EXCLUSIVE
		ins.ApplicationId = app.Id
		ins.ApplicationName = app.Name
		if ins.Labels == nil {
			ins.Labels = map[string]string{}
		}
		ins.Labels[resource.LABEL_APP] = app.Name
	default:
		return exception.NewBadRequest("usage 须为 shared 或 exclusive")
	}
	_ = operator

	return datasource.DBFromCtx(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("id = ?", ins.Id).Save(ins).Error; err != nil {
			return err
		}
		return replaceLabels(tx, ins.Id, ins.Labels)
	})
}

func (i *ResourceServiceImpl) requireApplicationInNamespace(ctx context.Context, appID, ns string) (*application.Application, error) {
	appID = strings.TrimSpace(appID)
	if appID == "" {
		return nil, exception.NewBadRequest("application_id is required")
	}
	req := application.NewDescribeApplicationRequest(appID)
	req.Namespace = ns
	app, err := application.GetService().DescribeApplication(ctx, req)
	if err != nil {
		return nil, err
	}
	if app == nil {
		return nil, exception.NewNotFound("application %s not found", appID)
	}
	if strings.TrimSpace(app.Namespace) != strings.TrimSpace(ns) {
		return nil, exception.NewBadRequest("应用 %s 不属于空间 %s", appID, ns)
	}
	return app, nil
}

func clearAllocation(ins *resource.Resource, now time.Time, by string) {
	ins.Namespace = ""
	ins.AllocMode = resource.ALLOC_NONE
	ins.AllocMessage = ""
	ins.AllocatedAt = nil
	ins.AllocatedBy = by
	ins.Usage = resource.USAGE_SHARED
	ins.ApplicationId = ""
	ins.ApplicationName = ""
	ins.UpdateAt = now
	if ins.Labels != nil {
		delete(ins.Labels, resource.LABEL_APP)
	}
}

func setManualAllocation(ins *resource.Resource, ns string, now time.Time, by string) {
	ins.Namespace = ns
	ins.AllocMode = resource.ALLOC_MANUAL
	ins.AllocMessage = "手动分配"
	ins.AllocatedAt = &now
	ins.AllocatedBy = by
	ins.UpdateAt = now
	if ins.Usage == "" {
		ins.Usage = resource.USAGE_SHARED
	}
}
