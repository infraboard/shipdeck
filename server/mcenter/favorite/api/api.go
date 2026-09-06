package api

import (
	"github.com/infraboard/shipdeck/server/mcenter/favorite"
	"github.com/infraboard/shipdeck/server/mcenter/permission"
	"github.com/infraboard/shipdeck/server/mcenter/token"
	"github.com/infraboard/shipdeck/server/mcenter/token/middleware"

	restfulspec "github.com/emicklei/go-restful-openapi/v2"
	"github.com/emicklei/go-restful/v3"
	"github.com/gin-gonic/gin/binding"
	"github.com/infraboard/mcube/v2/http/restful/response"
	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/ioc/config/gorestful"
)

func init() {
	ioc.Api().Registry(&FavoriteRestfulApiHandler{})
}

type FavoriteRestfulApiHandler struct {
	ioc.ObjectImpl
	svc favorite.Service
}

func (h *FavoriteRestfulApiHandler) Name() string {
	return favorite.APP_NAME
}

func (h *FavoriteRestfulApiHandler) Init() error {
	h.svc = favorite.GetService()
	tags := []string{"我的收藏"}
	ws := gorestful.ObjectRouter(h)

	ws.Route(ws.GET("").To(h.QueryFavorite).
		Doc("收藏列表").
		Notes("收藏列表。支持分页与筛选（见 Query 参数）。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMcenterFavoriteManage)).
		Writes(FavoriteSet{}).
		Returns(200, "OK", FavoriteSet{}))

	ws.Route(ws.POST("").To(h.CreateFavorite).
		Doc("添加收藏").
		Notes("添加收藏。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMcenterFavoriteManage)).
		Reads(favorite.CreateFavoriteRequest{}).
		Writes(favorite.Favorite{}).
		Returns(200, "OK", favorite.Favorite{}))

	ws.Route(ws.DELETE("/{id}").To(h.DeleteFavorite).
		Doc("取消收藏").
		Notes("取消收藏。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMcenterFavoriteManage)).
		Param(restful.PathParameter("id", "收藏 ID")).
		Returns(200, "OK", nil))

	return nil
}

type FavoriteSet struct {
	Total int64                `json:"total" description:"总数"`
	Items []*favorite.Favorite `json:"items" description:"列表项"`
}

func userID(r *restful.Request) uint64 {
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		return tk.UserId
	}
	return 0
}

func (h *FavoriteRestfulApiHandler) QueryFavorite(r *restful.Request, w *restful.Response) {
	req := favorite.NewQueryFavoriteRequest()
	_ = binding.Query.Bind(r.Request, req)
	req.UserID = userID(r)
	set, err := h.svc.QueryFavorite(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, &FavoriteSet{Total: set.Total, Items: set.Items})
}

func (h *FavoriteRestfulApiHandler) CreateFavorite(r *restful.Request, w *restful.Response) {
	req := &favorite.CreateFavoriteRequest{}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	req.UserID = userID(r)
	ins, err := h.svc.CreateFavorite(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *FavoriteRestfulApiHandler) DeleteFavorite(r *restful.Request, w *restful.Response) {
	err := h.svc.DeleteFavorite(r.Request.Context(), &favorite.DeleteFavoriteRequest{
		ID:     r.PathParameter("id"),
		UserID: userID(r),
	})
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, nil)
}
