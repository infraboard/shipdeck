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
	"github.com/infraboard/shipdeck/server/ai/knowledge"
	"github.com/rs/zerolog"
	"gorm.io/gorm"
)

func init() {
	ioc.Controller().Registry(&KnowledgeServiceImpl{})
}

var _ knowledge.Service = (*KnowledgeServiceImpl)(nil)

type KnowledgeServiceImpl struct {
	ioc.ObjectImpl
	log *zerolog.Logger
}

func (i *KnowledgeServiceImpl) Name() string { return knowledge.APP_NAME }

func (i *KnowledgeServiceImpl) Init() error {
	i.log = log.Sub(i.Name())
	if datasource.Get().AutoMigrate {
		if err := datasource.DB().AutoMigrate(&knowledge.Entry{}); err != nil {
			i.log.Error().Msgf("auto migrate error, %s", err)
			return err
		}
	}
	return nil
}

func (i *KnowledgeServiceImpl) db() *gorm.DB {
	return datasource.DB()
}

func (i *KnowledgeServiceImpl) ListForSurface(ctx context.Context, namespace, surface string) ([]*knowledge.Entry, error) {
	namespace = strings.TrimSpace(namespace)
	if namespace == "" {
		return []*knowledge.Entry{}, nil
	}
	var rows []*knowledge.Entry
	err := i.db().WithContext(ctx).
		Where("namespace = ? AND enabled = ?", namespace, true).
		Order("update_at DESC, create_at DESC").
		Find(&rows).Error
	if err != nil {
		return nil, err
	}
	out := make([]*knowledge.Entry, 0, len(rows))
	for _, e := range rows {
		if knowledge.MatchSurface(e, surface) {
			out = append(out, e)
		}
	}
	return out, nil
}

func (i *KnowledgeServiceImpl) Query(ctx context.Context, req *knowledge.QueryEntryRequest) (*types.Set[*knowledge.Entry], error) {
	if req == nil {
		req = &knowledge.QueryEntryRequest{}
	}
	ns := strings.TrimSpace(req.Namespace)
	if ns == "" {
		return nil, exception.NewBadRequest("namespace is required")
	}
	q := i.db().WithContext(ctx).Where("namespace = ?", ns)
	if req.Enabled != nil {
		q = q.Where("enabled = ?", *req.Enabled)
	}
	var rows []*knowledge.Entry
	if err := q.Order("create_at DESC").Find(&rows).Error; err != nil {
		return nil, err
	}
	if s := strings.TrimSpace(req.Surface); s != "" {
		filtered := make([]*knowledge.Entry, 0, len(rows))
		for _, e := range rows {
			if knowledge.MatchSurface(e, s) {
				filtered = append(filtered, e)
			}
		}
		rows = filtered
	}
	set := types.NewSet[*knowledge.Entry]()
	for _, e := range rows {
		set.Add(e)
	}
	return set, nil
}

func (i *KnowledgeServiceImpl) Upsert(ctx context.Context, req *knowledge.UpsertEntryRequest) (*knowledge.Entry, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	now := time.Now()
	id := strings.TrimSpace(req.ID)
	if id == "" {
		req.ApplyNewID()
		id = req.ID
		en := true
		if req.Enabled != nil {
			en = *req.Enabled
		}
		ins := &knowledge.Entry{
			ID:             id,
			Namespace:      req.Namespace,
			Title:          req.Title,
			Surfaces:       req.Surfaces,
			Tags:           req.Tags,
			InlineMarkdown: req.InlineMarkdown,
			URI:            req.URI,
			Enabled:        en,
			CreateAt:       now,
			CreateBy:       req.Operator,
			UpdateBy:       req.Operator,
		}
		if err := i.db().WithContext(ctx).Create(ins).Error; err != nil {
			return nil, err
		}
		return ins, nil
	}

	var ins knowledge.Entry
	err := i.db().WithContext(ctx).Where("id = ? AND namespace = ?", id, req.Namespace).First(&ins).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, exception.NewNotFound("knowledge entry %s not found", id)
		}
		return nil, err
	}
	ins.Title = req.Title
	ins.Surfaces = req.Surfaces
	ins.Tags = req.Tags
	ins.InlineMarkdown = req.InlineMarkdown
	ins.URI = req.URI
	if req.Enabled != nil {
		ins.Enabled = *req.Enabled
	}
	ins.UpdateAt = &now
	ins.UpdateBy = req.Operator
	if err := i.db().WithContext(ctx).Save(&ins).Error; err != nil {
		return nil, err
	}
	return &ins, nil
}

func (i *KnowledgeServiceImpl) Delete(ctx context.Context, req *knowledge.DeleteEntryRequest) error {
	if err := req.Validate(); err != nil {
		return err
	}
	res := i.db().WithContext(ctx).Where("id = ? AND namespace = ?", req.ID, req.Namespace).Delete(&knowledge.Entry{})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return exception.NewNotFound("knowledge entry %s not found", req.ID)
	}
	return nil
}
