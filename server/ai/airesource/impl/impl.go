package impl

import (
	"context"
	"strings"
	"time"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"github.com/infraboard/mcube/v2/ioc/config/log"
	"github.com/infraboard/mcube/v2/types"
	"github.com/infraboard/shipdeck/server/ai/airesource"
	"github.com/infraboard/shipdeck/server/ai/assistant"
	"github.com/infraboard/shipdeck/server/ai/knowledge"
	"github.com/rs/zerolog"
	"gorm.io/gorm"
)

func init() {
	ioc.Controller().Registry(&AIResourceServiceImpl{})
}

var _ airesource.Service = (*AIResourceServiceImpl)(nil)

type AIResourceServiceImpl struct {
	ioc.ObjectImpl
	log *zerolog.Logger
}

func (i *AIResourceServiceImpl) Name() string { return airesource.APP_NAME }

func (i *AIResourceServiceImpl) Init() error {
	i.log = log.Sub(i.Name())
	if datasource.Get().AutoMigrate {
		if err := datasource.DB().AutoMigrate(&airesource.Resource{}); err != nil {
			i.log.Error().Msgf("auto migrate error, %s", err)
			return err
		}
	}
	return nil
}

func (i *AIResourceServiceImpl) db() *gorm.DB {
	return datasource.DB()
}

func (i *AIResourceServiceImpl) listOverlays(ctx context.Context, namespace string) ([]*airesource.Resource, error) {
	ns := strings.TrimSpace(namespace)
	if ns == "" || airesource.IsPlatformNamespace(ns) {
		return []*airesource.Resource{}, nil
	}
	var rows []*airesource.Resource
	err := i.db().WithContext(ctx).
		Where("namespace = ? AND owner_scope = ?", ns, airesource.OwnerScopeNamespace).
		Order("kind, audience, logical_name").
		Find(&rows).Error
	if err != nil {
		return nil, err
	}
	return rows, nil
}

func (i *AIResourceServiceImpl) listPlatformBaselines(ctx context.Context) ([]*airesource.Resource, error) {
	var rows []*airesource.Resource
	err := i.db().WithContext(ctx).
		Where("namespace = ? AND owner_scope = ?", airesource.PlatformNamespace, airesource.OwnerScopeRole).
		Order("kind, audience, logical_name").
		Find(&rows).Error
	if err != nil {
		return nil, err
	}
	return rows, nil
}

func (i *AIResourceServiceImpl) compose(ctx context.Context, ns, audience, kind, query string, includeBody bool) ([]*airesource.Hit, error) {
	platform, overlays, err := i.layers(ctx, ns)
	if err != nil {
		return nil, err
	}
	return airesource.ComposeHits(
		airesource.BaselineResources(),
		platform,
		overlays,
		strings.TrimSpace(audience),
		strings.TrimSpace(kind),
		strings.TrimSpace(query),
		includeBody,
	), nil
}

func (i *AIResourceServiceImpl) layers(ctx context.Context, ns string) (platform, overlays []*airesource.Resource, err error) {
	platform, err = i.listPlatformBaselines(ctx)
	if err != nil {
		return nil, nil, err
	}
	overlays, err = i.listOverlays(ctx, ns)
	if err != nil {
		return nil, nil, err
	}
	return platform, overlays, nil
}

func (i *AIResourceServiceImpl) Search(ctx context.Context, req *airesource.SearchRequest) (*types.Set[*airesource.Hit], error) {
	if req == nil {
		req = &airesource.SearchRequest{}
	}
	ns := strings.TrimSpace(req.Namespace)
	if ns == "" {
		return nil, exception.NewBadRequest("namespace is required")
	}
	if airesource.IsPlatformNamespace(ns) {
		return nil, exception.NewBadRequest("不能使用保留空间")
	}
	if a := strings.TrimSpace(req.Audience); a != "" && !airesource.ValidAudience(a) {
		return nil, exception.NewBadRequest("audience 无效")
	}
	if k := strings.TrimSpace(req.Kind); k != "" && !airesource.ValidKind(k) {
		return nil, exception.NewBadRequest("kind 无效")
	}
	hits, err := i.compose(ctx, ns, req.Audience, req.Kind, req.Query, req.IncludeBody)
	if err != nil {
		return nil, err
	}
	if req.IncludeBody && !req.IncludeDisabled {
		platform, overlays, err := i.layers(ctx, ns)
		if err != nil {
			return nil, err
		}
		hits = airesource.AppendPeerTitles(
			airesource.BaselineResources(),
			platform,
			overlays,
			strings.TrimSpace(req.Audience),
			strings.TrimSpace(req.Kind),
			strings.TrimSpace(req.Query),
			hits,
		)
	}
	set := types.NewSet[*airesource.Hit]()
	for _, h := range hits {
		if h == nil {
			continue
		}
		if !req.IncludeDisabled && !h.Enabled {
			continue
		}
		h.Namespace = ns
		set.Add(h)
	}
	if req.Kind == "" || req.Kind == airesource.KindKnowledge {
		kh, err := i.knowledgeHits(ctx, ns, req.Query, req.IncludeBody)
		if err != nil {
			return nil, err
		}
		for _, h := range kh {
			h.Namespace = ns
			set.Add(h)
		}
	}
	return set, nil
}

func (i *AIResourceServiceImpl) Directory(ctx context.Context, req *airesource.DirectoryRequest) (*types.Set[*airesource.Hit], error) {
	if req == nil {
		req = &airesource.DirectoryRequest{}
	}
	return i.Search(ctx, &airesource.SearchRequest{
		Namespace:       req.Namespace,
		Audience:        req.Audience,
		Kind:            req.Kind,
		IncludeBody:     false,
		IncludeDisabled: true,
	})
}

func (i *AIResourceServiceImpl) ApplyPlan(ctx context.Context, req *airesource.ApplyPlanRequest) (*airesource.ApplyPlan, error) {
	if req == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	ns := strings.TrimSpace(req.Namespace)
	if ns == "" {
		return nil, exception.NewBadRequest("namespace is required")
	}
	audience, bundle, err := airesource.ResolveApplyAudience(req.Bundle, req.Audience)
	if err != nil {
		return nil, err
	}
	set, err := i.Search(ctx, &airesource.SearchRequest{
		Namespace:       ns,
		Audience:        audience,
		IncludeBody:     true,
		IncludeDisabled: true,
	})
	if err != nil {
		return nil, err
	}
	var hits []*airesource.Hit
	if set != nil {
		set.ForEach(func(h *airesource.Hit) {
			hits = append(hits, h)
		})
	}
	plan, err := airesource.BuildApplyPlan(ns, req.Client, bundle, audience, hits)
	if err != nil {
		return nil, err
	}
	annotateApplyPlanPurposeWarning(ctx, plan, hits)
	return plan, nil
}

func (i *AIResourceServiceImpl) Export(ctx context.Context, req *airesource.ExportRequest) (*airesource.ExportBundle, error) {
	if req == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	ns := strings.TrimSpace(req.Namespace)
	if ns == "" {
		return nil, exception.NewBadRequest("namespace is required")
	}
	if airesource.IsPlatformNamespace(ns) {
		return nil, exception.NewBadRequest("不能使用保留空间")
	}
	set, err := i.Search(ctx, &airesource.SearchRequest{
		Namespace:       ns,
		Audience:        strings.TrimSpace(req.Audience),
		Kind:            strings.TrimSpace(req.Kind),
		IncludeBody:     true,
		IncludeDisabled: true,
	})
	if err != nil {
		return nil, err
	}
	var hits []*airesource.Hit
	if set != nil {
		set.ForEach(func(h *airesource.Hit) {
			hits = append(hits, h)
		})
	}
	return airesource.BuildExportBundle(ns, req.Audience, req.Kind, hits)
}

func (i *AIResourceServiceImpl) Get(ctx context.Context, req *airesource.GetRequest) (*airesource.Hit, error) {
	if req == nil || strings.TrimSpace(req.ID) == "" {
		return nil, exception.NewBadRequest("id is required")
	}
	id := strings.TrimSpace(req.ID)
	ns := strings.TrimSpace(req.Namespace)
	if airesource.IsPlatformNamespace(ns) {
		return nil, exception.NewBadRequest("不能使用保留空间")
	}

	hits, err := i.compose(ctx, ns, "", "", "", true)
	if err != nil {
		return nil, err
	}
	if h := airesource.FindHit(hits, id); h != nil {
		if ns != "" {
			h.Namespace = ns
		}
		return h, nil
	}

	if airesource.IsBaselineID(id) {
		return nil, exception.NewNotFound("baseline %s not found", id)
	}
	if ns == "" {
		return nil, exception.NewBadRequest("namespace is required")
	}
	if airesource.IsKnowledgeID(id) {
		kh, err := i.knowledgeHits(ctx, ns, "", true)
		if err != nil {
			return nil, err
		}
		if h := airesource.FindHit(kh, id); h != nil {
			h.Namespace = ns
			return h, nil
		}
		return nil, exception.NewNotFound("resource %s not found", id)
	}
	var ins airesource.Resource
	err = i.db().WithContext(ctx).
		Where("id = ? AND namespace = ?", id, ns).
		First(&ins).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, exception.NewNotFound("resource %s not found", id)
		}
		return nil, err
	}
	h := hitFromEnabledOverlay(&ins)
	h.Namespace = ns
	return h, nil
}

func hitFromEnabledOverlay(o *airesource.Resource) *airesource.Hit {
	return &airesource.Hit{
		ID:          o.ID,
		OwnerScope:  airesource.OwnerScopeNamespace,
		Namespace:   o.Namespace,
		Kind:        o.Kind,
		LogicalName: o.LogicalName,
		Audience:    o.Audience,
		Consume:     o.Consume,
		GrantHint:   o.GrantHint,
		Title:       o.Title,
		Body:        o.Body,
		Revision:    o.Revision,
		Enabled:     o.Enabled,
		OverlayID:   o.ID,
	}
}

func (i *AIResourceServiceImpl) knowledgeHits(ctx context.Context, namespace, query string, includeBody bool) ([]*airesource.Hit, error) {
	svc := knowledge.TryService()
	if svc == nil {
		return nil, nil
	}
	set, err := svc.Query(ctx, &knowledge.QueryEntryRequest{Namespace: namespace})
	if err != nil {
		return nil, err
	}
	var rows []*knowledge.Entry
	if set != nil {
		set.ForEach(func(e *knowledge.Entry) {
			rows = append(rows, e)
		})
	}
	return airesource.KnowledgeHits(rows, query, includeBody), nil
}

func annotateApplyPlanPurposeWarning(ctx context.Context, plan *airesource.ApplyPlan, hits []*airesource.Hit) {
	if plan == nil {
		return
	}
	cred := assistant.BuildCatalogCredential(ctx)
	purpose := ""
	switch {
	case cred != nil && cred.Kind != "session" && cred.Kind != "anonymous":
		purpose = assistant.HighestAgentPurpose(cred.Roles)
		if purpose == "L0" || purpose == "L1" || purpose == "" {
			plan.Warnings = append(plan.Warnings, "当前 Key 为只读：改流水线定义需升 L2 或回控制台")
		}
	default:
		// 控制台用户会话 dry-run：按 L0 模拟，让管理员看到成员默认 Key 会遇到的升档提示
		purpose = "L0"
		plan.Warnings = append(plan.Warnings, "控制台预览按 L0 Key 模拟升档提示（不代表你的会话权限）")
	}
	plan.Warnings = append(plan.Warnings, airesource.GrantHintWarnings(hits, purpose)...)
}

func (i *AIResourceServiceImpl) UpsertOverlay(ctx context.Context, req *airesource.UpsertOverlayRequest) (*airesource.Resource, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	now := time.Now()

	if req.ID != "" {
		var ins airesource.Resource
		err := i.db().WithContext(ctx).
			Where("id = ? AND namespace = ?", req.ID, req.Namespace).
			First(&ins).Error
		if err != nil {
			if err == gorm.ErrRecordNotFound {
				return nil, exception.NewNotFound("resource %s not found", req.ID)
			}
			return nil, err
		}
		ins.Kind = req.Kind
		ins.LogicalName = req.LogicalName
		ins.Audience = req.Audience
		ins.Consume = req.Consume
		ins.GrantHint = req.GrantHint
		ins.Title = req.Title
		ins.Body = req.Body
		if req.Enabled != nil {
			ins.Enabled = *req.Enabled
		}
		ins.Revision++
		ins.UpdateAt = &now
		ins.UpdateBy = req.Operator
		if err := i.db().WithContext(ctx).Save(&ins).Error; err != nil {
			return nil, err
		}
		return &ins, nil
	}

	var existing airesource.Resource
	err := i.db().WithContext(ctx).
		Where("namespace = ? AND kind = ? AND logical_name = ? AND audience = ?",
			req.Namespace, req.Kind, req.LogicalName, req.Audience).
		First(&existing).Error
	if err == nil {
		existing.Consume = req.Consume
		existing.GrantHint = req.GrantHint
		existing.Title = req.Title
		existing.Body = req.Body
		if req.Enabled != nil {
			existing.Enabled = *req.Enabled
		} else {
			existing.Enabled = true
		}
		existing.Revision++
		existing.UpdateAt = &now
		existing.UpdateBy = req.Operator
		if err := i.db().WithContext(ctx).Save(&existing).Error; err != nil {
			return nil, err
		}
		return &existing, nil
	}
	if err != gorm.ErrRecordNotFound {
		return nil, err
	}

	req.ApplyNewID()
	en := true
	if req.Enabled != nil {
		en = *req.Enabled
	}
	ins := &airesource.Resource{
		ID:          req.ID,
		OwnerScope:  airesource.OwnerScopeNamespace,
		Namespace:   req.Namespace,
		Kind:        req.Kind,
		LogicalName: req.LogicalName,
		Audience:    req.Audience,
		Consume:     req.Consume,
		GrantHint:   req.GrantHint,
		Title:       req.Title,
		Body:        req.Body,
		Revision:    1,
		Enabled:     en,
		CreateAt:    now,
		CreateBy:    req.Operator,
		UpdateBy:    req.Operator,
	}
	if err := i.db().WithContext(ctx).Create(ins).Error; err != nil {
		return nil, err
	}
	return ins, nil
}

func (i *AIResourceServiceImpl) DeleteOverlay(ctx context.Context, req *airesource.DeleteOverlayRequest) error {
	if err := req.Validate(); err != nil {
		return err
	}
	res := i.db().WithContext(ctx).
		Where("id = ? AND namespace = ?", req.ID, req.Namespace).
		Delete(&airesource.Resource{})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return exception.NewNotFound("resource %s not found", req.ID)
	}
	return nil
}

func (i *AIResourceServiceImpl) DirectoryBaselines(ctx context.Context, req *airesource.DirectoryBaselinesRequest) (*types.Set[*airesource.Hit], error) {
	if req == nil {
		req = &airesource.DirectoryBaselinesRequest{}
	}
	if a := strings.TrimSpace(req.Audience); a != "" && !airesource.ValidAudience(a) {
		return nil, exception.NewBadRequest("audience 无效")
	}
	if k := strings.TrimSpace(req.Kind); k != "" && !airesource.ValidKind(k) {
		return nil, exception.NewBadRequest("kind 无效")
	}
	hits, err := i.compose(ctx, "", req.Audience, req.Kind, "", false)
	if err != nil {
		return nil, err
	}
	set := types.NewSet[*airesource.Hit]()
	for _, h := range hits {
		set.Add(h)
	}
	return set, nil
}

func (i *AIResourceServiceImpl) GetBaseline(ctx context.Context, req *airesource.GetRequest) (*airesource.Hit, error) {
	if req == nil || strings.TrimSpace(req.ID) == "" {
		return nil, exception.NewBadRequest("id is required")
	}
	id := strings.TrimSpace(req.ID)
	hits, err := i.compose(ctx, "", "", "", "", true)
	if err != nil {
		return nil, err
	}
	if h := airesource.FindHit(hits, id); h != nil {
		return h, nil
	}
	return nil, exception.NewNotFound("baseline %s not found", id)
}

func (i *AIResourceServiceImpl) UpsertBaseline(ctx context.Context, req *airesource.UpsertBaselineRequest) (*airesource.Resource, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	now := time.Now()

	if req.ID != "" {
		var ins airesource.Resource
		err := i.db().WithContext(ctx).
			Where("id = ? AND namespace = ? AND owner_scope = ?", req.ID, airesource.PlatformNamespace, airesource.OwnerScopeRole).
			First(&ins).Error
		if err != nil {
			if err == gorm.ErrRecordNotFound {
				return nil, exception.NewNotFound("baseline %s not found", req.ID)
			}
			return nil, err
		}
		ins.Consume = req.Consume
		ins.GrantHint = req.GrantHint
		ins.Title = req.Title
		ins.Body = req.Body
		if req.Enabled != nil {
			ins.Enabled = *req.Enabled
		}
		ins.Revision++
		ins.UpdateAt = &now
		ins.UpdateBy = req.Operator
		if err := i.db().WithContext(ctx).Save(&ins).Error; err != nil {
			return nil, err
		}
		return &ins, nil
	}

	var existing airesource.Resource
	err := i.db().WithContext(ctx).
		Where("namespace = ? AND owner_scope = ? AND kind = ? AND logical_name = ? AND audience = ?",
			airesource.PlatformNamespace, airesource.OwnerScopeRole, req.Kind, req.LogicalName, req.Audience).
		First(&existing).Error
	if err == nil {
		existing.Consume = req.Consume
		existing.GrantHint = req.GrantHint
		existing.Title = req.Title
		existing.Body = req.Body
		if req.Enabled != nil {
			existing.Enabled = *req.Enabled
		} else {
			existing.Enabled = true
		}
		existing.Revision++
		existing.UpdateAt = &now
		existing.UpdateBy = req.Operator
		if err := i.db().WithContext(ctx).Save(&existing).Error; err != nil {
			return nil, err
		}
		return &existing, nil
	}
	if err != gorm.ErrRecordNotFound {
		return nil, err
	}

	req.ApplyNewID()
	en := true
	if req.Enabled != nil {
		en = *req.Enabled
	}
	ins := &airesource.Resource{
		ID:          req.ID,
		OwnerScope:  airesource.OwnerScopeRole,
		Namespace:   airesource.PlatformNamespace,
		Kind:        req.Kind,
		LogicalName: req.LogicalName,
		Audience:    req.Audience,
		Consume:     req.Consume,
		GrantHint:   req.GrantHint,
		Title:       req.Title,
		Body:        req.Body,
		Revision:    1,
		Enabled:     en,
		CreateAt:    now,
		CreateBy:    req.Operator,
		UpdateBy:    req.Operator,
	}
	if err := i.db().WithContext(ctx).Create(ins).Error; err != nil {
		return nil, err
	}
	return ins, nil
}

func (i *AIResourceServiceImpl) DeleteBaseline(ctx context.Context, req *airesource.DeleteBaselineRequest) error {
	if err := req.Validate(); err != nil {
		return err
	}
	db := i.db().WithContext(ctx)
	var res *gorm.DB
	if airesource.IsBaselineID(req.ID) {
		kind, audience, name, err := airesource.ParseBaselineID(req.ID)
		if err != nil {
			return err
		}
		res = db.Where("namespace = ? AND owner_scope = ? AND kind = ? AND logical_name = ? AND audience = ?",
			airesource.PlatformNamespace, airesource.OwnerScopeRole, kind, audience, name).
			Delete(&airesource.Resource{})
	} else {
		res = db.Where("id = ? AND namespace = ? AND owner_scope = ?",
			req.ID, airesource.PlatformNamespace, airesource.OwnerScopeRole).
			Delete(&airesource.Resource{})
	}
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return exception.NewNotFound("没有平台覆盖可恢复")
	}
	return nil
}
