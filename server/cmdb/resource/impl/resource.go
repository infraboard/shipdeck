package impl

import (
	"context"
	"strings"
	"time"

	"github.com/infraboard/shipdeck/server/cmdb/environment"
	"github.com/infraboard/shipdeck/server/cmdb/resource"
	"github.com/infraboard/shipdeck/server/flow/event"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"github.com/infraboard/mcube/v2/types"
	"gorm.io/gorm"
)

func (i *ResourceServiceImpl) CreateResource(ctx context.Context, in *resource.CreateResourceRequest) (*resource.Resource, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	in.Normalize()
	if err := in.Validate(); err != nil {
		return nil, exception.NewBadRequest("%s", err)
	}

	callerNS := in.Namespace
	if _, err := i.requireVisibleEnvironment(ctx, in.EnvironmentId, callerNS); err != nil {
		return nil, err
	}

	db := datasource.DBFromCtx(ctx)
	var count int64
	if err := db.Model(&resource.Resource{}).
		Where("environment_id = ? AND vendor = ? AND external_id = ? AND delete_at IS NULL",
			in.EnvironmentId, in.Vendor, in.ExternalId).
		Count(&count).Error; err != nil {
		return nil, err
	}
	if count > 0 {
		return nil, exception.NewConflict("resource %s/%s already exists in environment", in.Vendor, in.ExternalId)
	}

	ins := buildResourceFromCreate(in)
	err := db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(ins).Error; err != nil {
			return err
		}
		if err := replaceLabels(tx, ins.Id, ins.Labels); err != nil {
			return err
		}
		if err := replaceAttrs(tx, ins.Id, ins.Attrs); err != nil {
			return err
		}
		return replaceAddresses(tx, ins.Id, ins.Addresses)
	})
	if err != nil {
		return nil, err
	}
	if err := i.resolveAndPersistAllocation(ctx, ins, true); err != nil {
		return nil, err
	}

	event.Record(ctx, event.NewEventSpec().
		SetNamespace(event.GlobalAuditNamespace()).
		SetType(event.TypeResourceCreated).
		SetResourceKind(event.ResourceKindResource).
		SetResourceName(displayName(ins)).
		SetMessage("创建资源").
		SetOperator(firstNonEmpty(ins.CreateBy, ins.SyncBy)).
		SetLabel(event.LabelEnvironmentID, ins.EnvironmentId).
		SetLabel(event.LabelResourceID, ins.Id))

	return ins, nil
}

func (i *ResourceServiceImpl) UpsertResource(ctx context.Context, in *resource.UpsertResourceRequest) (*resource.Resource, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	in.Normalize()
	if err := in.Validate(); err != nil {
		return nil, exception.NewBadRequest("%s", err)
	}
	if in.Source == "" {
		in.Source = resource.SOURCE_SYNC
	}

	callerNS := in.Namespace
	if _, err := i.requireVisibleEnvironment(ctx, in.EnvironmentId, callerNS); err != nil {
		return nil, err
	}

	db := datasource.DBFromCtx(ctx)
	existing, err := i.findByUpsertKey(ctx, in.EnvironmentId, in.Vendor, in.ExternalId)
	if err != nil && !exception.IsNotFoundError(err) {
		return nil, err
	}
	if existing == nil {
		return i.CreateResource(ctx, &in.CreateResourceRequest)
	}

	now := time.Now()
	existing.UpdateAt = now
	existing.Source = in.Source
	existing.CredentialId = in.CredentialId
	if in.SyncBy != "" {
		existing.SyncBy = in.SyncBy
	}
	existing.SyncAt = &now
	applySpecStatus(existing, in.Vendor, in.Type, in.Category, in.Region, in.Zone, in.Name, in.Description,
		in.CreatedAt, in.ExpireAt, in.ChargeType, in.RenewFlag, in.Labels, in.Attrs, in.Phase, in.RestrictState, in.Message, in.Addresses)

	err = db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("id = ?", existing.Id).Save(existing).Error; err != nil {
			return err
		}
		if err := replaceLabels(tx, existing.Id, existing.Labels); err != nil {
			return err
		}
		if err := replaceAttrs(tx, existing.Id, existing.Attrs); err != nil {
			return err
		}
		return replaceAddresses(tx, existing.Id, existing.Addresses)
	})
	if err != nil {
		return nil, err
	}
	if err := i.resolveAndPersistAllocation(ctx, existing, true); err != nil {
		return nil, err
	}

	event.Record(ctx, event.NewEventSpec().
		SetNamespace(event.GlobalAuditNamespace()).
		SetType(event.TypeResourceUpdated).
		SetResourceKind(event.ResourceKindResource).
		SetResourceName(displayName(existing)).
		SetMessage("同步更新资源").
		SetOperator(firstNonEmpty(in.SyncBy, in.CreateBy)).
		SetLabel(event.LabelEnvironmentID, existing.EnvironmentId).
		SetLabel(event.LabelResourceID, existing.Id))

	return existing, nil
}

func (i *ResourceServiceImpl) UpdateResource(ctx context.Context, in *resource.UpdateResourceRequest) (*resource.Resource, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	in.Normalize()
	if err := in.Validate(); err != nil {
		return nil, exception.NewBadRequest("%s", err)
	}

	ins, err := i.getResource(ctx, in.Id, false, true)
	if err != nil {
		return nil, err
	}
	if _, err := i.requireVisibleEnvironment(ctx, ins.EnvironmentId, in.Namespace); err != nil {
		return nil, err
	}

	now := time.Now()
	ins.UpdateAt = now
	vendor := ins.Vendor
	typ := ins.Type
	if in.Vendor != "" {
		vendor = in.Vendor
	}
	if in.Type != "" {
		typ = in.Type
	}
	applySpecStatus(ins, vendor, typ, in.Category, in.Region, in.Zone, in.Name, in.Description,
		in.CreatedAt, in.ExpireAt, in.ChargeType, in.RenewFlag, in.Labels, in.Attrs, in.Phase, in.RestrictState, in.Message, in.Addresses)

	err = datasource.DBFromCtx(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("id = ?", ins.Id).Save(ins).Error; err != nil {
			return err
		}
		if err := replaceLabels(tx, ins.Id, ins.Labels); err != nil {
			return err
		}
		if err := replaceAttrs(tx, ins.Id, ins.Attrs); err != nil {
			return err
		}
		return replaceAddresses(tx, ins.Id, ins.Addresses)
	})
	if err != nil {
		return nil, err
	}
	if err := i.resolveAndPersistAllocation(ctx, ins, true); err != nil {
		return nil, err
	}

	event.Record(ctx, event.NewEventSpec().
		SetNamespace(event.GlobalAuditNamespace()).
		SetType(event.TypeResourceUpdated).
		SetResourceKind(event.ResourceKindResource).
		SetResourceName(displayName(ins)).
		SetMessage("更新资源").
		SetOperator(in.UpdateBy).
		SetLabel(event.LabelEnvironmentID, ins.EnvironmentId).
		SetLabel(event.LabelResourceID, ins.Id))

	return ins, nil
}

func (i *ResourceServiceImpl) DeleteResource(ctx context.Context, in *resource.DeleteResourceRequest) (*resource.Resource, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	if err := in.Validate(); err != nil {
		return nil, exception.NewBadRequest("%s", err)
	}

	ins, err := i.getResource(ctx, in.Id, true, true)
	if err != nil {
		return nil, err
	}
	if _, err := i.requireVisibleEnvironment(ctx, ins.EnvironmentId, in.Namespace); err != nil {
		return nil, err
	}

	db := datasource.DBFromCtx(ctx)
	if in.Soft {
		now := time.Now()
		ins.DeleteAt = &now
		ins.DeleteBy = in.DeleteBy
		ins.UpdateAt = now
		if err := db.Where("id = ?", ins.Id).Save(ins).Error; err != nil {
			return nil, err
		}
	} else {
		err = db.Transaction(func(tx *gorm.DB) error {
			if err := tx.Where("resource_id = ?", ins.Id).Delete(&resource.ResourceLabel{}).Error; err != nil {
				return err
			}
			if err := tx.Where("resource_id = ?", ins.Id).Delete(&resource.ResourceAttr{}).Error; err != nil {
				return err
			}
			if err := tx.Where("resource_id = ?", ins.Id).Delete(&resource.ResourceAddress{}).Error; err != nil {
				return err
			}
			return tx.Where("id = ?", ins.Id).Delete(&resource.Resource{}).Error
		})
		if err != nil {
			return nil, err
		}
	}

	event.Record(ctx, event.NewEventSpec().
		SetNamespace(event.GlobalAuditNamespace()).
		SetType(event.TypeResourceDeleted).
		SetResourceKind(event.ResourceKindResource).
		SetResourceName(displayName(ins)).
		SetMessage("删除资源").
		SetOperator(in.DeleteBy).
		SetLabel(event.LabelEnvironmentID, ins.EnvironmentId).
		SetLabel(event.LabelResourceID, ins.Id))

	return ins, nil
}

func (i *ResourceServiceImpl) DescribeResource(ctx context.Context, in *resource.DescribeResourceRequest) (*resource.Resource, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	if err := in.Validate(); err != nil {
		return nil, exception.NewBadRequest("%s", err)
	}
	ins, err := i.getResource(ctx, in.Id, false, in.IncludeAttrs)
	if err != nil {
		return nil, err
	}
	if _, err := i.requireVisibleEnvironment(ctx, ins.EnvironmentId, in.Namespace); err != nil {
		return nil, err
	}
	return ins, nil
}

func (i *ResourceServiceImpl) DescribeResourceAttrs(ctx context.Context, in *resource.DescribeResourceAttrsRequest) (*resource.ResourceAttrs, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	if err := in.Validate(); err != nil {
		return nil, exception.NewBadRequest("%s", err)
	}
	ins, err := i.getResource(ctx, in.Id, false, true)
	if err != nil {
		return nil, err
	}
	if _, err := i.requireVisibleEnvironment(ctx, ins.EnvironmentId, in.Namespace); err != nil {
		return nil, err
	}
	attrs := ins.Attrs
	if attrs == nil {
		attrs = map[string]string{}
	}
	return &resource.ResourceAttrs{Id: ins.Id, Attrs: attrs}, nil
}

func (i *ResourceServiceImpl) QueryResource(ctx context.Context, in *resource.QueryResourceRequest) (*types.Set[*resource.Resource], error) {
	if in == nil {
		in = resource.NewQueryResourceRequest()
	}
	in.Normalize()

	envID := in.EnvironmentId
	if envID != "" {
		visNS := in.CallerNamespace
		if visNS == "" {
			visNS = in.Namespace
		}
		if _, err := i.requireVisibleEnvironment(ctx, envID, visNS); err != nil {
			return nil, err
		}
	}

	db := datasource.DBFromCtx(ctx)
	ids, err := i.resolveResourceIDsBySideTables(ctx, in)
	if err != nil {
		return nil, err
	}
	if ids != nil && len(ids) == 0 {
		return types.New[*resource.Resource](), nil
	}

	query := db.Model(&resource.Resource{})
	if !in.IncludeDeleted {
		query = query.Where("delete_at IS NULL")
	}
	if envID != "" {
		query = query.Where("environment_id = ?", envID)
	} else if visNS := strings.TrimSpace(in.CallerNamespace); visNS != "" {
		// 未指定环境：默认查当前空间可见环境下的全部资源（分页）
		envIDs, err := i.listVisibleEnvironmentIDs(ctx, visNS)
		if err != nil {
			return nil, err
		}
		if len(envIDs) == 0 {
			return types.New[*resource.Resource](), nil
		}
		query = query.Where("environment_id IN ?", envIDs)
	}
	if ns := in.Namespace; ns != "" {
		query = query.Where("namespace = ?", ns)
	}
	if v := string(in.Vendor); v != "" {
		query = query.Where("vendor = ?", v)
	}
	if t := string(in.Type); t != "" {
		query = query.Where("type = ?", t)
	}
	if c := in.Category; c != "" {
		query = query.Where("category = ?", c)
	}
	if p := in.Phase; p != "" {
		query = query.Where("phase = ?", p)
	}
	if s := string(in.Source); s != "" {
		query = query.Where("source = ?", s)
	}
	if m := string(in.AllocMode); m != "" {
		query = query.Where("alloc_mode = ?", m)
	}
	if u := string(in.Usage); u != "" {
		query = query.Where("usage = ?", u)
	}
	if appID := in.ApplicationId; appID != "" {
		query = query.Where("application_id = ?", appID)
	}
	if n := in.Name; n != "" {
		query = query.Where("name LIKE ?", "%"+n+"%")
	}
	if kw := in.Keywords; kw != "" {
		like := "%" + kw + "%"
		query = query.Where("name LIKE ? OR external_id LIKE ? OR description LIKE ?", like, like, like)
	}
	if ids != nil {
		query = query.Where("id IN ?", ids)
	}

	set := types.New[*resource.Resource]()
	if err := query.Count(&set.Total).Error; err != nil {
		return nil, err
	}
	err = query.Order("update_at desc, create_at desc").
		Offset(int(in.ComputeOffset())).
		Limit(int(in.PageSize)).
		Find(&set.Items).Error
	if err != nil {
		return nil, err
	}
	if err := attachAttrs(db, set.Items...); err != nil {
		return nil, err
	}
	return set, nil
}

// resolveResourceIDsBySideTables 标签/IP 侧表过滤；无侧表条件时返回 nil（表示不过滤 id）
func (i *ResourceServiceImpl) resolveResourceIDsBySideTables(ctx context.Context, in *resource.QueryResourceRequest) ([]string, error) {
	db := datasource.DBFromCtx(ctx)
	var idSet map[string]struct{}

	intersect := func(next []string) {
		if idSet == nil {
			idSet = map[string]struct{}{}
			for _, id := range next {
				idSet[id] = struct{}{}
			}
			return
		}
		keep := map[string]struct{}{}
		for _, id := range next {
			if _, ok := idSet[id]; ok {
				keep[id] = struct{}{}
			}
		}
		idSet = keep
	}

	if ip := in.IP; ip != "" {
		q := db.Model(&resource.ResourceAddress{}).Select("resource_id").Where("address = ?", ip)
		if in.IPScope != "" {
			q = q.Where("scope = ?", in.IPScope)
		}
		if in.IPFamily != "" {
			q = q.Where("family = ?", in.IPFamily)
		}
		var ids []string
		if err := q.Pluck("resource_id", &ids).Error; err != nil {
			return nil, err
		}
		intersect(ids)
	}

	for k, v := range in.Labels {
		q := db.Model(&resource.ResourceLabel{}).Select("resource_id").Where("`key` = ? AND value = ?", k, v)
		var ids []string
		if err := q.Pluck("resource_id", &ids).Error; err != nil {
			return nil, err
		}
		intersect(ids)
		if len(idSet) == 0 {
			return []string{}, nil
		}
	}

	if idSet == nil {
		return nil, nil
	}
	out := make([]string, 0, len(idSet))
	for id := range idSet {
		out = append(out, id)
	}
	return out, nil
}

func (i *ResourceServiceImpl) requireVisibleEnvironment(ctx context.Context, envID, namespace string) (*environment.Environment, error) {
	envID = strings.TrimSpace(envID)
	if envID == "" {
		return nil, exception.NewBadRequest("environment_id is required")
	}
	desc := environment.NewDescribeEnvironmentRequest(envID)
	desc.Namespace = namespace
	return environment.GetService().DescribeEnvironment(ctx, desc)
}

// listVisibleEnvironmentIDs 当前空间可见的环境 Id（公共 / 归属 / 白名单）。
func (i *ResourceServiceImpl) listVisibleEnvironmentIDs(ctx context.Context, ns string) ([]string, error) {
	req := environment.NewQueryEnvironmentRequest()
	req.Namespace = strings.TrimSpace(ns)
	req.PageSize = 500
	req.PageNumber = 1
	set, err := environment.GetService().QueryEnvironment(ctx, req)
	if err != nil {
		return nil, err
	}
	out := make([]string, 0, len(set.Items))
	for _, env := range set.Items {
		if env == nil || strings.TrimSpace(env.Id) == "" {
			continue
		}
		out = append(out, env.Id)
	}
	return out, nil
}

func (i *ResourceServiceImpl) getResource(ctx context.Context, id string, includeDeleted, includeAttrs bool) (*resource.Resource, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return nil, exception.NewBadRequest("id is required")
	}
	db := datasource.DBFromCtx(ctx)
	ins := &resource.Resource{}
	q := db.Where("id = ?", id)
	if !includeDeleted {
		q = q.Where("delete_at IS NULL")
	}
	if err := q.First(ins).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, exception.NewNotFound("resource %s not found", id)
		}
		return nil, err
	}
	if includeAttrs {
		if err := attachAttrs(db, ins); err != nil {
			return nil, err
		}
	} else if ins.Attrs == nil {
		ins.Attrs = map[string]string{}
	}
	return ins, nil
}

func (i *ResourceServiceImpl) findByUpsertKey(ctx context.Context, envID string, vendor resource.VENDOR, externalID string) (*resource.Resource, error) {
	ins := &resource.Resource{}
	err := datasource.DBFromCtx(ctx).
		Where("environment_id = ? AND vendor = ? AND external_id = ? AND delete_at IS NULL", envID, vendor, externalID).
		First(ins).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, exception.NewNotFound("resource not found")
		}
		return nil, err
	}
	return ins, nil
}

func buildResourceFromCreate(in *resource.CreateResourceRequest) *resource.Resource {
	now := time.Now()
	ins := resource.NewResource()
	// 云商 UUID 优先；空则保留 NewResource 生成的平台 UUID
	if id := strings.TrimSpace(in.Id); id != "" {
		ins.Id = id
	}
	ins.ExternalId = in.ExternalId
	ins.EnvironmentId = in.EnvironmentId
	// 归属空间由分配逻辑决定，创建时先空
	ins.Namespace = ""
	ins.AllocMode = resource.ALLOC_NONE
	ins.Usage = resource.USAGE_SHARED
	ins.Source = in.Source
	ins.CredentialId = in.CredentialId
	ins.CreateBy = in.CreateBy
	ins.SyncBy = in.SyncBy
	ins.CreateAt = now
	ins.UpdateAt = now
	if in.Source == resource.SOURCE_SYNC {
		ins.SyncAt = &now
		if ins.SyncBy == "" {
			ins.SyncBy = in.CreateBy
		}
	}
	applySpecStatus(ins, in.Vendor, in.Type, in.Category, in.Region, in.Zone, in.Name, in.Description,
		in.CreatedAt, in.ExpireAt, in.ChargeType, in.RenewFlag, in.Labels, in.Attrs, in.Phase, in.RestrictState, in.Message, in.Addresses)
	return ins
}

func applySpecStatus(
	ins *resource.Resource,
	vendor resource.VENDOR,
	typ resource.TYPE,
	category, region, zone, name, description string,
	createdAt, expireAt *time.Time,
	chargeType, renewFlag string,
	labels, attrs map[string]string,
	phase, restrictState, message string,
	addresses []resource.IPAddress,
) {
	ins.Vendor = vendor
	ins.Type = typ
	ins.Category = category
	ins.Region = region
	ins.Zone = zone
	if name != "" {
		ins.Name = name
	}
	ins.Description = description
	ins.CreatedAt = createdAt
	ins.ExpireAt = expireAt
	if strings.TrimSpace(chargeType) != "" {
		ins.ChargeType = resource.NormalizeChargeType(chargeType)
	} else if ins.ChargeType == "" {
		ins.ChargeType = resource.CHARGE_UNKNOWN
	}
	if strings.TrimSpace(renewFlag) != "" {
		ins.RenewFlag = resource.NormalizeRenewFlag(renewFlag)
	} else if ins.RenewFlag == "" {
		ins.RenewFlag = resource.RENEW_UNKNOWN
	}
	ins.Labels = labels
	ins.Attrs = attrs
	if strings.TrimSpace(phase) != "" {
		ins.Phase = resource.NormalizePhase(phase)
	} else if ins.Phase == "" {
		ins.Phase = resource.PHASE_UNKNOWN
	}
	if strings.TrimSpace(restrictState) != "" {
		ins.RestrictState = resource.NormalizeRestrict(restrictState)
	} else if ins.RestrictState == "" {
		ins.RestrictState = resource.RESTRICT_UNKNOWN
	}
	ins.Message = message
	ins.Addresses = addresses
}

func replaceLabels(tx *gorm.DB, resourceID string, labels map[string]string) error {
	if err := tx.Where("resource_id = ?", resourceID).Delete(&resource.ResourceLabel{}).Error; err != nil {
		return err
	}
	if len(labels) == 0 {
		return nil
	}
	rows := make([]*resource.ResourceLabel, 0, len(labels))
	for k, v := range labels {
		rows = append(rows, resource.NewResourceLabel(resourceID, k, v))
	}
	return tx.Create(&rows).Error
}

func replaceAttrs(tx *gorm.DB, resourceID string, attrs map[string]string) error {
	if err := tx.Where("resource_id = ?", resourceID).Delete(&resource.ResourceAttr{}).Error; err != nil {
		return err
	}
	if len(attrs) == 0 {
		return nil
	}
	rows := make([]*resource.ResourceAttr, 0, len(attrs))
	for k, v := range attrs {
		rows = append(rows, resource.NewResourceAttr(resourceID, k, v))
	}
	return tx.Create(&rows).Error
}

func replaceAddresses(tx *gorm.DB, resourceID string, addresses []resource.IPAddress) error {
	if err := tx.Where("resource_id = ?", resourceID).Delete(&resource.ResourceAddress{}).Error; err != nil {
		return err
	}
	if len(addresses) == 0 {
		return nil
	}
	rows := make([]*resource.ResourceAddress, 0, len(addresses))
	for _, a := range addresses {
		rows = append(rows, resource.NewResourceAddress(resourceID, a))
	}
	return tx.Create(&rows).Error
}

// attachAttrs 从侧表加载 attrs 镜像到资源对象（主表不存 attrs）。
func attachAttrs(db *gorm.DB, items ...*resource.Resource) error {
	if len(items) == 0 {
		return nil
	}
	ids := make([]string, 0, len(items))
	byID := map[string]*resource.Resource{}
	for _, ins := range items {
		if ins == nil || ins.Id == "" {
			continue
		}
		if ins.Attrs == nil {
			ins.Attrs = map[string]string{}
		}
		ids = append(ids, ins.Id)
		byID[ins.Id] = ins
	}
	if len(ids) == 0 {
		return nil
	}
	var rows []*resource.ResourceAttr
	if err := db.Where("resource_id IN ?", ids).Find(&rows).Error; err != nil {
		return err
	}
	for _, row := range rows {
		ins := byID[row.ResourceId]
		if ins == nil {
			continue
		}
		if ins.Attrs == nil {
			ins.Attrs = map[string]string{}
		}
		ins.Attrs[row.Key] = row.Value
	}
	return nil
}

func displayName(ins *resource.Resource) string {
	if ins == nil {
		return ""
	}
	if ins.Name != "" {
		return ins.Name
	}
	return string(ins.Vendor) + "/" + ins.ExternalId
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}
