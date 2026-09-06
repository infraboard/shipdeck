package api

import (
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/infraboard/shipdeck/server/mcenter/authz"
	"github.com/infraboard/shipdeck/server/mcenter/token"

	"github.com/emicklei/go-restful/v3"
	"github.com/gin-gonic/gin/binding"
	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/http/restful/response"
	"github.com/infraboard/mcube/v2/ioc/config/application"
)

func (h *TokenRestulApiHandler) Login(r *restful.Request, w *restful.Response) {
	// 1. 获取用户的请求参数， 参数在Body里面
	req := token.NewIssueTokenRequest()

	err := r.ReadEntity(req)
	if err != nil {
		response.Failed(w, err)
		return
	}

	// 设置当前调用者的Token
	switch req.Issuer {
	case token.ISSUER_PRIVATE_TOKEN:
		req.Parameter.SetAccessToken(token.GetAccessTokenFromHTTP(r.Request))
	}

	// 2. 执行逻辑
	tk, err := h.svc.IssueToken(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}

	// access_token 通过SetCookie 直接写到浏览器客户端(Web)
	http.SetCookie(w, &http.Cookie{
		Name:     token.ACCESS_TOKEN_COOKIE_NAME,
		Value:    url.QueryEscape(tk.AccessToken),
		MaxAge:   0,
		Path:     "/",
		Domain:   application.Get().Domain(),
		SameSite: http.SameSiteDefaultMode,
		Secure:   false,
		HttpOnly: true,
	})
	// 在Header头中也添加Token
	w.Header().Set(token.ACCESS_TOKEN_RESPONSE_HEADER_NAME, tk.AccessToken)

	// 3. Body中返回Token对象
	response.Success(w, tk)
}

// Logout HandleFunc
func (h *TokenRestulApiHandler) Logout(r *restful.Request, w *restful.Response) {
	req := token.NewRevolkTokenRequest(
		token.GetAccessTokenFromHTTP(r.Request),
		token.GetRefreshTokenFromHTTP(r.Request),
	)

	tk, err := h.svc.RevolkToken(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}

	// access_token 通过SetCookie 直接写到浏览器客户端(Web)
	http.SetCookie(w, &http.Cookie{
		Name:     token.ACCESS_TOKEN_COOKIE_NAME,
		Value:    tk.AccessToken,
		MaxAge:   0,
		Path:     "/",
		Domain:   application.Get().Domain(),
		SameSite: http.SameSiteDefaultMode,
		Secure:   false,
		HttpOnly: true,
	})

	// 3. 返回响应
	response.Success(w, tk)
}

func (h *TokenRestulApiHandler) ValiateToken(r *restful.Request, w *restful.Response) {
	// 1. 获取用户的请求参数， 参数在Body里面
	req := token.NewValiateTokenRequest("")
	err := r.ReadEntity(req)
	if err != nil {
		response.Failed(w, err)
		return
	}

	// 2. 执行逻辑
	tk, err := h.svc.ValiateToken(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}

	// 3. Body中返回Token对象
	response.Success(w, tk)
}

func (h *TokenRestulApiHandler) ChangeNamespace(r *restful.Request, w *restful.Response) {
	req := token.NewChangeNamespaceRequest()
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	if req.AccessToken == "" {
		req.AccessToken = token.GetAccessTokenFromHTTP(r.Request)
	}

	tk, err := h.svc.ChangeNamespace(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, tk)
}

func (h *TokenRestulApiHandler) requireSessionUser(r *restful.Request) (*token.Token, error) {
	tk := token.GetTokenFromCtx(r.Request.Context())
	if tk == nil {
		return nil, exception.NewUnauthorized("请先登录")
	}
	if tk.IsAPICredential() {
		return nil, exception.NewPermissionDeny("请使用浏览器登录会话管理个人凭证")
	}
	return tk, nil
}

func (h *TokenRestulApiHandler) QueryCredential(r *restful.Request, w *restful.Response) {
	tk, err := h.requireSessionUser(r)
	if err != nil {
		response.Failed(w, err)
		return
	}
	req := token.NewQueryCredentialRequest(tk.UserId)
	if err := binding.Query.Bind(r.Request, req); err != nil {
		response.Failed(w, err)
		return
	}
	req.UserId = tk.UserId
	set, err := h.svc.QueryCredential(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, &CredentialSet{Total: set.Total, Items: set.Items})
}

func (h *TokenRestulApiHandler) CreateCredential(r *restful.Request, w *restful.Response) {
	tk, err := h.requireSessionUser(r)
	if err != nil {
		response.Failed(w, err)
		return
	}
	req := token.NewCreateCredentialRequest()
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	req.UserId = tk.UserId
	req.UserName = tk.UserName
	req.IsAdmin = authz.IsEffectiveAdmin(r.Request.Context(), tk)
	req.Namespace = tk.CurrentNamespace()
	// 个人凭证页只允许 PAT；API Key 走空间 Service Account
	if strings.EqualFold(strings.TrimSpace(req.Kind), token.CREDENTIAL_KIND_API_TOKEN) {
		response.Failed(w, exception.NewBadRequest("API Key 请在项目空间「服务账号」中为 Service Account 创建"))
		return
	}
	req.Kind = token.CREDENTIAL_KIND_PAT
	req.SubjectUserId = tk.UserId
	if len(req.Scopes) > 0 {
		if err := authz.ValidateScopesSubset(r.Request.Context(), tk.UserId, tk.UserName, req.Namespace, req.Scopes); err != nil {
			response.Failed(w, err)
			return
		}
	}
	ins, err := h.svc.CreateCredential(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *TokenRestulApiHandler) RevokeCredential(r *restful.Request, w *restful.Response) {
	tk, err := h.requireSessionUser(r)
	if err != nil {
		response.Failed(w, err)
		return
	}
	id, err := strconv.ParseUint(strings.TrimSpace(r.PathParameter("id")), 10, 64)
	if err != nil || id == 0 {
		response.Failed(w, exception.NewBadRequest("invalid credential id"))
		return
	}
	ins, err := h.svc.RevokeCredential(r.Request.Context(), token.NewRevokeCredentialRequest(id, tk.UserId))
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, token.NewCredentialViewFromToken(ins))
}
