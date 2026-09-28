package token

import (
	"context"
	"strings"
	"time"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/http/request"
	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/types"
)

const (
	AppName = "token"
)

func GetService() Service {
	return ioc.Controller().Get(AppName).(Service)
}

type Service interface {
	// 登录接口(颁发Token)
	IssueToken(context.Context, *IssueTokenRequest) (*Token, error)
	// 退出接口(销毁Token)
	RevolkToken(context.Context, *RevolkTokenRequest) (*Token, error)
	// 查询Token详情
	DescribeToken(context.Context, *DescribeTokenRequest) (*Token, error)
	// 切换当前工作空间
	ChangeNamespace(context.Context, *ChangeNamespaceRequest) (*Token, error)

	// 校验Token 是给内部中间层使用 身份校验层
	// 校验完后返回Token, 通过Token获取 用户信息
	ValiateToken(context.Context, *ValiateTokenRequest) (*Token, error)

	// CreateCredential 创建个人凭证（PAT 有过期 / API Token 无过期）
	CreateCredential(context.Context, *CreateCredentialRequest) (*Token, error)
	// QueryCredential 列出当前用户的 PAT / API Token（脱敏）
	QueryCredential(context.Context, *QueryCredentialRequest) (*types.Set[*CredentialView], error)
	// UpdateCredentialScopes 更新 API Key / PAT 的 scopes（明文不变）
	UpdateCredentialScopes(context.Context, *UpdateCredentialScopesRequest) (*Token, error)
	// RevokeCredential 撤销个人凭证
	RevokeCredential(context.Context, *RevokeCredentialRequest) (*Token, error)
	// RotateCredential 轮换 API Key / PAT：新明文一次回显，旧哈希宽限 24h
	RotateCredential(context.Context, *RotateCredentialRequest) (*Token, error)
}

func NewChangeNamespaceRequest() *ChangeNamespaceRequest {
	return &ChangeNamespaceRequest{}
}

// ChangeNamespaceRequest 切换 Token 当前 Namespace（使用空间编码）
type ChangeNamespaceRequest struct {
	Namespace   string `json:"namespace" description:"所属空间 code"`
	AccessToken string `json:"access_token" description:"访问令牌"`
}

func NewDescribeTokenRequest(accessToken string) *DescribeTokenRequest {
	return &DescribeTokenRequest{
		DescribeBy:    DESCRIBE_BY_ACCESS_TOKEN,
		DescribeValue: accessToken,
	}
}

type DescribeTokenRequest struct {
	DescribeBy    DESCRIBE_BY `json:"describe_by"`
	DescribeValue string      `json:"describe_value"`
}

func NewQueryTokenRequest() *QueryTokenRequest {
	return &QueryTokenRequest{
		PageRequest: request.NewDefaultPageRequest(),
		UserIds:     []uint64{},
	}
}

type QueryTokenRequest struct {
	*request.PageRequest
	// 当前可用的没过期的Token
	Active *bool `json:"active" description:"当前可用的没过期的Token"`
	// 用户来源
	Source *SOURCE `json:"source" description:"用户来源"`
	// Uids
	UserIds []uint64 `json:"user_ids" description:"user Id 列表"`
}

func (r *QueryTokenRequest) SetActive(v bool) *QueryTokenRequest {
	r.Active = &v
	return r
}

func (r *QueryTokenRequest) SetSource(v SOURCE) *QueryTokenRequest {
	r.Source = &v
	return r
}

func (r *QueryTokenRequest) AddUserId(uids ...uint64) *QueryTokenRequest {
	r.UserIds = append(r.UserIds, uids...)
	return r
}

func NewIssueTokenRequest() *IssueTokenRequest {
	return &IssueTokenRequest{
		Parameter: make(IssueParameter),
	}
}

type IssueTokenRequest struct {
	// 认证方式
	Issuer string `json:"issuer" description:"认证方式"`
	// 端类型
	Source SOURCE `json:"source" description:"端类型"`
	// 参数
	Parameter IssueParameter `json:"parameter" description:"参数"`
	// 是否记住
	Remember bool `json:"remember" description:"是否记住"`
}

func (i *IssueTokenRequest) IssueByPassword(username, password string) {
	i.Issuer = ISSUER_PASSWORD
	i.Parameter.SetUsername(username)
	i.Parameter.SetPassword(password)
}

func GetIssueParameterValue[T any](p IssueParameter, key string) T {
	v := p[key]
	if v != nil {
		if value, ok := v.(T); ok {
			return value
		}
	}
	var zero T
	return zero
}

type IssueParameter map[string]any

/*
password issuer parameter
*/

func (p IssueParameter) Username() string {
	return GetIssueParameterValue[string](p, "username")
}

func (p IssueParameter) Password() string {
	return GetIssueParameterValue[string](p, "password")
}

func (p IssueParameter) SetUsername(v string) IssueParameter {
	p["username"] = v
	return p
}

func (p IssueParameter) SetPassword(v string) IssueParameter {
	p["password"] = v
	return p
}

/*
private token issuer parameter
*/

func (p IssueParameter) AccessToken() string {
	return GetIssueParameterValue[string](p, "access_token")
}

func (p IssueParameter) ExpireTTL() time.Duration {
	return time.Second * time.Duration(GetIssueParameterValue[int64](p, "expired_ttl"))
}

func (p IssueParameter) SetAccessToken(v string) IssueParameter {
	p["access_token"] = v
	return p
}

func (p IssueParameter) SetExpireTTL(v int64) IssueParameter {
	p["expired_ttl"] = v
	return p
}

func NewRevolkTokenRequest(at, rk string) *RevolkTokenRequest {
	return &RevolkTokenRequest{
		AccessToken:  at,
		RefreshToken: rk,
	}
}

// 万一的Token泄露, 不知道refresh_token，也没法推出
type RevolkTokenRequest struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
}

func NewValiateTokenRequest(accessToken string) *ValiateTokenRequest {
	return &ValiateTokenRequest{
		AccessToken: accessToken,
	}
}

type ValiateTokenRequest struct {
	AccessToken string `json:"access_token" description:"访问令牌"`
}

// CreateCredentialRequest 创建 PAT / API Key。
type CreateCredentialRequest struct {
	UserId   uint64 `json:"-"`
	UserName string `json:"-"`
	IsAdmin  bool   `json:"-"`
	Namespace string `json:"-"`
	Kind     string `json:"kind" validate:"required" description:"类型/形态"`
	Name     string `json:"name" validate:"required" description:"名称"`
	ExpireTTLSecond int64 `json:"expire_ttl_second" description:"expire ttl second"`
	// Scopes 能力码列表；API Key 必填；PAT 可选（缩小权限）
	Scopes []string `json:"scopes" description:"Scopes 能力码列表；API Key 必填；PAT 可选（缩小权限）"`
	// SubjectUserId 凭证主体；缺省为调用者。API Key 必须指向 Service Account。
	SubjectUserId uint64 `json:"subject_user_id" description:"SubjectUserId 凭证主体；缺省为调用者。API Key 必须指向 Service Account"`
}

// NewCreateCredentialRequest 构造创建凭证请求。
func NewCreateCredentialRequest() *CreateCredentialRequest {
	return &CreateCredentialRequest{Scopes: []string{}}
}

// Validate 校验创建凭证参数。
func (r *CreateCredentialRequest) Validate() error {
	if r == nil {
		return exception.NewBadRequest("request is required")
	}
	r.Kind = strings.ToLower(strings.TrimSpace(r.Kind))
	r.Name = strings.TrimSpace(r.Name)
	if r.SubjectUserId == 0 {
		r.SubjectUserId = r.UserId
	}
	if r.SubjectUserId == 0 {
		return exception.NewBadRequest("user_id is required")
	}
	if r.Name == "" {
		return exception.NewBadRequest("name is required")
	}
	// 规范化 scopes
	seen := map[string]struct{}{}
	out := make([]string, 0, len(r.Scopes))
	for _, s := range r.Scopes {
		s = strings.TrimSpace(s)
		if s == "" {
			continue
		}
		if _, ok := seen[s]; ok {
			continue
		}
		seen[s] = struct{}{}
		out = append(out, s)
	}
	r.Scopes = out

	switch r.Kind {
	case CREDENTIAL_KIND_PAT:
		if r.ExpireTTLSecond <= 0 {
			return exception.NewBadRequest("PAT 必须指定 expire_ttl_second（过期秒数）")
		}
		if r.ExpireTTLSecond > 365*24*3600 {
			return exception.NewBadRequest("PAT 过期时间最长 365 天")
		}
	case CREDENTIAL_KIND_API_TOKEN:
		// 0 = 永不过期；否则最长 365 天（与 PAT 对齐，利于轮换）
		if r.ExpireTTLSecond < 0 {
			return exception.NewBadRequest("expire_ttl_second 无效")
		}
		if r.ExpireTTLSecond > 365*24*3600 {
			return exception.NewBadRequest("API Key 过期时间最长 365 天")
		}
		if len(r.Scopes) == 0 {
			return exception.NewBadRequest("API Key 必须指定 scopes（能力码列表）")
		}
	case CREDENTIAL_KIND_RUNTIME_TOKEN:
		if r.ExpireTTLSecond <= 0 {
			return exception.NewBadRequest("Runtime Token 必须指定 expire_ttl_second")
		}
		if r.ExpireTTLSecond > 3600 {
			return exception.NewBadRequest("Runtime Token 过期时间最长 3600 秒")
		}
		if len(r.Scopes) == 0 {
			return exception.NewBadRequest("Runtime Token 必须指定 scopes（能力码列表）")
		}
	default:
		return exception.NewBadRequest("kind 须为 pat、api_token 或 runtime_token")
	}
	return nil
}

// QueryCredentialRequest 查询个人凭证列表。
type QueryCredentialRequest struct {
	*request.PageRequest
	UserId uint64 `json:"-"`
	// 可选过滤：pat | api_token
	Kind string `json:"kind" form:"kind" description:"可选过滤：pat | api_token"`
	// 是否仅未撤销
	Active *bool `json:"active" form:"active" description:"是否仅未撤销"`
}

// NewQueryCredentialRequest 构造查询请求。
func NewQueryCredentialRequest(userId uint64) *QueryCredentialRequest {
	return &QueryCredentialRequest{
		PageRequest: request.NewDefaultPageRequest(),
		UserId:      userId,
	}
}

// RevokeCredentialRequest 撤销个人凭证。
type RevokeCredentialRequest struct {
	// 凭证 Id
	Id uint64 `json:"id" validate:"required" description:"凭证 Id"`
	// 持有人（API 注入，防越权）
	UserId uint64 `json:"-"`
}

// NewRevokeCredentialRequest 构造撤销请求。
func NewRevokeCredentialRequest(id, userId uint64) *RevokeCredentialRequest {
	return &RevokeCredentialRequest{Id: id, UserId: userId}
}

// RotateCredentialRequest 轮换个人凭证。
type RotateCredentialRequest struct {
	Id     uint64 `json:"id" validate:"required" description:"凭证 Id"`
	UserId uint64 `json:"-"`
}

func NewRotateCredentialRequest(id, userId uint64) *RotateCredentialRequest {
	return &RotateCredentialRequest{Id: id, UserId: userId}
}

// UpdateCredentialScopesRequest 调整 API Key / PAT 能力码（不改明文）。
type UpdateCredentialScopesRequest struct {
	Id     uint64   `json:"id" validate:"required" description:"凭证 Id"`
	UserId uint64   `json:"-"`
	Scopes []string `json:"scopes" validate:"required" description:"新 scopes（非空）"`
	// Name 可选；非空时更新凭证显示名。
	Name string `json:"name,omitempty" description:"可选新名称"`
}

func NewUpdateCredentialScopesRequest(id, userId uint64, scopes []string) *UpdateCredentialScopesRequest {
	return &UpdateCredentialScopesRequest{Id: id, UserId: userId, Scopes: scopes}
}

// CredentialView 列表/详情展示（access_token 脱敏；创建接口返回完整 Token）。
type CredentialView struct {
	Id                   uint64     `json:"id" description:"资源 Id"`
	Kind                 string     `json:"kind" description:"类型/形态"`
	Name                 string     `json:"name" description:"名称"`
	AccessTokenMasked    string     `json:"access_token_masked" description:"access token masked"`
	NamespaceName        string     `json:"namespace_name" description:"namespace name"`
	Scopes               []string   `json:"scopes,omitempty" description:"权限范围"`
	IssueAt              time.Time  `json:"issue_at" description:"issue 时间"`
	AccessTokenExpiredAt *time.Time `json:"access_token_expired_at,omitempty" description:"access token expired at"`
	Locked               bool       `json:"locked" description:"locked"`
	LockReason           string     `json:"lock_reason,omitempty" description:"lock reason"`
	LinkedSecretId       string     `json:"linked_secret_id,omitempty" description:"联动交付 Secret Id"`
	LinkedSecretName     string     `json:"linked_secret_name,omitempty" description:"联动交付 Secret 名称"`
	LinkedOpsSecretId    string     `json:"linked_ops_secret_id,omitempty" description:"联动运维 Secret Id"`
	LinkedOpsSecretName  string     `json:"linked_ops_secret_name,omitempty" description:"联动运维 Secret 名称"`
}

// NewCredentialViewFromToken 从 Token 构造脱敏视图。
func NewCredentialViewFromToken(tk *Token) *CredentialView {
	if tk == nil {
		return nil
	}
	v := &CredentialView{
		Id:                   tk.Id,
		Kind:                 tk.CredentialKind(),
		Name:                 tk.CredentialName(),
		AccessTokenMasked:    tk.MaskAccessToken(),
		NamespaceName:        tk.NamespaceName,
		Scopes:               tk.Scopes(),
		IssueAt:              tk.IssueAt,
		AccessTokenExpiredAt: tk.AccessTokenExpiredAt,
		LinkedSecretId:       tk.LinkedSecretId(),
		LinkedSecretName:     tk.LinkedSecretName(),
		LinkedOpsSecretId:    tk.LinkedOpsSecretId(),
		LinkedOpsSecretName:  tk.LinkedOpsSecretName(),
	}
	if tk.Status != nil && tk.Status.LockAt != nil {
		v.Locked = true
		v.LockReason = tk.Status.LockReason
	}
	return v
}
