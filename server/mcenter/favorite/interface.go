package favorite

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/infraboard/mcube/v2/http/request"
	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/types"
)

const APP_NAME = "favorites"
const MaxFavoritesPerUser = 20

func GetService() Service {
	return ioc.Controller().Get(APP_NAME).(Service)
}

type Service interface {
	CreateFavorite(ctx context.Context, req *CreateFavoriteRequest) (*Favorite, error)
	DeleteFavorite(ctx context.Context, req *DeleteFavoriteRequest) error
	QueryFavorite(ctx context.Context, req *QueryFavoriteRequest) (*types.Set[*Favorite], error)
	DescribeFavorite(ctx context.Context, req *DescribeFavoriteRequest) (*Favorite, error)
}

type Favorite struct {
	ID           string            `gorm:"column:id;type:varchar(100);primaryKey" json:"id" description:"资源 Id"`
	UserID       uint64            `gorm:"column:user_id;type:bigint;index;not null" json:"user_id" description:"user Id"`
	ResourceKind string            `gorm:"column:resource_kind;type:varchar(50);index;not null;default:''" json:"resource_kind" description:"resource kind"`
	ResourceID   string            `gorm:"column:resource_id;type:varchar(100);index" json:"resource_id,omitempty" description:"resource id（Id）"`
	Title        string            `gorm:"column:title;type:varchar(200);not null;default:''" json:"title" description:"标题"`
	RouteName    string            `gorm:"column:route_name;type:varchar(100);not null;default:''" json:"route_name" description:"route name"`
	RouteParams  map[string]string `gorm:"column:route_params;type:json;serializer:json" json:"route_params,omitempty" description:"route params"`
	Icon         string            `gorm:"column:icon;type:varchar(64)" json:"icon,omitempty" description:"图标"`
	Sort         int               `gorm:"column:sort;type:int;not null;default:0" json:"sort" description:"sort"`
	CreateAt     *time.Time        `gorm:"column:create_at;autoCreateTime" json:"create_at,omitempty" description:"创建时间"`
}

func (Favorite) TableName() string {
	return "devops_user_favorites"
}

type CreateFavoriteRequest struct {
	UserID       uint64            `json:"-"`
	ResourceKind string            `json:"resource_kind" description:"resource kind"`
	ResourceID   string            `json:"resource_id,omitempty" description:"resource id（Id）"`
	Title        string            `json:"title" description:"标题"`
	RouteName    string            `json:"route_name" description:"route name"`
	RouteParams  map[string]string `json:"route_params,omitempty" description:"route params"`
	Icon         string            `json:"icon,omitempty" description:"图标"`
	Sort         int               `json:"sort,omitempty" description:"sort"`
}

func (r *CreateFavoriteRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("request required")
	}
	if r.UserID == 0 {
		return fmt.Errorf("user_id required")
	}
	if strings.TrimSpace(r.Title) == "" {
		return fmt.Errorf("title required")
	}
	if strings.TrimSpace(r.RouteName) == "" {
		return fmt.Errorf("route_name required")
	}
	kind := strings.TrimSpace(r.ResourceKind)
	if kind == "" {
		kind = "route"
		r.ResourceKind = kind
	}
	switch kind {
	case "route", "job", "secret", "schedule":
	default:
		return fmt.Errorf("unsupported resource_kind: %s", kind)
	}
	return nil
}

func NewFavorite(req *CreateFavoriteRequest) *Favorite {
	now := time.Now()
	ins := &Favorite{
		ID:           uuid.NewString(),
		UserID:       req.UserID,
		ResourceKind: strings.TrimSpace(req.ResourceKind),
		ResourceID:   strings.TrimSpace(req.ResourceID),
		Title:        strings.TrimSpace(req.Title),
		RouteName:    strings.TrimSpace(req.RouteName),
		RouteParams:  req.RouteParams,
		Icon:         strings.TrimSpace(req.Icon),
		Sort:         req.Sort,
		CreateAt:     &now,
	}
	if ins.ResourceKind == "" {
		ins.ResourceKind = "route"
	}
	if ins.RouteParams == nil {
		ins.RouteParams = map[string]string{}
	}
	return ins
}

type DeleteFavoriteRequest struct {
	ID     string `json:"id" description:"资源 Id"`
	UserID uint64 `json:"-"`
}

type DescribeFavoriteRequest struct {
	ID     string `json:"id" description:"资源 Id"`
	UserID uint64 `json:"-"`
}

type QueryFavoriteRequest struct {
	request.PageRequest
	UserID       uint64 `json:"-" form:"-"`
	ResourceKind string `json:"resource_kind" form:"resource_kind"`
}

func NewQueryFavoriteRequest() *QueryFavoriteRequest {
	return &QueryFavoriteRequest{
		PageRequest: *request.NewDefaultPageRequest(),
	}
}
