package impl

import (
	"context"
	"strings"

	"github.com/infraboard/shipdeck/server/mcenter/favorite"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"github.com/infraboard/mcube/v2/ioc/config/log"
	"github.com/infraboard/mcube/v2/types"
	"github.com/rs/zerolog"
	"gorm.io/gorm"
)

func init() {
	ioc.Controller().Registry(&FavoriteServiceImpl{})
}

var _ favorite.Service = (*FavoriteServiceImpl)(nil)

type FavoriteServiceImpl struct {
	ioc.ObjectImpl
	log *zerolog.Logger
}

func (i *FavoriteServiceImpl) Name() string {
	return favorite.APP_NAME
}

func (i *FavoriteServiceImpl) Init() error {
	i.log = log.Sub(i.Name())
	if datasource.Get().AutoMigrate {
		if err := datasource.DB().AutoMigrate(&favorite.Favorite{}); err != nil {
			return err
		}
	}
	return nil
}

func (i *FavoriteServiceImpl) CreateFavorite(ctx context.Context, req *favorite.CreateFavoriteRequest) (*favorite.Favorite, error) {
	if err := req.Validate(); err != nil {
		return nil, exception.NewBadRequest("%s", err.Error())
	}
	var cnt int64
	_ = datasource.DBFromCtx(ctx).Model(&favorite.Favorite{}).Where("user_id = ?", req.UserID).Count(&cnt).Error
	if cnt >= favorite.MaxFavoritesPerUser {
		return nil, exception.NewBadRequest("收藏已达上限（%d）", favorite.MaxFavoritesPerUser)
	}

	// 同用户同资源去重：更新标题
	if rid := strings.TrimSpace(req.ResourceID); rid != "" {
		exist := &favorite.Favorite{}
		err := datasource.DBFromCtx(ctx).
			Where("user_id = ? AND resource_kind = ? AND resource_id = ?", req.UserID, req.ResourceKind, rid).
			First(exist).Error
		if err == nil {
			exist.Title = strings.TrimSpace(req.Title)
			exist.RouteName = strings.TrimSpace(req.RouteName)
			exist.RouteParams = req.RouteParams
			exist.Icon = strings.TrimSpace(req.Icon)
			if err := datasource.DBFromCtx(ctx).Save(exist).Error; err != nil {
				return nil, err
			}
			return exist, nil
		}
		if err != gorm.ErrRecordNotFound {
			return nil, err
		}
	}

	ins := favorite.NewFavorite(req)
	if err := datasource.DBFromCtx(ctx).Create(ins).Error; err != nil {
		return nil, err
	}
	return ins, nil
}

func (i *FavoriteServiceImpl) DeleteFavorite(ctx context.Context, req *favorite.DeleteFavoriteRequest) error {
	if req == nil || strings.TrimSpace(req.ID) == "" {
		return exception.NewBadRequest("id is required")
	}
	q := datasource.DBFromCtx(ctx).Where("id = ?", strings.TrimSpace(req.ID))
	if req.UserID > 0 {
		q = q.Where("user_id = ?", req.UserID)
	}
	res := q.Delete(&favorite.Favorite{})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return exception.NewNotFound("favorite %s not found", req.ID)
	}
	return nil
}

func (i *FavoriteServiceImpl) DescribeFavorite(ctx context.Context, req *favorite.DescribeFavoriteRequest) (*favorite.Favorite, error) {
	if req == nil || strings.TrimSpace(req.ID) == "" {
		return nil, exception.NewBadRequest("id is required")
	}
	ins := &favorite.Favorite{}
	q := datasource.DBFromCtx(ctx).Where("id = ?", strings.TrimSpace(req.ID))
	if req.UserID > 0 {
		q = q.Where("user_id = ?", req.UserID)
	}
	if err := q.First(ins).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, exception.NewNotFound("favorite %s not found", req.ID)
		}
		return nil, err
	}
	return ins, nil
}

func (i *FavoriteServiceImpl) QueryFavorite(ctx context.Context, req *favorite.QueryFavoriteRequest) (*types.Set[*favorite.Favorite], error) {
	if req == nil {
		req = favorite.NewQueryFavoriteRequest()
	}
	set := types.New[*favorite.Favorite]()
	q := datasource.DBFromCtx(ctx).Model(&favorite.Favorite{})
	if req.UserID > 0 {
		q = q.Where("user_id = ?", req.UserID)
	}
	if kind := strings.TrimSpace(req.ResourceKind); kind != "" {
		q = q.Where("resource_kind = ?", kind)
	}
	if err := q.Count(&set.Total).Error; err != nil {
		return nil, err
	}
	if err := q.Order("sort asc, create_at desc").
		Offset(int(req.ComputeOffset())).
		Limit(int(req.PageSize)).
		Find(&set.Items).Error; err != nil {
		return nil, err
	}
	return set, nil
}
