package impl

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"github.com/infraboard/shipdeck/server/cmdb/environment"
	"github.com/infraboard/shipdeck/server/cmdb/facility"
	"github.com/infraboard/shipdeck/server/flow/event"
	"github.com/infraboard/shipdeck/server/pkg/reqcache"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"github.com/infraboard/mcube/v2/tools/diff"
	"github.com/infraboard/mcube/v2/types"
	"gorm.io/gorm"
)

func (i *FacilityServiceImpl) CreateFacility(ctx context.Context, in *facility.CreateFacilityRequest) (*facility.Facility, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	in.Normalize()
	if err := in.Validate(); err != nil {
		return nil, exception.NewBadRequest("参数校验错误: %s", err)
	}

	env, err := i.requireOwnedEnvironment(ctx, in.EnvironmentId, in.Namespace)
	if err != nil {
		return nil, err
	}
	in.Namespace = env.Namespace

	db := datasource.DBFromCtx(ctx)
	var count int64
	if err := db.Model(&facility.Facility{}).
		Where("environment_id = ? AND name = ?", in.EnvironmentId, in.Name).
		Count(&count).Error; err != nil {
		return nil, err
	}
	if count > 0 {
		return nil, exception.NewConflict("facility %s already exists in environment", in.Name)
	}

	ins := facility.NewFacility(in.CreateFacilitySpec)
	if err := db.Create(ins).Error; err != nil {
		return nil, err
	}
	_ = i.syncEnvK8sClusterRefs(ctx, ins.EnvironmentId)

	event.Record(ctx, event.NewEventSpec().
		SetNamespace(event.GlobalAuditNamespace()).
		SetType(event.TypeFacilityCreated).
		SetResourceKind(event.ResourceKindFacility).
		SetResourceName(ins.Name).
		SetMessage("创建公共设施").
		SetOperator(ins.CreateBy).
		SetLabel(event.LabelEnvironmentID, ins.EnvironmentId).
		SetLabel(event.LabelFacilityID, ins.Id))

	return ins, nil
}

func (i *FacilityServiceImpl) UpdateFacility(ctx context.Context, in *facility.UpdateFacilityRequest) (*facility.Facility, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	in.Normalize()
	if err := in.Validate(); err != nil {
		return nil, exception.NewBadRequest("参数校验错误: %s", err)
	}

	ins, err := i.getFacility(ctx, in.FacilityId)
	if err != nil {
		return nil, err
	}
	if _, err := i.requireOwnedEnvironment(ctx, ins.EnvironmentId, in.Namespace); err != nil {
		return nil, err
	}

	before := snapshotFacility(ins)

	if in.Name != "" && in.Name != ins.Name {
		var count int64
		if err := datasource.DBFromCtx(ctx).Model(&facility.Facility{}).
			Where("environment_id = ? AND name = ? AND id <> ?", ins.EnvironmentId, in.Name, ins.Id).
			Count(&count).Error; err != nil {
			return nil, err
		}
		if count > 0 {
			return nil, exception.NewConflict("facility %s already exists in environment", in.Name)
		}
		ins.Name = in.Name
	}

	ins.UpdateFacilitySpec = in.UpdateFacilitySpec
	now := time.Now()
	ins.UpdateAt = &now
	ins.UpdateBy = in.UpdateBy

	if err := datasource.DBFromCtx(ctx).Where("id = ?", ins.Id).Save(ins).Error; err != nil {
		return nil, err
	}
	_ = i.syncEnvK8sClusterRefs(ctx, ins.EnvironmentId)

	base := event.NewEventSpec().
		SetNamespace(event.GlobalAuditNamespace()).
		SetType(event.TypeFacilityUpdated).
		SetResourceKind(event.ResourceKindFacility).
		SetResourceName(ins.Name).
		SetMessage("更新公共设施").
		SetOperator(in.UpdateBy).
		SetLabel(event.LabelEnvironmentID, ins.EnvironmentId).
		SetLabel(event.LabelFacilityID, ins.Id)
	event.RecordResourceChange(ctx, base, before, *ins, &diff.Options{OnlyTaggedFields: true})

	return ins, nil
}

func (i *FacilityServiceImpl) QueryFacility(ctx context.Context, in *facility.QueryFacilityRequest) (*types.Set[*facility.Facility], error) {
	if in == nil {
		in = facility.NewQueryFacilityRequest()
	}
	if in.PageRequest == nil {
		in.PageRequest = facility.NewQueryFacilityRequest().PageRequest
	}
	envID := strings.TrimSpace(in.EnvironmentId)
	if envID == "" {
		return nil, exception.NewBadRequest("environment_id is required")
	}

	// 可见性：当前空间能看到该环境即可查设施
	desc := environment.NewDescribeEnvironmentRequest(envID)
	desc.Namespace = in.Namespace
	if _, err := environment.GetService().DescribeEnvironment(ctx, desc); err != nil {
		return nil, err
	}

	set := types.New[*facility.Facility]()
	query := datasource.DBFromCtx(ctx).Model(&facility.Facility{}).Where("environment_id = ?", envID)

	if kw := strings.TrimSpace(in.Keywords); kw != "" {
		like := "%" + kw + "%"
		query = query.Where(
			"name LIKE ? OR address LIKE ? OR note LIKE ? OR provider LIKE ? OR host LIKE ?",
			like, like, like, like, like,
		)
	}
	if k := strings.TrimSpace(string(in.Kind)); k != "" {
		query = query.Where("kind = ?", k)
	}
	if s := strings.TrimSpace(string(in.Status)); s != "" {
		query = query.Where("status = ?", s)
	}
	if pool := strings.TrimSpace(in.Pool); pool != "" {
		query = query.Where("pool = ?", pool)
	}
	if in.Enabled != nil {
		query = query.Where("enabled = ?", *in.Enabled)
	}
	if in.InjectOnDeploy != nil {
		query = query.Where("inject_on_deploy = ?", *in.InjectOnDeploy)
	}
	if sm := strings.TrimSpace(string(in.ShareMode)); sm != "" {
		if sm == string(facility.SHARE_SHARED) {
			query = query.Where("share_mode = ? OR share_mode = '' OR share_mode IS NULL", facility.SHARE_SHARED)
		} else if sm == string(facility.SHARE_NAMESPACE) || sm == string(facility.SHARE_DEDICATED) {
			query = query.Where("share_mode IN ?", []string{string(facility.SHARE_NAMESPACE), string(facility.SHARE_DEDICATED)})
		} else {
			query = query.Where("share_mode = ?", sm)
		}
	}

	if err := query.Count(&set.Total).Error; err != nil {
		return nil, err
	}
	err := query.Order("sort_order asc, create_at desc").
		Offset(int(in.ComputeOffset())).
		Limit(int(in.PageSize)).
		Find(&set.Items).Error
	if err != nil {
		return nil, err
	}
	return set, nil
}

func (i *FacilityServiceImpl) DescribeFacility(ctx context.Context, in *facility.DescribeFacilityRequest) (*facility.Facility, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	if err := in.Validate(); err != nil {
		return nil, exception.NewBadRequest("参数校验错误: %s", err)
	}
	// 读请求内按 facilities id 收敛 ✓（实测发版单详情一次 132 次 / 去重仅 3 个 ✗）。
	// 返回值在请求内共享，**调用方必须只读** ✓。
	return reqcache.Memo(ctx, reqcache.Join("cmdb.facility.Describe", in.FacilityId), func() (*facility.Facility, error) {
		ins, err := i.getFacility(ctx, in.FacilityId)
		if err != nil {
			return nil, err
		}
		if _, err := environment.GetService().DescribeEnvironment(ctx, environment.NewDescribeEnvironmentRequest(ins.EnvironmentId)); err != nil {
			return nil, err
		}
		return ins, nil
	})
}

func (i *FacilityServiceImpl) DeleteFacility(ctx context.Context, in *facility.DeleteFacilityRequest) (*facility.Facility, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	if err := in.Validate(); err != nil {
		return nil, exception.NewBadRequest("参数校验错误: %s", err)
	}
	ins, err := i.getFacility(ctx, in.FacilityId)
	if err != nil {
		return nil, err
	}
	if _, err := i.requireOwnedEnvironment(ctx, ins.EnvironmentId, in.Namespace); err != nil {
		return nil, err
	}
	if err := datasource.DBFromCtx(ctx).Where("id = ?", ins.Id).Delete(&facility.Facility{}).Error; err != nil {
		return nil, err
	}
	_ = i.syncEnvK8sClusterRefs(ctx, ins.EnvironmentId)

	event.Record(ctx, event.NewEventSpec().
		SetNamespace(event.GlobalAuditNamespace()).
		SetType(event.TypeFacilityDeleted).
		SetResourceKind(event.ResourceKindFacility).
		SetResourceName(ins.Name).
		SetMessage("删除公共设施").
		SetOperator(in.Operator).
		SetLabel(event.LabelEnvironmentID, ins.EnvironmentId).
		SetLabel(event.LabelFacilityID, ins.Id))

	return ins, nil
}

func (i *FacilityServiceImpl) DeleteByEnvironment(ctx context.Context, environmentID string) error {
	environmentID = strings.TrimSpace(environmentID)
	if environmentID == "" {
		return nil
	}
	return datasource.DBFromCtx(ctx).Where("environment_id = ?", environmentID).Delete(&facility.Facility{}).Error
}

// syncEnvK8sClusterRefs 用 kind=kubernetes 的设施 Id 回写 Environment.cluster_refs（索引）。
func (i *FacilityServiceImpl) syncEnvK8sClusterRefs(ctx context.Context, environmentID string) error {
	environmentID = strings.TrimSpace(environmentID)
	if environmentID == "" {
		return nil
	}
	var ids []string
	db := datasource.DBFromCtx(ctx)
	if err := db.Model(&facility.Facility{}).
		Where("environment_id = ? AND kind = ?", environmentID, facility.KIND_KUBERNETES).
		Order("create_at ASC").
		Pluck("id", &ids).Error; err != nil {
		return err
	}
	if ids == nil {
		ids = []string{}
	}
	raw, err := json.Marshal(ids)
	if err != nil {
		return err
	}
	return db.Model(&environment.Environment{}).
		Where("id = ?", environmentID).
		Update("cluster_refs", string(raw)).Error
}

func (i *FacilityServiceImpl) getFacility(ctx context.Context, id string) (*facility.Facility, error) {
	ins := &facility.Facility{}
	err := datasource.DBFromCtx(ctx).Where("id = ?", id).First(ins).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, exception.NewNotFound("facility %s not found", id)
		}
		return nil, err
	}
	return ins, nil
}

// requireOwnedEnvironment 写操作：仅环境归属空间可管理。
func (i *FacilityServiceImpl) requireOwnedEnvironment(ctx context.Context, envID, ns string) (*environment.Environment, error) {
	req := environment.NewDescribeEnvironmentRequest(envID)
	req.Namespace = ns
	env, err := environment.GetService().DescribeEnvironment(ctx, req)
	if err != nil {
		return nil, err
	}
	// Describe 按可见性放行；写权限需归属当前空间
	ns = strings.TrimSpace(ns)
	if ns != "" && env.Namespace != ns {
		return nil, exception.NewPermissionDeny("仅环境归属空间可管理公共设施")
	}
	return env, nil
}

func snapshotFacility(ins *facility.Facility) facility.Facility {
	before := *ins
	before.Labels = cloneStringMap(ins.Labels)
	before.Owners = append([]string(nil), ins.Owners...)
	return before
}

func cloneStringMap(in map[string]string) map[string]string {
	if in == nil {
		return map[string]string{}
	}
	out := make(map[string]string, len(in))
	for k, v := range in {
		out[k] = v
	}
	return out
}
