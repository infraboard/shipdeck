package impl

import (
	"context"
	"strings"

	"github.com/infraboard/shipdeck/server/flow/pipeline"
	"github.com/infraboard/shipdeck/server/flow/template"

	"github.com/infraboard/mcube/v2/ioc/config/datasource"
)

// hydrateTemplateNames 按 template_id 批量填充 TemplateName（不落库）。
func hydrateTemplateNames(ctx context.Context, items []*pipeline.PipelineTask) {
	if len(items) == 0 {
		return
	}
	ids := make([]string, 0, len(items))
	seen := make(map[string]struct{}, len(items))
	for _, p := range items {
		if p == nil {
			continue
		}
		p.InitEmbeddedFields()
		id := strings.TrimSpace(p.TemplateId)
		if id == "" {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		ids = append(ids, id)
	}
	if len(ids) == 0 {
		return
	}

	type row struct {
		ID   string `gorm:"column:id"`
		Name string `gorm:"column:name"`
	}
	var rows []row
	err := datasource.DBFromCtx(ctx).
		Model(&template.Template{}).
		Select("id", "name").
		Where("id IN ?", ids).
		Find(&rows).Error
	if err != nil || len(rows) == 0 {
		return
	}
	names := make(map[string]string, len(rows))
	for _, r := range rows {
		if r.ID != "" && r.Name != "" {
			names[r.ID] = r.Name
		}
	}
	for _, p := range items {
		if p == nil {
			continue
		}
		if n, ok := names[strings.TrimSpace(p.TemplateId)]; ok {
			p.TemplateName = n
		}
	}
}
