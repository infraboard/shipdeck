package impl

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/infraboard/shipdeck/server/mcenter/token"
	"github.com/infraboard/shipdeck/server/mcenter/user"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/http/request"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"github.com/infraboard/mcube/v2/types"
)

func (i *TokenServiceImpl) CreateCredential(ctx context.Context, in *token.CreateCredentialRequest) (*token.Token, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	if err := in.Validate(); err != nil {
		return nil, err
	}

	subjectId := in.SubjectUserId
	u, err := i.user.DescribeUser(ctx, user.NewDescribeUserRequestById(fmt.Sprintf("%d", subjectId)))
	if err != nil {
		return nil, err
	}
	if u == nil {
		return nil, exception.NewNotFound("user %d not found", subjectId)
	}

	switch in.Kind {
	case token.CREDENTIAL_KIND_PAT:
		if u.IsServiceAccount() {
			return nil, exception.NewBadRequest("Service Account 不能创建 PAT，请使用 API Key")
		}
		if in.UserId != subjectId {
			return nil, exception.NewPermissionDeny("只能为自己创建 PAT")
		}
		if !u.EnabledApi {
			return nil, exception.NewPermissionDeny("当前用户未开启接口调用（enabled_api）")
		}
	case token.CREDENTIAL_KIND_API_TOKEN, token.CREDENTIAL_KIND_RUNTIME_TOKEN:
		if !u.IsServiceAccount() {
			return nil, exception.NewBadRequest("API Key / Runtime Token 仅可颁发给 Service Account，请在空间「服务账号」中创建")
		}
		if !u.EnabledApi || u.Locked {
			return nil, exception.NewPermissionDeny("该 Service Account 不可用")
		}
		// scopes ⊆ SA 有效能力：由 api 层 ValidateScopesSubset 校验
	}

	// 长期 API Key / PAT 计入上限；短时 Runtime Token 不占额度
	if in.Kind != token.CREDENTIAL_KIND_RUNTIME_TOKEN {
		active := true
		q := token.NewQueryCredentialRequest(subjectId)
		q.Active = &active
		q.PageSize = 200
		q.Kind = token.CREDENTIAL_KIND_API_TOKEN
		if in.Kind == token.CREDENTIAL_KIND_PAT {
			q.Kind = token.CREDENTIAL_KIND_PAT
		}
		set, err := i.QueryCredential(ctx, q)
		if err != nil {
			return nil, err
		}
		max := int(i.MaxActiveApiToken)
		if max <= 0 {
			max = 20
		}
		if int(set.Total) >= max {
			return nil, exception.NewBadRequest("活跃 API 凭证数量已达上限 %d", max)
		}
	}

	now := time.Now()
	tk := token.NewToken()
	tk.Source = token.SOURCE_API
	tk.Issuer = token.ISSUER_PRIVATE_TOKEN
	tk.UserId = subjectId
	tk.UserName = firstNonEmpty(in.UserName, u.UserName)
	tk.IsAdmin = false // API Key / PAT 不再继承超管旁路
	if in.Kind == token.CREDENTIAL_KIND_PAT {
		tk.IsAdmin = in.IsAdmin || u.IsAdmin
	}
	tk.NamespaceName = strings.TrimSpace(in.Namespace)
	if tk.NamespaceName == "" {
		if u.PrimaryNamespace != "" {
			tk.NamespaceName = u.PrimaryNamespace
		} else {
			tk.NamespaceName = "default"
		}
	}
	tk.IssueAt = now
	tk.Extras = map[string]string{
		token.EXTRA_CREDENTIAL_KIND: in.Kind,
		token.EXTRA_CREDENTIAL_NAME: in.Name,
	}
	tk.SetScopes(in.Scopes)

	switch in.Kind {
	case token.CREDENTIAL_KIND_PAT:
		exp := now.Add(time.Duration(in.ExpireTTLSecond) * time.Second)
		tk.AccessTokenExpiredAt = &exp
		tk.RefreshTokenExpiredAt = &exp
	case token.CREDENTIAL_KIND_API_TOKEN:
		if in.ExpireTTLSecond > 0 {
			exp := now.Add(time.Duration(in.ExpireTTLSecond) * time.Second)
			tk.AccessTokenExpiredAt = &exp
			tk.RefreshTokenExpiredAt = &exp
		} else {
			tk.AccessTokenExpiredAt = nil
			tk.RefreshTokenExpiredAt = nil
		}
	case token.CREDENTIAL_KIND_RUNTIME_TOKEN:
		exp := now.Add(time.Duration(in.ExpireTTLSecond) * time.Second)
		tk.AccessTokenExpiredAt = &exp
		tk.RefreshTokenExpiredAt = &exp
	}

	if err := datasource.DBFromCtx(ctx).Create(tk).Error; err != nil {
		return nil, err
	}
	// API 凭证：库内只存哈希；响应带回明文一次。
	if tk.IsAPICredential() {
		plain := tk.SealAccessTokenForStorage()
		if err := datasource.DBFromCtx(ctx).Model(tk).Updates(map[string]any{
			"access_token":      tk.AccessToken,
			"access_token_hash": tk.AccessTokenHash,
		}).Error; err != nil {
			return nil, err
		}
		tk.AccessToken = plain
	}
	return tk, nil
}

func (i *TokenServiceImpl) QueryCredential(ctx context.Context, in *token.QueryCredentialRequest) (*types.Set[*token.CredentialView], error) {
	if in == nil || in.UserId == 0 {
		return nil, exception.NewBadRequest("user_id is required")
	}
	if in.PageRequest == nil {
		in.PageRequest = request.NewDefaultPageRequest()
	}

	query := datasource.DBFromCtx(ctx).Model(&token.Token{}).
		Where("user_id = ? AND source = ?", in.UserId, token.SOURCE_API)

	kind := strings.ToLower(strings.TrimSpace(in.Kind))
	if kind != "" {
		query = query.Where("extras LIKE ?", "%\"kind\":\""+kind+"\"%")
	}
	if in.Active != nil {
		if *in.Active {
			query = query.Where("lock_at IS NULL").
				Where("(access_token_expired_at IS NULL OR access_token_expired_at > ?)", time.Now())
		} else {
			query = query.Where("lock_at IS NOT NULL OR (access_token_expired_at IS NOT NULL AND access_token_expired_at <= ?)", time.Now())
		}
	}

	out := types.New[*token.CredentialView]()
	if err := query.Count(&out.Total).Error; err != nil {
		return nil, err
	}
	var items []*token.Token
	if err := query.Order("issue_at desc").
		Offset(int(in.ComputeOffset())).
		Limit(int(in.PageSize)).
		Find(&items).Error; err != nil {
		return nil, err
	}
	for _, tk := range items {
		out.Add(token.NewCredentialViewFromToken(tk))
	}
	return out, nil
}

func (i *TokenServiceImpl) UpdateCredentialScopes(ctx context.Context, in *token.UpdateCredentialScopesRequest) (*token.Token, error) {
	if in == nil || in.Id == 0 || in.UserId == 0 {
		return nil, exception.NewBadRequest("id and user_id are required")
	}
	scopes := make([]string, 0, len(in.Scopes))
	seen := map[string]struct{}{}
	for _, s := range in.Scopes {
		s = strings.TrimSpace(s)
		if s == "" {
			continue
		}
		if _, ok := seen[s]; ok {
			continue
		}
		seen[s] = struct{}{}
		scopes = append(scopes, s)
	}
	if len(scopes) == 0 {
		return nil, exception.NewBadRequest("scopes 不能为空")
	}

	tk := token.NewToken()
	err := datasource.DBFromCtx(ctx).
		Where("id = ? AND user_id = ? AND source = ?", in.Id, in.UserId, token.SOURCE_API).
		First(tk).Error
	if err != nil {
		return nil, exception.NewNotFound("credential %d not found", in.Id)
	}
	if tk.Status != nil && tk.Status.LockAt != nil {
		return nil, exception.NewBadRequest("凭证已吊销，无法调整能力")
	}
	if tk.IsAccessTokenExpired() != nil {
		return nil, exception.NewBadRequest("凭证已过期，无法调整能力")
	}
	kind := tk.CredentialKind()
	if kind != token.CREDENTIAL_KIND_API_TOKEN && kind != token.CREDENTIAL_KIND_PAT {
		return nil, exception.NewBadRequest("仅 API Key / PAT 可调整 scopes")
	}

	tk.SetScopes(scopes)
	if name := strings.TrimSpace(in.Name); name != "" {
		if tk.Extras == nil {
			tk.Extras = map[string]string{}
		}
		tk.Extras[token.EXTRA_CREDENTIAL_NAME] = name
	}
	// 仅更新 extras（JSON serializer）；勿 Update("extras", map) 直传——驱动不支持 map[string]string。
	if err := datasource.DBFromCtx(ctx).Model(tk).Where("id = ?", tk.Id).Select("Extras").Updates(tk).Error; err != nil {
		return nil, err
	}
	token.InvalidateValidateCacheForToken(tk)
	return tk, nil
}

func (i *TokenServiceImpl) RevokeCredential(ctx context.Context, in *token.RevokeCredentialRequest) (*token.Token, error) {
	if in == nil || in.Id == 0 || in.UserId == 0 {
		return nil, exception.NewBadRequest("id and user_id are required")
	}

	tk := token.NewToken()
	err := datasource.DBFromCtx(ctx).
		Where("id = ? AND user_id = ? AND source = ?", in.Id, in.UserId, token.SOURCE_API).
		First(tk).Error
	if err != nil {
		return nil, exception.NewNotFound("credential %d not found", in.Id)
	}
	if tk.Status != nil && tk.Status.LockAt != nil {
		return tk, nil
	}

	tk.Lock(token.LOCK_TYPE_REVOLK, "user revoke credential")
	if err := datasource.DBFromCtx(ctx).Model(&token.Token{}).
		Where("id = ?", tk.Id).
		Updates(tk.Status.ToMap()).Error; err != nil {
		return nil, err
	}
	token.InvalidateValidateCacheForToken(tk)
	return tk, nil
}

func (i *TokenServiceImpl) RotateCredential(ctx context.Context, in *token.RotateCredentialRequest) (*token.Token, error) {
	if in == nil || in.Id == 0 || in.UserId == 0 {
		return nil, exception.NewBadRequest("id and user_id are required")
	}
	tk := token.NewToken()
	err := datasource.DBFromCtx(ctx).
		Where("id = ? AND user_id = ? AND source = ?", in.Id, in.UserId, token.SOURCE_API).
		First(tk).Error
	if err != nil {
		return nil, exception.NewNotFound("credential %d not found", in.Id)
	}
	if tk.Status != nil && tk.Status.LockAt != nil {
		return nil, exception.NewBadRequest("凭证已吊销，无法轮换")
	}
	if err := tk.IsAccessTokenExpired(); err != nil {
		return nil, exception.NewBadRequest("凭证已过期，无法轮换")
	}

	now := time.Now()
	graceUntil := now.Add(token.PrevAccessTokenGrace)
	oldHash := strings.TrimSpace(tk.AccessTokenHash)
	if oldHash == "" && !token.IsHashedAccessTokenPlaceholder(tk.AccessToken) {
		oldHash = token.HashAccessToken(tk.AccessToken)
	}

	plain := token.MakeBearer(24)
	tk.AccessToken = plain
	_ = tk.SealAccessTokenForStorage()
	tk.PrevAccessTokenHash = oldHash
	tk.PrevAccessTokenValidUntil = &graceUntil

	if err := datasource.DBFromCtx(ctx).Model(&token.Token{}).Where("id = ?", tk.Id).Updates(map[string]any{
		"access_token":                  tk.AccessToken,
		"access_token_hash":             tk.AccessTokenHash,
		"prev_access_token_hash":        tk.PrevAccessTokenHash,
		"prev_access_token_valid_until": tk.PrevAccessTokenValidUntil,
	}).Error; err != nil {
		return nil, err
	}
	token.InvalidateValidateCacheByHash(oldHash)
	tk.AccessToken = plain
	return tk, nil
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}
