package impl

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/infraboard/shipdeck/server/mcenter/namespace"
	"github.com/infraboard/shipdeck/server/mcenter/policy"
	"github.com/infraboard/shipdeck/server/mcenter/token"
	"github.com/infraboard/shipdeck/server/mcenter/user"

	"github.com/infraboard/mcube/v2/desense"
	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"github.com/infraboard/mcube/v2/types"
	"gorm.io/gorm"
)

// 登录接口(颁发Token)
func (i *TokenServiceImpl) IssueToken(ctx context.Context, in *token.IssueTokenRequest) (*token.Token, error) {
	// 颁发Token
	issuer := token.GetIssuer(in.Issuer)
	if issuer == nil {
		return nil, exception.NewBadRequest("provider %s no support", in.Issuer)
	}
	tk, err := issuer.IssueToken(ctx, in.Parameter)
	if err != nil {
		return nil, err
	}
	tk.SetIssuer(in.Issuer).SetSource(in.Source)

	// 过期时间
	expired := i.expiredDuration
	if in.Remember {
		expired = expired * 8
	}

	tk.SetExpiredAtByDuration(expired, 4)
	if tk.NamespaceName == "" {
		tk.NamespaceName = namespace.DEFAULT_NS_NAME
	}

	// 判断当前数据库有没有已经存在的Token
	activeTokenQueryReq := token.NewQueryTokenRequest().
		AddUserId(tk.UserId).
		SetSource(in.Source).
		SetActive(true)
	tks, err := i.QueryToken(ctx, activeTokenQueryReq)
	if err != nil {
		return nil, err
	}
	switch in.Source {
	// 每个端只能有1个活跃登录
	case token.SOURCE_WEB, token.SOURCE_IOS, token.SOURCE_ANDROID, token.SOURCE_PC:
		if tks.Len() > 0 {
			exist := tks.Items[0]
			if exist.NamespaceName == "" {
				exist.NamespaceName = namespace.DEFAULT_NS_NAME
			}
			// 复用活跃 Token 时同步滑动续期，避免带回已过期的 access_token
			exist.SetRefreshAt(time.Now())
			exist.SetExpiredAtByDuration(expired, 4)
			if err := datasource.DBFromCtx(ctx).Save(exist).Error; err != nil {
				return nil, err
			}
			i.log.Debug().Msgf("reuse and refresh active token: %s", desense.Default().DeSense(exist.AccessToken, "4", "3"))
			return exist, nil
		}
	case token.SOURCE_API:
		if tks.Len() > int(i.MaxActiveApiToken) {
			return nil, exception.NewBadRequest("max active api token overflow")
		}
	}

	// 新 Token：恢复用户上次工作空间（Slack/Notion 式偏好）
	i.applyPreferredNamespace(ctx, tk)

	// 保持Token
	if err := datasource.DBFromCtx(ctx).
		Create(tk).
		Error; err != nil {
		return nil, err
	}

	return tk, nil
}

// 校验Token 是给内部中间层使用 身份校验层
func (i *TokenServiceImpl) ValiateToken(ctx context.Context, req *token.ValiateTokenRequest) (*token.Token, error) {
	return token.CachedValidate(ctx, req.AccessToken, func(ctx context.Context) (*token.Token, error) {
		return i.validateTokenFromDB(ctx, req)
	})
}

func (i *TokenServiceImpl) validateTokenFromDB(ctx context.Context, req *token.ValiateTokenRequest) (*token.Token, error) {
	plain := strings.TrimSpace(req.AccessToken)
	if plain == "" {
		return nil, exception.NewUnauthorized("请先登录或提供 API Key")
	}

	// 走 DescribeToken：支持 access_token_hash / 轮换宽限 / 遗留明文（API Key 已哈希落库）
	tk, err := i.DescribeToken(ctx, token.NewDescribeTokenRequest(plain))
	if err != nil {
		return nil, mapTokenLookupError(err)
	}

	// 已冻结（退出登录等）直接拒绝
	if tk.Status != nil && tk.Status.LockAt != nil {
		if tk.IsAPICredential() {
			return nil, exception.NewUnauthorized("API Key 已吊销，请重新签发")
		}
		return nil, exception.NewUnauthorized("会话已失效，请重新登录")
	}

	// API 凭证：主体禁用则立即失效
	if tk.IsAPICredential() {
		u, err := i.user.DescribeUser(ctx, user.NewDescribeUserRequestById(fmt.Sprintf("%d", tk.UserId)))
		if err != nil {
			if exception.IsNotFoundError(err) {
				return nil, exception.NewUnauthorized("凭证主体不存在或已删除")
			}
			return nil, err
		}
		if u == nil || u.Locked || !u.EnabledApi {
			return nil, exception.NewUnauthorized("凭证主体已禁用或不允许接口调用")
		}
	}

	// Access 未过期：直接通过（API Token 永不过期；PAT 按 AccessTokenExpiredAt）
	if err := tk.IsAccessTokenExpired(); err == nil {
		return tk, nil
	}

	// PAT / API 凭证不支持滑动续期
	if tk.IsAPICredential() {
		return nil, exception.NewAccessTokenExpired("API Key 已过期，请重新签发")
	}

	// Access 已过期：仅当 Refresh 也过期才算会话失效
	if err := tk.IsRreshTokenExpired(); err != nil {
		return nil, err
	}

	// Refresh 仍有效：自动滑动续期（access + refresh 一并延长）
	if !i.AutoRefresh {
		return nil, exception.NewAccessTokenExpired("access token 已过期，请刷新令牌")
	}
	tk.SetRefreshAt(time.Now())
	// refreshDuration 为 Access TTL；Refresh = Access * 4（默认 1h / 4h）
	tk.SetExpiredAtByDuration(i.refreshDuration, 4)
	if err := datasource.DBFromCtx(ctx).Save(tk).Error; err != nil {
		i.log.Error().Msgf("auto refresh token error, %s", err.Error())
		return nil, exception.NewAccessTokenExpired("access token 已过期，自动续期失败")
	}
	i.log.Debug().Msgf("auto refreshed token for user %s, access until %v",
		tk.UserName, tk.AccessTokenExpiredAt)
	return tk, nil
}

// mapTokenLookupError 将 GORM「record not found」转为可理解的 401，避免控制台/MCP 看到裸 500。
func mapTokenLookupError(err error) error {
	if err == nil {
		return nil
	}
	if exception.IsNotFoundError(err) || errors.Is(err, gorm.ErrRecordNotFound) {
		return exception.NewUnauthorized("令牌无效、已吊销或已轮换，请重新登录或重新签发 API Key")
	}
	// 部分驱动/包装只剩文案
	if strings.Contains(strings.ToLower(err.Error()), "record not found") {
		return exception.NewUnauthorized("令牌无效、已吊销或已轮换，请重新登录或重新签发 API Key")
	}
	return err
}

func (i *TokenServiceImpl) DescribeToken(ctx context.Context, in *token.DescribeTokenRequest) (*token.Token, error) {
	plain := strings.TrimSpace(in.DescribeValue)
	if plain == "" {
		return nil, exception.NewUnauthorized("access token required")
	}
	db := datasource.DBFromCtx(ctx)
	h := token.HashAccessToken(plain)
	now := time.Now()

	tk := token.NewToken()
	// 1) 主哈希
	err := db.Where("access_token_hash = ?", h).First(tk).Error
	if err == nil {
		return tk, nil
	}
	// 2) 轮换宽限旧哈希
	tk = token.NewToken()
	err = db.Where("prev_access_token_hash = ? AND prev_access_token_valid_until IS NOT NULL AND prev_access_token_valid_until > ?", h, now).
		First(tk).Error
	if err == nil {
		return tk, nil
	}
	// 3) 遗留明文列（会话 Token 或未迁移 API Key）
	tk = token.NewToken()
	if in.DescribeBy != token.DESCRIBE_BY_ACCESS_TOKEN && in.DescribeBy != 0 {
		return nil, exception.NewBadRequest("unspport describe type %v", in.DescribeBy)
	}
	err = db.Where("access_token = ?", plain).First(tk).Error
	if err != nil {
		return nil, mapTokenLookupError(err)
	}
	// 懒迁移：API 凭证命中明文后改写为哈希
	if tk.IsAPICredential() && strings.TrimSpace(tk.AccessTokenHash) == "" && !token.IsHashedAccessTokenPlaceholder(tk.AccessToken) {
		_ = tk.SealAccessTokenForStorage()
		_ = db.Model(tk).Updates(map[string]any{
			"access_token":      tk.AccessToken,
			"access_token_hash": tk.AccessTokenHash,
		}).Error
		// 响应用于中间件身份，不回传明文占位以外的值
		tk.AccessToken = plain
	}
	return tk, nil
}

// 退出接口(销毁Token)
func (i *TokenServiceImpl) RevolkToken(ctx context.Context, in *token.RevolkTokenRequest) (*token.Token, error) {
	tk, err := i.DescribeToken(ctx, token.NewDescribeTokenRequest(in.AccessToken))
	if err != nil {
		return nil, err
	}
	if err := tk.CheckRefreshToken(in.RefreshToken); err != nil {
		return nil, err
	}

	tk.Lock(token.LOCK_TYPE_REVOLK, "user revolk token")
	err = datasource.DBFromCtx(ctx).Model(&token.Token{}).
		Where("access_token = ?", in.AccessToken).
		Where("refresh_token = ?", in.RefreshToken).
		Updates(tk.Status.ToMap()).
		Error
	if err != nil {
		return nil, err
	}
	token.InvalidateValidateCache(in.AccessToken)
	token.InvalidateValidateCacheForToken(tk)
	return tk, err
}

// ChangeNamespace 切换当前 Token 工作空间
func (i *TokenServiceImpl) ChangeNamespace(ctx context.Context, in *token.ChangeNamespaceRequest) (*token.Token, error) {
	nsCode := strings.TrimSpace(in.Namespace)
	if nsCode == "" {
		return nil, exception.NewBadRequest("namespace is required")
	}
	if in.AccessToken == "" {
		return nil, exception.NewUnauthorized("请先登录")
	}

	tk, err := i.DescribeToken(ctx, token.NewDescribeTokenRequest(in.AccessToken))
	if err != nil {
		return nil, err
	}

	nsReq := namespace.NewQueryNamespaceRequest()
	nsReq.PageSize = 1000
	nsReq.Keywords = nsCode
	nsSet, err := i.ns.QueryNamespace(ctx, nsReq)
	if err != nil {
		return nil, err
	}
	var target *namespace.Namespace
	for _, item := range nsSet.Items {
		if item.Code == nsCode {
			target = item
			break
		}
	}
	if target == nil {
		return nil, exception.NewBadRequest("namespace %s not found", nsCode)
	}
	if !target.Enabled {
		return nil, exception.NewBadRequest("namespace %s is disabled", nsCode)
	}

	ok, err := i.userCanAccessNamespace(ctx, tk.UserId, nsCode)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, exception.NewPermissionDeny("无权切换到空间 %s", nsCode)
	}

	tk.NamespaceName = nsCode
	if err := datasource.DBFromCtx(ctx).
		Model(&token.Token{}).
		Where("access_token = ?", tk.AccessToken).
		Update("namespace_name", nsCode).Error; err != nil {
		return nil, err
	}
	token.InvalidateValidateCache(in.AccessToken)
	token.InvalidateValidateCacheForToken(tk)
	// 偏好跟账号：下次登录发新 Token 时恢复
	_ = i.rememberUserNamespace(ctx, tk.UserId, nsCode)
	return tk, nil
}

// applyPreferredNamespace 发新 Token 时用用户 extras.last_namespace 覆盖默认空间（需仍有权访问）。
func (i *TokenServiceImpl) applyPreferredNamespace(ctx context.Context, tk *token.Token) {
	if tk == nil || tk.UserId == 0 {
		return
	}
	u, err := i.user.DescribeUser(ctx, user.NewDescribeUserRequestById(fmt.Sprintf("%d", tk.UserId)))
	if err != nil || u == nil {
		return
	}
	preferred := u.LastNamespace()
	if preferred == "" || preferred == tk.NamespaceName {
		return
	}
	ok, err := i.userCanAccessNamespace(ctx, tk.UserId, preferred)
	if err != nil || !ok {
		return
	}
	// 空间仍存在且启用
	nsReq := namespace.NewQueryNamespaceRequest()
	nsReq.PageSize = 1000
	nsReq.Keywords = preferred
	nsSet, err := i.ns.QueryNamespace(ctx, nsReq)
	if err != nil {
		return
	}
	found := false
	for _, item := range nsSet.Items {
		if item != nil && item.Code == preferred && item.Enabled {
			found = true
			break
		}
	}
	if !found && preferred != namespace.DEFAULT_NS_NAME {
		return
	}
	tk.NamespaceName = preferred
}

func (i *TokenServiceImpl) rememberUserNamespace(ctx context.Context, userId uint64, nsCode string) error {
	u, err := i.user.DescribeUser(ctx, user.NewDescribeUserRequestById(fmt.Sprintf("%d", userId)))
	if err != nil {
		return err
	}
	u.SetLastNamespace(nsCode)
	now := time.Now()
	u.UpdatedAt = &now
	return datasource.DBFromCtx(ctx).Save(u).Error
}

// userCanAccessNamespace 是否可切换到该空间：default / 空间级授权 / 负责人。
// 全局授权（namespace=*）不视为可进入全部项目空间。
func (i *TokenServiceImpl) userCanAccessNamespace(ctx context.Context, userId uint64, nsCode string) (bool, error) {
	if nsCode == namespace.DEFAULT_NS_NAME {
		return true, nil
	}

	req := policy.NewQueryPolicyRequest().AddUserId(userId).SetEnabled(true)
	req.PageSize = 1000
	set, err := i.policy.QueryPolicy(ctx, req)
	if err != nil {
		return false, err
	}
	for _, p := range set.Items {
		if !p.IsEffective() {
			continue
		}
		if p.Namespace == nsCode {
			return true, nil
		}
	}

	nsReq := namespace.NewQueryNamespaceRequest()
	nsReq.PageSize = 1000
	nsReq.OwnerUserId = userId
	owned, err := i.ns.QueryNamespace(ctx, nsReq)
	if err != nil {
		return false, err
	}
	for _, item := range owned.Items {
		if item.Code == nsCode {
			return true, nil
		}
	}
	return false, nil
}

// 查询已经颁发出去的Token
func (i *TokenServiceImpl) QueryToken(ctx context.Context, in *token.QueryTokenRequest) (*types.Set[*token.Token], error) {
	set := types.New[*token.Token]()
	query := datasource.DBFromCtx(ctx).Model(&token.Token{})

	if in.Active != nil {
		if *in.Active {
			query = query.
				Where("lock_at IS NULL AND refresh_token_expired_at > ?", time.Now())
		} else {
			query = query.
				Where("lock_at IS NOT NULL OR refresh_token_expired_at <= ?", time.Now())
		}
	}
	if in.Source != nil {
		query = query.Where("source = ?", *in.Source)
	}
	if len(in.UserIds) > 0 {
		query = query.Where("user_id IN ?", in.UserIds)
	}

	// 查询总量
	err := query.Count(&set.Total).Error
	if err != nil {
		return nil, err
	}

	err = query.
		Order("issue_at desc").
		Offset(int(in.ComputeOffset())).
		Limit(int(in.PageSize)).
		Find(&set.Items).
		Error
	if err != nil {
		return nil, err
	}

	return set, nil
}
