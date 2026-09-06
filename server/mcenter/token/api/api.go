package api

import (
	"github.com/infraboard/shipdeck/server/mcenter/permission"
	"github.com/infraboard/shipdeck/server/mcenter/token"
	"github.com/infraboard/shipdeck/server/mcenter/token/middleware"

	"github.com/emicklei/go-restful/v3"
	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/ioc/config/gorestful"

	restfulspec "github.com/emicklei/go-restful-openapi/v2"
)

func init() {
	ioc.Api().Registry(&TokenRestulApiHandler{})
}

type TokenRestulApiHandler struct {
	ioc.ObjectImpl

	// 依赖控制器
	svc token.Service
}

func (h *TokenRestulApiHandler) Name() string {
	return token.AppName
}

func (h *TokenRestulApiHandler) Init() error {
	h.svc = token.GetService()

	tags := []string{"用户登录"}
	ws := gorestful.ObjectRouter(h)
	ws.Route(ws.POST("").To(h.Login).
		Doc("颁发令牌(登录)").
		Notes("颁发令牌(登录)。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Reads(token.IssueTokenRequest{}).
		Writes(token.Token{}).
		Returns(200, "OK", token.Token{}))

	ws.Route(ws.POST("/validate").To(h.ValiateToken).
		Doc("校验令牌").
		Notes("校验令牌。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(middleware.Auth(true)).
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Reads(token.ValiateTokenRequest{}).
		Writes(token.Token{}).
		Returns(200, "OK", token.Token{}))

	ws.Route(ws.PUT("/namespace").To(h.ChangeNamespace).
		Doc("切换当前工作空间").
		Notes("切换当前工作空间。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(middleware.Auth(true)).
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Reads(token.ChangeNamespaceRequest{}).
		Writes(token.Token{}).
		Returns(200, "OK", token.Token{}))

	ws.Route(ws.DELETE("").To(h.Logout).
		Doc("撤销令牌(退出)").
		Notes("撤销令牌(退出)。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(middleware.Auth(true)).
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Reads(token.IssueTokenRequest{}).
		Writes(token.Token{}).
		Returns(200, "OK", token.Token{}).
		Returns(404, "Not Found", nil))

	credTags := []string{"个人访问凭证"}
	ws.Route(ws.GET("/credentials").To(h.QueryCredential).
		Doc("列出当前用户的 PAT / API Token（脱敏）").
		Notes("列出当前用户的 PAT / API Token（脱敏）。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMcenterTokenCredentialManage)).
		Metadata(restfulspec.KeyOpenAPITags, credTags).
		Param(restful.QueryParameter("kind", "pat|api_token").DataType("string")).
		Param(restful.QueryParameter("active", "仅活跃").DataType("boolean")).
		Writes(CredentialSet{}).
		Returns(200, "OK", CredentialSet{}))

	ws.Route(ws.POST("/credentials").To(h.CreateCredential).
		Doc("创建 PAT（有过期）或 API Token（无过期）；明文仅返回一次").
		Notes("创建 PAT（有过期）或 API Token（无过期）；明文仅返回一次。请求体字段见 Schema；成功返回资源对象。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMcenterTokenCredentialManage)).
		Metadata(restfulspec.KeyOpenAPITags, credTags).
		Reads(token.CreateCredentialRequest{}).
		Writes(token.Token{}).
		Returns(200, "OK", token.Token{}))

	ws.Route(ws.DELETE("/credentials/{id}").To(h.RevokeCredential).
		Doc("撤销个人凭证").
		Notes("撤销个人凭证。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMcenterTokenCredentialManage)).
		Metadata(restfulspec.KeyOpenAPITags, credTags).
		Param(restful.PathParameter("id", "凭证 Id")).
		Writes(token.CredentialView{}).
		Returns(200, "OK", token.CredentialView{}))

	return nil
}

// CredentialSet 凭证列表响应。
type CredentialSet struct {
	Total int64                    `json:"total" description:"总数"`
	Items []*token.CredentialView  `json:"items" description:"列表项"`
}
