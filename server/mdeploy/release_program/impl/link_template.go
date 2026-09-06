package impl

import (
	"context"
	"strings"
	"time"

	releaseprogram "github.com/infraboard/shipdeck/server/mdeploy/release_program"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"github.com/infraboard/mcube/v2/types"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func (i *ReleaseProgramServiceImpl) GetCatalog(ctx context.Context, namespace string) (*releaseprogram.ReleaseProgramCatalog, error) {
	cat := releaseprogram.DefaultReleaseProgramCatalog()
	if err := i.EnsureDefaultLinkTemplates(ctx, namespace); err != nil {
		return nil, err
	}
	templates, err := i.listLinkTemplates(ctx, namespace)
	if err != nil {
		return nil, err
	}
	cat.LinkTemplates = templates
	return cat, nil
}

func (i *ReleaseProgramServiceImpl) EnsureDefaultLinkTemplates(ctx context.Context, namespace string) error {
	namespace = strings.TrimSpace(namespace)
	if namespace == "" {
		return nil
	}
	var count int64
	if err := datasource.DBFromCtx(ctx).Model(&releaseprogram.LinkTemplateRecord{}).
		Where("namespace = ?", namespace).
		Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return nil
	}
	seeds := releaseprogram.MaterializeBuiltinSeeds(namespace)
	rows := make([]*releaseprogram.LinkTemplateRecord, 0, len(seeds))
	for idx := range seeds {
		row := seeds[idx]
		rows = append(rows, &row)
	}
	// 并发 Ensure / 历史全局 id 残留时忽略冲突，避免 Error 1062 打断 catalog
	return datasource.DBFromCtx(ctx).
		Clauses(clause.OnConflict{DoNothing: true}).
		Create(&rows).Error
}

func (i *ReleaseProgramServiceImpl) CreateLinkTemplate(ctx context.Context, in *releaseprogram.CreateLinkTemplateRequest) (*releaseprogram.LinkTemplate, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	in.Normalize()
	if err := in.Validate(); err != nil {
		return nil, err
	}
	row := releaseprogram.NewLinkTemplateRecord(in.Namespace, in.CreateBy, *in)
	if err := datasource.DBFromCtx(ctx).Create(row).Error; err != nil {
		return nil, err
	}
	out := row.ToLinkTemplate()
	return &out, nil
}

func (i *ReleaseProgramServiceImpl) QueryLinkTemplate(ctx context.Context, in *releaseprogram.QueryLinkTemplateRequest) (*types.Set[*releaseprogram.LinkTemplate], error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	namespace := strings.TrimSpace(in.Namespace)
	if namespace == "" {
		return nil, exception.NewBadRequest("namespace is required")
	}
	if err := i.EnsureDefaultLinkTemplates(ctx, namespace); err != nil {
		return nil, err
	}
	set := types.New[*releaseprogram.LinkTemplate]()
	query := datasource.DBFromCtx(ctx).Model(&releaseprogram.LinkTemplateRecord{}).
		Where("namespace = ?", namespace)
	if kw := strings.TrimSpace(in.Keywords); kw != "" {
		like := "%" + kw + "%"
		query = query.Where("name LIKE ? OR description LIKE ? OR id LIKE ?", like, like, like)
	}
	if err := query.Count(&set.Total).Error; err != nil {
		return nil, err
	}
	var rows []releaseprogram.LinkTemplateRecord
	if err := query.Order("create_at asc").
		Offset(int(in.ComputeOffset())).
		Limit(int(in.PageSize)).
		Find(&rows).Error; err != nil {
		return nil, err
	}
	for _, row := range rows {
		tpl := row.ToLinkTemplate()
		set.Items = append(set.Items, &tpl)
	}
	return set, nil
}

func (i *ReleaseProgramServiceImpl) DescribeLinkTemplate(ctx context.Context, in *releaseprogram.DescribeLinkTemplateRequest) (*releaseprogram.LinkTemplate, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	if err := in.Validate(); err != nil {
		return nil, err
	}
	row, err := i.getLinkTemplateByID(ctx, in.LinkTemplateId, in.Namespace)
	if err != nil {
		return nil, err
	}
	out := row.ToLinkTemplate()
	return &out, nil
}

func (i *ReleaseProgramServiceImpl) UpdateLinkTemplate(ctx context.Context, id string, in *releaseprogram.UpdateLinkTemplateRequest) (*releaseprogram.LinkTemplate, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	in.Normalize()
	if err := in.Validate(); err != nil {
		return nil, err
	}
	row, err := i.getLinkTemplateByID(ctx, id, in.Namespace)
	if err != nil {
		return nil, err
	}
	row.Name = in.Name
	row.Description = in.Description
	row.DefaultSessionType = in.DefaultSessionType
	row.Members = append([]releaseprogram.LinkTemplateMember(nil), in.Members...)
	row.EntryPhase = in.EntryPhase
	now := time.Now()
	row.UpdateAt = &now
	if err := datasource.DBFromCtx(ctx).Save(row).Error; err != nil {
		return nil, err
	}
	out := row.ToLinkTemplate()
	return &out, nil
}

func (i *ReleaseProgramServiceImpl) DeleteLinkTemplate(ctx context.Context, in *releaseprogram.DeleteLinkTemplateRequest) error {
	if in == nil {
		return exception.NewBadRequest("request is required")
	}
	if err := in.Validate(); err != nil {
		return err
	}
	row, err := i.getLinkTemplateByID(ctx, in.LinkTemplateId, in.Namespace)
	if err != nil {
		return err
	}
	return datasource.DBFromCtx(ctx).Delete(row).Error
}

func (i *ReleaseProgramServiceImpl) getLinkTemplateByID(ctx context.Context, id, namespace string) (*releaseprogram.LinkTemplateRecord, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return nil, exception.NewBadRequest("link_template_id is required")
	}
	var row releaseprogram.LinkTemplateRecord
	q := datasource.DBFromCtx(ctx).Where("id = ?", id)
	if ns := strings.TrimSpace(namespace); ns != "" {
		q = q.Where("namespace = ?", ns)
	}
	if err := q.First(&row).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, exception.NewNotFound("link template %s not found", id)
		}
		return nil, err
	}
	return &row, nil
}

func (i *ReleaseProgramServiceImpl) listLinkTemplates(ctx context.Context, namespace string) ([]releaseprogram.LinkTemplate, error) {
	namespace = strings.TrimSpace(namespace)
	if namespace == "" {
		return nil, nil
	}
	var rows []releaseprogram.LinkTemplateRecord
	if err := datasource.DBFromCtx(ctx).
		Where("namespace = ?", namespace).
		Order("create_at asc").
		Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]releaseprogram.LinkTemplate, 0, len(rows))
	for _, row := range rows {
		out = append(out, row.ToLinkTemplate())
	}
	return out, nil
}
