package impl

import (
	"context"
	"strings"

	"github.com/infraboard/shipdeck/server/flow/template"
	"github.com/infraboard/shipdeck/server/mcenter/namespace"

	"github.com/google/uuid"
	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"github.com/infraboard/mcube/v2/types"
	"gorm.io/gorm"
)

func (i *TemplateServiceImpl) CreateTemplate(ctx context.Context, req *template.CreateTemplateRequest) (*template.Template, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	ins := &template.Template{
		ID:           uuid.NewString(),
		Creator:      strings.TrimSpace(req.Creator),
		TemplateSpec: req.TemplateSpec,
	}
	ins.InitDefaults()
	if err := datasource.DBFromCtx(ctx).Create(ins).Error; err != nil {
		return nil, err
	}
	return ins, nil
}

func (i *TemplateServiceImpl) UpdateTemplate(ctx context.Context, req *template.UpdateTemplateRequest) (*template.Template, error) {
	if req == nil {
		return nil, exception.NewBadRequest("request required")
	}
	old, err := i.DescribeTemplate(ctx, &template.DescribeTemplateRequest{
		Id:        req.Id,
		Namespace: req.Namespace,
	})
	if err != nil {
		return nil, err
	}
	template.MergeTemplateSpecBoolsFromStored(&req.TemplateSpec, &old.TemplateSpec)
	if err := req.Validate(); err != nil {
		return nil, err
	}
	old.TemplateSpec = req.TemplateSpec
	old.InitDefaults()
	if err := datasource.DBFromCtx(ctx).Save(old).Error; err != nil {
		return nil, err
	}
	return old, nil
}

func (i *TemplateServiceImpl) DeleteTemplate(ctx context.Context, req *template.DeleteTemplateRequest) error {
	if err := req.Validate(); err != nil {
		return err
	}
	query := datasource.DBFromCtx(ctx).Where("id = ?", strings.TrimSpace(req.Id))
	if ns := strings.TrimSpace(req.Namespace); ns != "" {
		query = query.Where("namespace = ?", ns)
	}
	res := query.Delete(&template.Template{})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return exception.NewNotFound("template %s not found", req.Id)
	}
	return nil
}

func (i *TemplateServiceImpl) DescribeTemplate(ctx context.Context, req *template.DescribeTemplateRequest) (*template.Template, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	ins := &template.Template{}
	query := datasource.DBFromCtx(ctx).Where("id = ?", strings.TrimSpace(req.Id))
	if ns := strings.TrimSpace(req.Namespace); ns != "" {
		query = query.Where("namespace = ?", ns)
	}
	if err := query.First(ins).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, exception.NewNotFound("template %s not found", req.Id)
		}
		return nil, err
	}
	ins.InitDefaults()
	return ins, nil
}

func (i *TemplateServiceImpl) QueryTemplate(ctx context.Context, req *template.QueryTemplateRequest) (*types.Set[*template.Template], error) {
	if req == nil {
		req = template.NewQueryTemplateRequest()
	}
	set := types.New[*template.Template]()
	query := datasource.DBFromCtx(ctx).Model(&template.Template{})

	ns := strings.TrimSpace(req.Namespace)
	if ns == "" {
		ns = namespace.DEFAULT_NS_NAME
	}
	query = query.Where("namespace = ?", ns)

	if kw := strings.TrimSpace(req.Keywords); kw != "" {
		like := "%" + kw + "%"
		query = query.Where("name LIKE ? OR description LIKE ? OR id LIKE ?", like, like, like)
	}
	if cat := strings.TrimSpace(req.Catalog); cat != "" {
		query = query.Where("catalog = ? OR catalog = ?", cat, template.CatalogWildcard)
	}
	if req.Enabled != nil {
		query = query.Where("enabled = ?", *req.Enabled)
	}
	if req.IsPublic != nil {
		query = query.Where("is_public = ?", *req.IsPublic)
	}

	query = query.Order("create_at DESC")
	if err := query.Count(&set.Total).Error; err != nil {
		return nil, err
	}
	if req.PageRequest != nil {
		query = query.Offset(int(req.ComputeOffset())).Limit(int(req.PageSize))
	}
	if err := query.Find(&set.Items).Error; err != nil {
		return nil, err
	}
	for _, item := range set.Items {
		if item != nil {
			item.InitDefaults()
		}
	}
	return set, nil
}

func (i *TemplateServiceImpl) QueryTemplateCatalogOptions(ctx context.Context) (*template.CatalogOptionsResponse, error) {
	return template.DefaultCatalogOptions(), nil
}
