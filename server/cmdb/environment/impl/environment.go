package impl

import (
	"context"
	"strings"
	"time"

	"github.com/infraboard/shipdeck/server/cmdb/environment"
	"github.com/infraboard/shipdeck/server/flow/event"
	"github.com/infraboard/shipdeck/server/mcenter/namespace"
	"github.com/infraboard/shipdeck/server/pkg/reqcache"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"github.com/infraboard/mcube/v2/tools/diff"
	"github.com/infraboard/mcube/v2/types"
	"gorm.io/gorm"
)

func (i *EnvironmentServiceImpl) CreateEnvironment(ctx context.Context, in *environment.CreateEnvironmentRequest) (*environment.Environment, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	in.Normalize()
	if err := in.Validate(); err != nil {
		return nil, exception.NewBadRequest("参数校验错误: %s", err)
	}

	db := datasource.DBFromCtx(ctx)
	var count int64
	if err := db.Model(&environment.Environment{}).
		Where("namespace = ? AND name = ?", in.Namespace, in.Name).
		Count(&count).Error; err != nil {
		return nil, err
	}
	if count > 0 {
		return nil, exception.NewConflict("environment %s already exists in namespace %s", in.Name, in.Namespace)
	}
	// 公共环境名称全局唯一，避免跨空间同名冲突
	if in.Visibility == environment.VISIBILITY_PUBLIC {
		if err := db.Model(&environment.Environment{}).
			Where("visibility = ? AND name = ?", environment.VISIBILITY_PUBLIC, in.Name).
			Count(&count).Error; err != nil {
			return nil, err
		}
		if count > 0 {
			return nil, exception.NewConflict("public environment name %s already exists", in.Name)
		}
	}

	ins := environment.NewEnvironment(in.CreateEnvironmentSpec)
	ins.APIEndpoint = ""
	ins.CredentialSecretId = ""
	ins.ClusterRefs = []string{}
	if err := db.Create(ins).Error; err != nil {
		return nil, err
	}

	event.Record(ctx, event.NewEventSpec().
		SetNamespace(event.GlobalAuditNamespace()).
		SetType(event.TypeEnvironmentCreated).
		SetResourceKind(event.ResourceKindEnvironment).
		SetResourceName(ins.Name).
		SetMessage("创建环境").
		SetOperator(ins.CreateBy).
		SetLabel(event.LabelEnvironmentID, ins.Id))

	return ins, nil
}

func (i *EnvironmentServiceImpl) UpdateEnvironment(ctx context.Context, in *environment.UpdateEnvironmentRequest) (*environment.Environment, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	in.Normalize()

	// 变更仅归属空间可操作
	ins, err := i.getOwnedEnvironment(ctx, in.EnvironmentId, in.Namespace)
	if err != nil {
		return nil, err
	}

	if in.Visibility == environment.VISIBILITY_PRIVATE {
		in.VisibleNamespaces = ensureOwnerVisible(in.VisibleNamespaces, ins.Namespace)
	}
	ins.Normalize()
	if err := in.ValidateWithCurrent(ins.Status); err != nil {
		return nil, exception.NewBadRequest("参数校验错误: %s", err)
	}
	if err := environment.ValidatePurposeForType(ins.Type, in.Purpose); err != nil {
		return nil, err
	}

	if in.Visibility == environment.VISIBILITY_PUBLIC {
		var count int64
		if err := datasource.DBFromCtx(ctx).Model(&environment.Environment{}).
			Where("visibility = ? AND name = ? AND id <> ?", environment.VISIBILITY_PUBLIC, ins.Name, ins.Id).
			Count(&count).Error; err != nil {
			return nil, err
		}
		if count > 0 {
			return nil, exception.NewConflict("public environment name %s already exists", ins.Name)
		}
	}

	before := snapshotEnvironment(ins)

	// cluster_refs 仅由 kubernetes 公共设施回写，客户端不可覆盖
	keptClusterRefs := append([]string(nil), ins.ClusterRefs...)

	ins.UpdateEnvironmentSpec = in.UpdateEnvironmentSpec
	ins.APIEndpoint = ""
	ins.CredentialSecretId = ""
	ins.ClusterRefs = keptClusterRefs
	if inter := environment.RoleIntersection(
		environment.ResolveApproverRoles(ins),
		environment.ResolveExecutorRoles(ins),
	); len(inter) > 0 {
		i.log.Warn().
			Str("environment_id", ins.Id).
			Strs("overlap", inter).
			Msg("SoD approver_roles and executor_roles overlap; critical apps may want empty intersection")
	}
	if in.ResourceReleaseStatus == environment.RELEASE_RELEASED ||
		in.ResourceReleaseStatus == environment.RELEASE_EXTERNAL {
		if in.ResourceReleasedAt != nil {
			ins.ResourceReleasedAt = in.ResourceReleasedAt
		} else if ins.ResourceReleasedAt == nil {
			t := time.Now()
			ins.ResourceReleasedAt = &t
		}
	}
	if in.Status != "" {
		ins.Status = in.Status
	}
	now := time.Now()
	ins.UpdateAt = &now
	ins.UpdateBy = in.UpdateBy

	if err := datasource.DBFromCtx(ctx).Where("id = ?", ins.Id).Save(ins).Error; err != nil {
		return nil, err
	}
	ins.Normalize()

	base := event.NewEventSpec().
		SetNamespace(event.GlobalAuditNamespace()).
		SetType(event.TypeEnvironmentUpdated).
		SetResourceKind(event.ResourceKindEnvironment).
		SetResourceName(ins.Name).
		SetMessage("更新环境").
		SetOperator(in.UpdateBy).
		SetLabel(event.LabelEnvironmentID, ins.Id)
	event.RecordResourceChange(ctx, base, before, *ins, &diff.Options{OnlyTaggedFields: true})

	return ins, nil
}

func (i *EnvironmentServiceImpl) QueryEnvironment(ctx context.Context, in *environment.QueryEnvironmentRequest) (*types.Set[*environment.Environment], error) {
	if in == nil {
		in = environment.NewQueryEnvironmentRequest()
	}
	if in.PageRequest == nil {
		in.PageRequest = environment.NewQueryEnvironmentRequest().PageRequest
	}

	set := types.New[*environment.Environment]()
	db := datasource.DBFromCtx(ctx)
	query := db.Model(&environment.Environment{})

	ns := strings.TrimSpace(in.Namespace)
	if ns == "" {
		ns = namespace.DEFAULT_NS_NAME
	}
	query = applyVisibleScope(query, db.Dialector.Name(), ns)

	if kw := strings.TrimSpace(in.Keywords); kw != "" {
		like := "%" + kw + "%"
		query = query.Where(
			"name LIKE ? OR display_name LIKE ? OR description LIKE ? OR region LIKE ?",
			like, like, like, like,
		)
	}
	if t := strings.TrimSpace(string(in.Type)); t != "" {
		query = query.Where("type = ?", t)
	}
	if p := strings.TrimSpace(string(in.Purpose)); p != "" {
		query = query.Where("purpose = ?", environment.NormalizePurpose(environment.PURPOSE(p)))
	}
	if p := strings.TrimSpace(string(in.Provider)); p != "" {
		query = query.Where("provider = ?", p)
	}
	if s := strings.TrimSpace(string(in.Status)); s != "" {
		st := environment.NormalizeStatus(environment.STATUS(s))
		switch st {
		case environment.STATUS_SUNSETTING:
			query = query.Where("status IN ?", []string{
				string(environment.STATUS_SUNSETTING), "deprecating",
			})
		case environment.STATUS_RETIRED:
			query = query.Where("status IN ?", []string{
				string(environment.STATUS_RETIRED), "disabled",
			})
		default:
			query = query.Where("status = ?", st)
		}
	}
	if v := strings.TrimSpace(string(in.Visibility)); v != "" {
		query = query.Where("visibility = ?", v)
	}
	if in.IsProduction != nil {
		query = query.Where("is_production = ?", *in.IsProduction)
	}

	if err := query.Count(&set.Total).Error; err != nil {
		return nil, err
	}

	err := query.
		Order("sort_order asc, create_at desc").
		Offset(int(in.ComputeOffset())).
		Limit(int(in.PageSize)).
		Find(&set.Items).
		Error
	if err != nil {
		return nil, err
	}
	for _, item := range set.Items {
		item.Normalize()
	}
	return set, nil
}

func (i *EnvironmentServiceImpl) DescribeEnvironment(ctx context.Context, in *environment.DescribeEnvironmentRequest) (*environment.Environment, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	if err := in.Validate(); err != nil {
		return nil, exception.NewBadRequest("参数校验错误: %s", err)
	}
	idOrName := strings.TrimSpace(in.IdOrName)
	ns := strings.TrimSpace(in.Namespace)
	if ns == "" {
		ns = namespace.DEFAULT_NS_NAME
	}

	// 读请求内按 (idOrName, ns) 收敛 ✓：发版单详情一次请求会 Describe 同一个环境上百次 ✗（实测 157 次 / 去重仅 3 个）。
	// 返回值在请求内共享，**调用方必须只读** ✓（与 describeArtifactCached 同一约定）。
	return reqcache.Memo(ctx, reqcache.Join("cmdb.environment.Describe", idOrName, ns), func() (*environment.Environment, error) {
		ins := &environment.Environment{}
		db := datasource.DBFromCtx(ctx)
		err := db.Where("id = ?", idOrName).First(ins).Error
		if err == gorm.ErrRecordNotFound {
			q := applyVisibleScope(db.Model(&environment.Environment{}), db.Dialector.Name(), ns).
				Where("name = ?", idOrName)
			err = q.First(ins).Error
		}
		if err != nil {
			if err == gorm.ErrRecordNotFound {
				return nil, exception.NewNotFound("environment %s not found", idOrName)
			}
			return nil, err
		}
		if !ins.VisibleTo(ns) {
			return nil, exception.NewNotFound("environment %s not found", idOrName)
		}
		ins.Normalize()
		return ins, nil
	})
}

func (i *EnvironmentServiceImpl) DeleteEnvironment(ctx context.Context, in *environment.DeleteEnvironmentRequest) (*environment.Environment, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	if err := in.Validate(); err != nil {
		return nil, exception.NewBadRequest("参数校验错误: %s", err)
	}

	ins, err := i.getOwnedEnvironment(ctx, in.EnvironmentId, in.Namespace)
	if err != nil {
		return nil, err
	}
	db := datasource.DBFromCtx(ctx)
	if err := db.Exec("DELETE FROM cmdb_facilities WHERE environment_id = ?", ins.Id).Error; err != nil {
		return nil, err
	}
	if err := db.Where("id = ?", ins.Id).Delete(&environment.Environment{}).Error; err != nil {
		return nil, err
	}

	event.Record(ctx, event.NewEventSpec().
		SetNamespace(event.GlobalAuditNamespace()).
		SetType(event.TypeEnvironmentDeleted).
		SetResourceKind(event.ResourceKindEnvironment).
		SetResourceName(ins.Name).
		SetMessage("删除环境").
		SetOperator(in.Operator).
		SetLabel(event.LabelEnvironmentID, ins.Id))

	return ins, nil
}

// getOwnedEnvironment 仅归属空间可管理（更新 / 删除）。
func (i *EnvironmentServiceImpl) getOwnedEnvironment(ctx context.Context, id, ns string) (*environment.Environment, error) {
	ins := &environment.Environment{}
	q := datasource.DBFromCtx(ctx).Where("id = ?", id)
	if ns = strings.TrimSpace(ns); ns != "" {
		if ns == namespace.DEFAULT_NS_NAME {
			q = q.Where("namespace = ? OR namespace = '' OR namespace IS NULL", ns)
		} else {
			q = q.Where("namespace = ?", ns)
		}
	}
	if err := q.First(ins).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, exception.NewNotFound("environment %s not found", id)
		}
		return nil, err
	}
	return ins, nil
}

func ensureOwnerVisible(items []string, ownerNS string) []string {
	ownerNS = strings.TrimSpace(ownerNS)
	seen := map[string]struct{}{}
	out := make([]string, 0, len(items)+1)
	for _, item := range items {
		item = strings.TrimSpace(item)
		if item == "" {
			continue
		}
		if _, ok := seen[item]; ok {
			continue
		}
		seen[item] = struct{}{}
		out = append(out, item)
	}
	if ownerNS != "" {
		if _, ok := seen[ownerNS]; !ok {
			out = append(out, ownerNS)
		}
	}
	return out
}

// applyVisibleScope：当前空间可见 = 公共 OR 归属本空间 OR 私有白名单包含本空间
func applyVisibleScope(query *gorm.DB, dialect, ns string) *gorm.DB {
	switch dialect {
	case "postgres":
		return query.Where(
			`visibility = ? OR namespace = ? OR visible_namespaces::jsonb @> to_jsonb(ARRAY[?]::text[])`,
			environment.VISIBILITY_PUBLIC, ns, ns,
		)
	case "mysql":
		return query.Where(
			"visibility = ? OR namespace = ? OR JSON_CONTAINS(visible_namespaces, JSON_QUOTE(?), '$')",
			environment.VISIBILITY_PUBLIC, ns, ns,
		)
	case "sqlite":
		return query.Where(
			`visibility = ? OR namespace = ? OR EXISTS (
				SELECT 1 FROM json_each(visible_namespaces) WHERE value = ?
			)`,
			environment.VISIBILITY_PUBLIC, ns, ns,
		)
	default:
		// 兜底：仅按归属空间（避免未知方言误放行）
		return query.Where("namespace = ?", ns)
	}
}

func snapshotEnvironment(ins *environment.Environment) environment.Environment {
	before := *ins
	before.Labels = cloneStringMap(ins.Labels)
	before.Extension = cloneStringMap(ins.Extension)
	before.VisibleNamespaces = append([]string(nil), ins.VisibleNamespaces...)
	before.ClusterRefs = append([]string(nil), ins.ClusterRefs...)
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
