package impl

import (
	"context"
	"github.com/infraboard/shipdeck/server/flow/event"
	"github.com/infraboard/shipdeck/server/mcenter/namespace"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"github.com/infraboard/mcube/v2/tools/diff"
	"github.com/infraboard/mcube/v2/types"
	"gorm.io/gorm"
)

var codePattern = regexp.MustCompile(`^[a-z][a-z0-9_]{1,62}$`)

func (i *NamespaceServiceImpl) CreateNamespace(ctx context.Context, in *namespace.CreateNamespaceRequest) (*namespace.Namespace, error) {
	if err := in.Validate(); err != nil {
		return nil, err
	}
	if err := validateCode(in.Code); err != nil {
		return nil, err
	}
	if in.OwnerUserId == 0 {
		return nil, exception.NewBadRequest("owner_user_id is required")
	}
	if in.Labels == nil {
		in.Labels = map[string]string{}
	}
	if in.Extras == nil {
		in.Extras = map[string]string{}
	}
	in.Code = strings.TrimSpace(in.Code)
	in.Name = strings.TrimSpace(in.Name)
	if namespace.IsReservedNamespaceCode(in.Code) {
		return nil, exception.NewBadRequest("空间编码 %s 为系统保留，不允许手工创建", in.Code)
	}

	db := datasource.DBFromCtx(ctx)
	if err := ensureUnique(db, 0, in.Code, in.Name); err != nil {
		return nil, err
	}

	ins := namespace.NewNamespace()
	ins.CreateNamespaceRequest = *in
	if err := db.Create(ins).Error; err != nil {
		return nil, err
	}

	event.Record(ctx, event.NewEventSpec().
		SetNamespace(event.GlobalAuditNamespace()).
		SetType(event.TypeNamespaceCreated).
		SetResourceKind(event.ResourceKindNamespace).
		SetResourceName(ins.Code).
		SetMessage(fmt.Sprintf("创建项目空间 %s", ins.Name)).
		SetOperator(ins.CreateBy).
		SetLabel(event.LabelNamespaceID, strconv.FormatUint(ins.Id, 10)))

	return ins, nil
}

func (i *NamespaceServiceImpl) QueryNamespace(ctx context.Context, in *namespace.QueryNamespaceRequest) (*types.Set[*namespace.Namespace], error) {
	set := types.New[*namespace.Namespace]()

	query := datasource.DBFromCtx(ctx).Model(&namespace.Namespace{})
	if len(in.NamespaceIds) > 0 {
		query = query.Where("id IN ?", in.NamespaceIds)
	}
	if len(in.Codes) > 0 {
		query = query.Where("code IN ?", in.Codes)
	}
	if in.OwnerUserId > 0 {
		query = query.Where("owner_user_id = ?", in.OwnerUserId)
	}
	if in.Enabled != nil {
		query = query.Where("enabled = ?", *in.Enabled)
	}
	if kw := strings.TrimSpace(in.Keywords); kw != "" {
		like := "%" + kw + "%"
		query = query.Where(
			"name LIKE ? OR code LIKE ? OR description LIKE ? OR CAST(labels AS CHAR) LIKE ?",
			like, like, like, like,
		)
	}

	if err := query.Count(&set.Total).Error; err != nil {
		return nil, err
	}

	err := query.
		Order("created_at desc").
		Offset(int(in.ComputeOffset())).
		Limit(int(in.PageSize)).
		Find(&set.Items).
		Error
	if err != nil {
		return nil, err
	}
	return set, nil
}

func (i *NamespaceServiceImpl) DescribeNamespace(ctx context.Context, in *namespace.DescribeNamespaceRequest) (*namespace.Namespace, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	ins := &namespace.Namespace{}
	db := datasource.DBFromCtx(ctx)
	switch {
	case in.Id != 0:
		if err := db.Where("id = ?", in.Id).First(ins).Error; err != nil {
			if err == gorm.ErrRecordNotFound {
				return nil, exception.NewNotFound("namespace %d not found", in.Id)
			}
			return nil, err
		}
	case strings.TrimSpace(in.Code) != "":
		code := strings.TrimSpace(in.Code)
		if err := db.Where("code = ?", code).First(ins).Error; err != nil {
			if err == gorm.ErrRecordNotFound {
				return nil, exception.NewNotFound("namespace %s not found", code)
			}
			return nil, err
		}
	default:
		return nil, exception.NewBadRequest("id or code is required")
	}
	return ins, nil
}

func (i *NamespaceServiceImpl) UpdateNamespace(ctx context.Context, in *namespace.UpdateNamespaceRequest) (*namespace.Namespace, error) {
	if in.Id == 0 {
		return nil, exception.NewBadRequest("id is required")
	}
	if err := in.Validate(); err != nil {
		return nil, err
	}
	if in.OwnerUserId == 0 {
		return nil, exception.NewBadRequest("owner_user_id is required")
	}
	if in.Labels == nil {
		in.Labels = map[string]string{}
	}
	if in.Extras == nil {
		in.Extras = map[string]string{}
	}
	in.Name = strings.TrimSpace(in.Name)
	if in.Name == "" {
		return nil, exception.NewBadRequest("name is required")
	}

	descReq := namespace.NewDescribeNamespaceRequest()
	descReq.SetId(in.Id)
	ins, err := i.DescribeNamespace(ctx, descReq)
	if err != nil {
		return nil, err
	}

	// code 创建后不可修改，引用以 code 为准
	reqCode := strings.TrimSpace(in.Code)
	if reqCode != "" && reqCode != ins.Code {
		return nil, exception.NewBadRequest("namespace code cannot be changed")
	}
	in.Code = ins.Code

	beforeSpec := snapshotNamespaceSpec(ins)

	now := time.Now()
	createBy := ins.CreateBy
	ins.CreateNamespaceRequest = in.CreateNamespaceRequest
	ins.Code = in.Code
	if strings.TrimSpace(ins.CreateBy) == "" {
		ins.CreateBy = createBy
	}
	ins.UpdatedAt = &now
	if err := datasource.DBFromCtx(ctx).Save(ins).Error; err != nil {
		return nil, err
	}

	base := event.NewEventSpec().
		SetNamespace(event.GlobalAuditNamespace()).
		SetType(event.TypeNamespaceUpdated).
		SetResourceKind(event.ResourceKindNamespace).
		SetResourceName(ins.Code).
		SetMessage(fmt.Sprintf("更新项目空间 %s", ins.Name)).
		SetOperator(in.UpdateBy).
		SetLabel(event.LabelNamespaceID, strconv.FormatUint(ins.Id, 10))
	event.RecordResourceChange(ctx, base, beforeSpec, ins.CreateNamespaceRequest, &diff.Options{OnlyTaggedFields: true})

	return ins, nil
}

func (i *NamespaceServiceImpl) DeleteNamespace(ctx context.Context, in *namespace.DeleteNamespaceRequest) (*namespace.Namespace, error) {
	if in.Id == 0 {
		return nil, exception.NewBadRequest("id is required")
	}

	descReq := namespace.NewDescribeNamespaceRequest()
	descReq.SetId(in.Id)
	ins, err := i.DescribeNamespace(ctx, descReq)
	if err != nil {
		return nil, err
	}
	if ins.IsProtected() {
		return nil, exception.NewBadRequest("系统内置空间（%s）不允许删除", ins.Code)
	}

	if err := datasource.DBFromCtx(ctx).
		Where("id = ?", in.Id).
		Delete(&namespace.Namespace{}).Error; err != nil {
		return nil, err
	}

	event.Record(ctx, event.NewEventSpec().
		SetNamespace(event.GlobalAuditNamespace()).
		SetType(event.TypeNamespaceDeleted).
		SetResourceKind(event.ResourceKindNamespace).
		SetResourceName(ins.Code).
		SetMessage(fmt.Sprintf("删除项目空间 %s", ins.Name)).
		SetOperator(in.Operator).
		SetLabel(event.LabelNamespaceID, strconv.FormatUint(ins.Id, 10)))

	return ins, nil
}

func validateCode(code string) error {
	code = strings.TrimSpace(code)
	if !codePattern.MatchString(code) {
		return exception.NewBadRequest("code must be lowercase, start with a letter, and only contain a-z, 0-9, underscore")
	}
	return nil
}

func ensureUnique(db *gorm.DB, excludeID uint64, code, _ string) error {
	var count int64
	q := db.Model(&namespace.Namespace{}).Where("code = ?", code)
	if excludeID > 0 {
		q = q.Where("id <> ?", excludeID)
	}
	if err := q.Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return exception.NewConflict("namespace code %s already exists", code)
	}
	return nil
}

func snapshotNamespaceSpec(ins *namespace.Namespace) namespace.CreateNamespaceRequest {
	spec := ins.CreateNamespaceRequest
	spec.Labels = cloneStringMap(ins.Labels)
	spec.Extras = cloneStringMap(ins.Extras)
	return spec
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
