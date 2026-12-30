package impl

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"strings"
	"time"

	"github.com/infraboard/shipdeck/server/flow/event"
	"github.com/infraboard/shipdeck/server/flow/secret"
	"github.com/infraboard/shipdeck/server/mcenter/permission"
	"github.com/infraboard/shipdeck/server/mcenter/policy"
	"github.com/infraboard/shipdeck/server/mcenter/role"
	"github.com/infraboard/shipdeck/server/mcenter/serviceaccount"
	"github.com/infraboard/shipdeck/server/mcenter/token"
	"github.com/infraboard/shipdeck/server/mcenter/token/usage"
	"github.com/infraboard/shipdeck/server/mcenter/user"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/http/request"
	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"github.com/infraboard/mcube/v2/types"
)

func init() {
	ioc.Controller().Registry(&ServiceAccountServiceImpl{})
}

var _ serviceaccount.Service = (*ServiceAccountServiceImpl)(nil)

type ServiceAccountServiceImpl struct {
	ioc.ObjectImpl
	userSvc   user.Service
	policySvc policy.Service
	tokenSvc  token.Service
}

func (i *ServiceAccountServiceImpl) Name() string { return serviceaccount.AppName }

func (i *ServiceAccountServiceImpl) Init() error {
	i.userSvc = user.GetService()
	i.policySvc = policy.GetService()
	i.tokenSvc = token.GetService()
	if datasource.Get().AutoMigrate {
		if err := datasource.DB().AutoMigrate(&serviceaccount.WorkloadIdentityBinding{}); err != nil {
			return err
		}
	}
	return nil
}

func (i *ServiceAccountServiceImpl) Create(ctx context.Context, in *serviceaccount.CreateRequest) (*serviceaccount.View, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	ns := strings.TrimSpace(in.Namespace)
	name := strings.TrimSpace(in.Name)
	if ns == "" || name == "" {
		return nil, exception.NewBadRequest("namespace and name are required")
	}
	if len(in.RoleIds) == 0 {
		return nil, exception.NewBadRequest("至少绑定一个角色")
	}

	roleReq := role.NewQueryRoleRequest().AddRoleId(in.RoleIds...)
	roleReq.PageSize = uint64(len(in.RoleIds))
	roleSet, err := role.GetService().QueryRole(ctx, roleReq)
	if err != nil {
		return nil, err
	}
	if len(roleSet.Items) != len(in.RoleIds) {
		return nil, exception.NewBadRequest("存在无效角色")
	}
	for _, r := range roleSet.Items {
		if !r.IsNamespaceScope() {
			return nil, exception.NewBadRequest("Service Account 仅允许绑定空间角色，禁止绑定全局角色 %s", r.Name)
		}
	}
	if err := assertAgentHardBanRoles(ctx, roleSet.Items); err != nil {
		return nil, err
	}
	if err := assertAgentAllowedPurposes(ctx, ns, roleSet.Items); err != nil {
		return nil, err
	}
	if err := assertAgentDebugBindable(ctx, roleSet.Items, false); err != nil {
		return nil, err
	}

	uname := buildSAUserName(ns, name)
	pass, err := randomPassword()
	if err != nil {
		return nil, err
	}
	display := strings.TrimSpace(in.DisplayName)
	if display == "" {
		display = name
	}

	ureq := user.NewCreateUserRequest()
	ureq.Provider = user.PROVIDER_LOCAL
	ureq.CreateType = user.CREATE_TYPE_ADMIN
	ureq.UserName = uname
	ureq.Password = pass
	ureq.Description = strings.TrimSpace(in.Description)
	ureq.Type = user.TYPE_SERVICE
	ureq.UserKind = user.UserKindService
	ureq.PrimaryNamespace = ns
	ureq.NickName = display
	ureq.EnabledApi = true
	ureq.Activate = true
	ureq.Locked = false
	ureq.IsAdmin = false
	// 避免空 email 唯一索引冲突
	ureq.Email = fmt.Sprintf("%s@service.local", uname)

	if client := strings.TrimSpace(in.AgentClient); client != "" || in.AuditReads {
		ureq.Extras = map[string]string{}
		if client != "" {
			ureq.Extras[serviceaccount.ExtraAgentClient] = client
		}
		if in.AuditReads {
			ureq.Extras[serviceaccount.ExtraAuditReads] = "true"
		}
	}

	u, err := i.userSvc.CreateUser(ctx, ureq)
	if err != nil {
		return nil, err
	}

	preq := policy.NewCreatePolicyRequest()
	preq.UserId = u.Id
	preq.Namespace = ns
	preq.RoleIds = append([]uint64{}, in.RoleIds...)
	preq.Enabled = true
	preq.GrantType = policy.GrantPermanent
	preq.Source = policy.SourceSystem
	if _, err := i.policySvc.CreatePolicy(ctx, preq); err != nil {
		_, _ = i.userSvc.DeleteUser(ctx, user.NewDeleteUserRequest(fmt.Sprintf("%d", u.Id)))
		return nil, err
	}

	view, err := i.toView(ctx, u, ns)
	if err != nil {
		return nil, err
	}
	i.recordSAEvent(ctx, ns, view, event.TypeServiceAccountCreated, "创建服务账号")
	return view, nil
}

func (i *ServiceAccountServiceImpl) Query(ctx context.Context, in *serviceaccount.QueryRequest) (*types.Set[*serviceaccount.View], error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	ns := strings.TrimSpace(in.Namespace)
	if ns == "" {
		return nil, exception.NewBadRequest("namespace is required")
	}
	if in.PageRequest == nil {
		in.PageRequest = serviceaccount.NewQueryRequest().PageRequest
	}

	q := user.NewQueryUserRequest()
	q.PageRequest = in.PageRequest
	q.UserKind = user.UserKindService
	q.PrimaryNamespace = ns
	set, err := i.userSvc.QueryUser(ctx, q)
	if err != nil {
		return nil, err
	}
	out := types.New[*serviceaccount.View]()
	out.Total = set.Total
	for _, u := range set.Items {
		v, err := i.toView(ctx, u, ns)
		if err != nil {
			return nil, err
		}
		out.Add(v)
	}
	return out, nil
}

func (i *ServiceAccountServiceImpl) Describe(ctx context.Context, in *serviceaccount.DescribeRequest) (*serviceaccount.View, error) {
	u, err := i.loadSA(ctx, in.Id, in.Namespace)
	if err != nil {
		return nil, err
	}
	return i.toView(ctx, u, strings.TrimSpace(in.Namespace))
}

func (i *ServiceAccountServiceImpl) Update(ctx context.Context, in *serviceaccount.UpdateRequest) (*serviceaccount.View, error) {
	u, err := i.loadSA(ctx, in.Id, in.Namespace)
	if err != nil {
		return nil, err
	}
	ns := strings.TrimSpace(in.Namespace)
	now := time.Now()
	if dn := strings.TrimSpace(in.DisplayName); dn != "" {
		u.NickName = dn
	}
	u.Description = strings.TrimSpace(in.Description)
	u.UpdatedAt = &now

	if in.AgentClient != nil {
		if u.Extras == nil {
			u.Extras = map[string]string{}
		}
		client := strings.TrimSpace(*in.AgentClient)
		if client == "" {
			delete(u.Extras, serviceaccount.ExtraAgentClient)
		} else {
			u.Extras[serviceaccount.ExtraAgentClient] = client
		}
	}

	auditReadsChanged := false
	if in.AuditReads != nil {
		if u.Extras == nil {
			u.Extras = map[string]string{}
		}
		if *in.AuditReads {
			u.Extras[serviceaccount.ExtraAuditReads] = "true"
		} else {
			delete(u.Extras, serviceaccount.ExtraAuditReads)
		}
		auditReadsChanged = true
	}

	if in.Enabled != nil {
		locked := !*in.Enabled
		u.Locked = locked
		if locked {
			if err := i.revokeAllKeys(ctx, u.Id); err != nil {
				return nil, err
			}
		}
	}

	if err := datasource.DBFromCtx(ctx).Save(u).Error; err != nil {
		return nil, err
	}

	if auditReadsChanged {
		enabled := u.Extras != nil && strings.EqualFold(strings.TrimSpace(u.Extras[serviceaccount.ExtraAuditReads]), "true")
		if err := i.syncAPIKeyAuditReads(ctx, u.Id, enabled); err != nil {
			return nil, err
		}
	}

	if in.RoleIds != nil {
		if err := i.replaceSARoles(ctx, u.Id, ns, *in.RoleIds); err != nil {
			return nil, err
		}
	}

	view, err := i.toView(ctx, u, ns)
	if err != nil {
		return nil, err
	}
	i.recordSAEvent(ctx, ns, view, event.TypeServiceAccountUpdated, "更新服务账号")
	return view, nil
}

// replaceSARoles 将 SA 在本空间的角色绑定整体替换为目标集合。
func (i *ServiceAccountServiceImpl) replaceSARoles(ctx context.Context, userId uint64, ns string, roleIds []uint64) error {
	if len(roleIds) == 0 {
		return exception.NewBadRequest("至少绑定一个角色")
	}
	seen := map[uint64]struct{}{}
	uniq := make([]uint64, 0, len(roleIds))
	for _, id := range roleIds {
		if id == 0 {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		uniq = append(uniq, id)
	}
	if len(uniq) == 0 {
		return exception.NewBadRequest("至少绑定一个角色")
	}

	roleReq := role.NewQueryRoleRequest().AddRoleId(uniq...)
	roleReq.PageSize = uint64(len(uniq))
	roleSet, err := role.GetService().QueryRole(ctx, roleReq)
	if err != nil {
		return err
	}
	if len(roleSet.Items) != len(uniq) {
		return exception.NewBadRequest("存在无效角色")
	}
	for _, r := range roleSet.Items {
		if !r.IsNamespaceScope() {
			return exception.NewBadRequest("Service Account 仅允许绑定空间角色，禁止绑定全局角色 %s", r.Name)
		}
	}
	if err := assertAgentHardBanRoles(ctx, roleSet.Items); err != nil {
		return err
	}
	if err := assertAgentAllowedPurposes(ctx, ns, roleSet.Items); err != nil {
		return err
	}
	hadDebug, err := i.userHasRoleName(ctx, userId, ns, role.ROLE_AI_DEBUG)
	if err != nil {
		return err
	}
	if err := assertAgentDebugBindable(ctx, roleSet.Items, hadDebug); err != nil {
		return err
	}

	pq := policy.NewQueryPolicyRequest()
	pq.PageSize = 500
	pq.Namespace = ns
	pq.AddUserId(userId)
	pset, err := i.policySvc.QueryPolicy(ctx, pq)
	if err != nil {
		return err
	}
	have := map[uint64]*policy.Policy{}
	for _, p := range pset.Items {
		if p == nil {
			continue
		}
		p.EnsureRoleIds()
		have[p.RoleId] = p
	}
	want := map[uint64]struct{}{}
	for _, rid := range uniq {
		want[rid] = struct{}{}
	}

	for _, rid := range uniq {
		if _, ok := have[rid]; ok {
			continue
		}
		preq := policy.NewCreatePolicyRequest()
		preq.UserId = userId
		preq.Namespace = ns
		preq.RoleIds = []uint64{rid}
		preq.Enabled = true
		preq.GrantType = policy.GrantPermanent
		preq.Source = policy.SourceSystem
		if _, err := i.policySvc.CreatePolicy(ctx, preq); err != nil {
			return err
		}
	}
	for rid, p := range have {
		if _, ok := want[rid]; ok {
			continue
		}
		dreq := policy.NewDeletePolicyRequest()
		dreq.SetId(p.Id)
		if _, err := i.policySvc.DeletePolicy(ctx, dreq); err != nil {
			return err
		}
	}
	return nil
}

func (i *ServiceAccountServiceImpl) Delete(ctx context.Context, in *serviceaccount.DeleteRequest) (*serviceaccount.View, error) {
	u, err := i.loadSA(ctx, in.Id, in.Namespace)
	if err != nil {
		return nil, err
	}
	ns := strings.TrimSpace(in.Namespace)
	view, err := i.toView(ctx, u, ns)
	if err != nil {
		return nil, err
	}
	if err := i.revokeAllKeys(ctx, u.Id); err != nil {
		return nil, err
	}
	// 删除本空间 Policy
	pq := policy.NewQueryPolicyRequest()
	pq.PageSize = 500
	pq.Namespace = ns
	pq.AddUserId(u.Id)
	pset, err := i.policySvc.QueryPolicy(ctx, pq)
	if err != nil {
		return nil, err
	}
	for _, p := range pset.Items {
		dreq := policy.NewDeletePolicyRequest()
		dreq.SetId(p.Id)
		if _, err := i.policySvc.DeletePolicy(ctx, dreq); err != nil {
			return nil, err
		}
	}
	if _, err := i.userSvc.DeleteUser(ctx, user.NewDeleteUserRequest(fmt.Sprintf("%d", u.Id))); err != nil {
		return nil, err
	}
	i.recordSAEvent(ctx, ns, view, event.TypeServiceAccountDeleted, "删除服务账号")
	return view, nil
}

func (i *ServiceAccountServiceImpl) CreateAPIKey(ctx context.Context, in *serviceaccount.CreateAPIKeyRequest) (*serviceaccount.APIKeyCreated, error) {
	u, err := i.loadSA(ctx, in.ServiceAccountId, in.Namespace)
	if err != nil {
		return nil, err
	}
	if u.Locked || !u.EnabledApi {
		return nil, exception.NewBadRequest("Service Account 已禁用，无法创建 API Key")
	}
	name := strings.TrimSpace(in.Name)
	if name == "" {
		return nil, exception.NewBadRequest("name is required")
	}
	if len(in.Scopes) == 0 {
		return nil, exception.NewBadRequest("scopes 不能为空")
	}
	if in.SyncToSecret && !in.SyncAck {
		return nil, exception.NewBadRequest("同步为交付密钥须勾选风险确认（sync_ack）")
	}
	if in.SyncToOpsSecret && !in.SyncOpsAck {
		return nil, exception.NewBadRequest("同步为运维密钥须勾选风险确认（sync_ops_ack）")
	}

	ttl := in.ExpireTTLSecond
	if err := i.enforceHighRiskKeyTTL(ctx, u, strings.TrimSpace(in.Namespace), &ttl); err != nil {
		return nil, err
	}

	creq := token.NewCreateCredentialRequest()
	creq.UserId = in.OperatorId
	creq.SubjectUserId = u.Id
	creq.UserName = u.UserName
	creq.Kind = token.CREDENTIAL_KIND_API_TOKEN
	creq.Name = name
	creq.Scopes = in.Scopes
	creq.Namespace = u.PrimaryNamespace
	creq.ExpireTTLSecond = ttl

	tk, err := i.tokenSvc.CreateCredential(ctx, creq)
	if err != nil {
		return nil, err
	}
	if err := i.stampAPIKeyAuditReads(ctx, tk, u); err != nil {
		return nil, err
	}
	view := toAPIKeyView(tk)
	out := &serviceaccount.APIKeyCreated{
		APIKeyView:  view,
		AccessToken: tk.AccessToken,
	}
	op := operatorLabel(ctx, in.OperatorId)
	var warns []string
	if in.SyncToSecret {
		sid, sname, warn := i.syncAPIKeyToSecret(ctx, u, tk, tk.AccessToken, op, secret.DOMAIN_DELIVERY)
		if sid != "" {
			out.LinkedSecretId = sid
			out.LinkedSecretName = sname
			view.LinkedSecretId = sid
			view.LinkedSecretName = sname
		}
		if warn != "" {
			warns = append(warns, warn)
		}
	}
	if in.SyncToOpsSecret {
		sid, sname, warn := i.syncAPIKeyToSecret(ctx, u, tk, tk.AccessToken, op, secret.DOMAIN_OPS)
		if sid != "" {
			out.LinkedOpsSecretId = sid
			out.LinkedOpsSecretName = sname
			view.LinkedOpsSecretId = sid
			view.LinkedOpsSecretName = sname
		}
		if warn != "" {
			warns = append(warns, warn)
		}
	}
	out.LinkedSecretWarning = joinWarnings(warns...)
	i.recordAPIKeyEvent(ctx, u.PrimaryNamespace, tk, op, event.TypeAPIKeyCreated, "创建 API Key", map[string]string{
		"service_account_id": fmt.Sprintf("%d", u.Id),
		"sa_id":              fmt.Sprintf("%d", u.Id),
	})
	return out, nil
}

func (i *ServiceAccountServiceImpl) QueryAPIKeys(ctx context.Context, in *serviceaccount.QueryAPIKeyRequest) (*types.Set[*serviceaccount.APIKeyView], error) {
	u, err := i.loadSA(ctx, in.ServiceAccountId, in.Namespace)
	if err != nil {
		return nil, err
	}
	page := in.PageRequest
	if page == nil {
		page = request.NewDefaultPageRequest()
	}
	query := datasource.DBFromCtx(ctx).Model(&token.Token{}).
		Where("user_id = ? AND source = ?", u.Id, token.SOURCE_API).
		Where("extras LIKE ?", "%\"kind\":\""+token.CREDENTIAL_KIND_API_TOKEN+"\"%")

	out := types.New[*serviceaccount.APIKeyView]()
	if err := query.Count(&out.Total).Error; err != nil {
		return nil, err
	}
	var items []*token.Token
	if err := query.Order("issue_at desc").
		Offset(int(page.ComputeOffset())).
		Limit(int(page.PageSize)).
		Find(&items).Error; err != nil {
		return nil, err
	}
	ids := make([]uint64, 0, len(items))
	for _, tk := range items {
		view := toAPIKeyView(tk)
		out.Add(view)
		ids = append(ids, tk.Id)
	}
	lastMap := usage.BatchLastUsed(ctx, ids)
	firstMap := usage.BatchFirstUsed(ctx, ids)
	now := time.Now().UTC()
	for _, view := range out.Items {
		enrichAPIKeyUsage(view, lastMap[view.Id], firstMap[view.Id], now)
	}
	return out, nil
}

func (i *ServiceAccountServiceImpl) DescribeAPIKey(ctx context.Context, in *serviceaccount.DescribeAPIKeyRequest) (*serviceaccount.APIKeyView, error) {
	u, err := i.loadSA(ctx, in.ServiceAccountId, in.Namespace)
	if err != nil {
		return nil, err
	}
	tk := token.NewToken()
	err = datasource.DBFromCtx(ctx).
		Where("id = ? AND user_id = ? AND source = ?", in.CredentialId, u.Id, token.SOURCE_API).
		First(tk).Error
	if err != nil {
		return nil, exception.NewNotFound("api key %d not found", in.CredentialId)
	}
	if tk.CredentialKind() != token.CREDENTIAL_KIND_API_TOKEN {
		return nil, exception.NewNotFound("api key %d not found", in.CredentialId)
	}
	view := toAPIKeyView(tk)
	if uv, uerr := usage.DescribeUsage(ctx, tk.Id); uerr == nil && uv != nil {
		view.LastUsedAt = uv.LastUsedAt
		view.FirstUsedAt = uv.FirstUsedAt
		view.UsageStatus = uv.UsageStatus
	} else {
		enrichAPIKeyUsage(view, nil, nil, time.Now().UTC())
	}
	if enc, eerr := encryptionViewFromToken(tk, false); eerr == nil {
		view.Encryption = enc
	}
	return view, nil
}

func (i *ServiceAccountServiceImpl) GetAPIKeyUsage(ctx context.Context, in *serviceaccount.DescribeAPIKeyRequest) (*usage.UsageView, error) {
	if _, err := i.DescribeAPIKey(ctx, in); err != nil {
		return nil, err
	}
	return usage.DescribeUsage(ctx, in.CredentialId)
}

func (i *ServiceAccountServiceImpl) UpdateAPIKey(ctx context.Context, in *serviceaccount.UpdateAPIKeyRequest) (*serviceaccount.APIKeyView, error) {
	u, err := i.loadSA(ctx, in.ServiceAccountId, in.Namespace)
	if err != nil {
		return nil, err
	}
	if u.Locked || !u.EnabledApi {
		return nil, exception.NewBadRequest("Service Account 已禁用，无法调整 API Key")
	}
	if len(in.Scopes) == 0 {
		return nil, exception.NewBadRequest("scopes 不能为空")
	}
	tk, err := i.tokenSvc.UpdateCredentialScopes(ctx, &token.UpdateCredentialScopesRequest{
		Id:     in.CredentialId,
		UserId: u.Id,
		Scopes: in.Scopes,
		Name:   in.Name,
	})
	if err != nil {
		return nil, err
	}
	op := operatorLabel(ctx, in.OperatorId)
	i.recordAPIKeyEvent(ctx, u.PrimaryNamespace, tk, op, event.TypeAPIKeyScopesUpdated, "调整 API Key 能力", map[string]string{
		"service_account_id": fmt.Sprintf("%d", u.Id),
		"sa_id":              fmt.Sprintf("%d", u.Id),
	})
	view := toAPIKeyView(tk)
	if uv, uerr := usage.DescribeUsage(ctx, tk.Id); uerr == nil && uv != nil {
		view.LastUsedAt = uv.LastUsedAt
		view.FirstUsedAt = uv.FirstUsedAt
		view.UsageStatus = uv.UsageStatus
	}
	return view, nil
}

func (i *ServiceAccountServiceImpl) RevokeAPIKey(ctx context.Context, in *serviceaccount.RevokeAPIKeyRequest) error {
	u, err := i.loadSA(ctx, in.ServiceAccountId, in.Namespace)
	if err != nil {
		return err
	}
	tk, err := i.tokenSvc.RevokeCredential(ctx, token.NewRevokeCredentialRequest(in.CredentialId, u.Id))
	if err != nil {
		return err
	}
	usage.ClearHot(ctx, in.CredentialId)
	op := operatorLabel(ctx, in.OperatorId)
	if linked := tk.LinkedSecretId(); linked != "" {
		i.deactivateLinkedSecret(ctx, u.PrimaryNamespace, linked, op, tk)
	}
	if linked := tk.LinkedOpsSecretId(); linked != "" {
		i.deactivateLinkedSecret(ctx, u.PrimaryNamespace, linked, op, tk)
	}
	i.recordAPIKeyEvent(ctx, u.PrimaryNamespace, tk, op, event.TypeAPIKeyRevoked, "吊销 API Key", map[string]string{
		"service_account_id": fmt.Sprintf("%d", u.Id),
		"sa_id":              fmt.Sprintf("%d", u.Id),
	})
	return nil
}

func (i *ServiceAccountServiceImpl) RotateAPIKey(ctx context.Context, in *serviceaccount.RotateAPIKeyRequest) (*serviceaccount.APIKeyCreated, error) {
	u, err := i.loadSA(ctx, in.ServiceAccountId, in.Namespace)
	if err != nil {
		return nil, err
	}
	if u.Locked || !u.EnabledApi {
		return nil, exception.NewBadRequest("Service Account 已禁用，无法轮换 API Key")
	}
	tk, err := i.tokenSvc.RotateCredential(ctx, token.NewRotateCredentialRequest(in.CredentialId, u.Id))
	if err != nil {
		return nil, err
	}
	if err := i.stampAPIKeyAuditReads(ctx, tk, u); err != nil {
		return nil, err
	}
	view := toAPIKeyView(tk)
	out := &serviceaccount.APIKeyCreated{
		APIKeyView:  view,
		AccessToken: tk.AccessToken,
	}
	op := operatorLabel(ctx, in.OperatorId)
	var warns []string
	if linked := tk.LinkedSecretId(); linked != "" {
		out.LinkedSecretId = linked
		out.LinkedSecretName = tk.LinkedSecretName()
		view.LinkedSecretId = linked
		view.LinkedSecretName = tk.LinkedSecretName()
		if warn := i.updateLinkedSecretValue(ctx, u.PrimaryNamespace, linked, tk.AccessToken, op, tk); warn != "" {
			warns = append(warns, warn)
		}
	}
	if linked := tk.LinkedOpsSecretId(); linked != "" {
		out.LinkedOpsSecretId = linked
		out.LinkedOpsSecretName = tk.LinkedOpsSecretName()
		view.LinkedOpsSecretId = linked
		view.LinkedOpsSecretName = tk.LinkedOpsSecretName()
		if warn := i.updateLinkedSecretValue(ctx, u.PrimaryNamespace, linked, tk.AccessToken, op, tk); warn != "" {
			warns = append(warns, warn)
		}
	}
	out.LinkedSecretWarning = joinWarnings(warns...)
	i.recordAPIKeyEvent(ctx, u.PrimaryNamespace, tk, op, event.TypeAPIKeyRotated, "轮换 API Key", map[string]string{
		"service_account_id": fmt.Sprintf("%d", u.Id),
		"sa_id":              fmt.Sprintf("%d", u.Id),
	})
	return out, nil
}

func (i *ServiceAccountServiceImpl) IssueRuntimeToken(ctx context.Context, in *serviceaccount.IssueRuntimeTokenRequest) (*serviceaccount.APIKeyCreated, error) {
	u, err := i.loadSA(ctx, in.ServiceAccountId, in.Namespace)
	if err != nil {
		return nil, err
	}
	if u.Locked || !u.EnabledApi {
		return nil, exception.NewBadRequest("Service Account 已禁用，无法签发 Runtime Token")
	}
	ttl := in.TTLSecond
	if ttl <= 0 {
		ttl = 1800
	}
	if ttl > 3600 {
		ttl = 3600
	}
	scopes := in.Scopes
	if len(scopes) == 0 {
		return nil, exception.NewBadRequest("scopes 不能为空：请传入本次运行所需的最小权限码")
	}
	creq := token.NewCreateCredentialRequest()
	creq.UserId = in.OperatorId
	creq.SubjectUserId = u.Id
	creq.UserName = u.UserName
	creq.Kind = token.CREDENTIAL_KIND_RUNTIME_TOKEN
	creq.Name = fmt.Sprintf("runtime-%d", time.Now().Unix())
	creq.Scopes = scopes
	creq.Namespace = u.PrimaryNamespace
	creq.ExpireTTLSecond = ttl
	tk, err := i.tokenSvc.CreateCredential(ctx, creq)
	if err != nil {
		return nil, err
	}
	view := toAPIKeyView(tk)
	return &serviceaccount.APIKeyCreated{
		APIKeyView:  view,
		AccessToken: tk.AccessToken,
	}, nil
}

func (i *ServiceAccountServiceImpl) loadSA(ctx context.Context, id uint64, ns string) (*user.User, error) {
	if id == 0 {
		return nil, exception.NewBadRequest("id is required")
	}
	ns = strings.TrimSpace(ns)
	if ns == "" {
		return nil, exception.NewBadRequest("namespace is required")
	}
	u, err := i.userSvc.DescribeUser(ctx, user.NewDescribeUserRequestById(fmt.Sprintf("%d", id)))
	if err != nil {
		return nil, err
	}
	if !u.IsServiceAccount() {
		return nil, exception.NewNotFound("service account %d not found", id)
	}
	if u.PrimaryNamespace != ns {
		return nil, exception.NewNotFound("service account %d not in namespace %s", id, ns)
	}
	return u, nil
}

func (i *ServiceAccountServiceImpl) toView(ctx context.Context, u *user.User, ns string) (*serviceaccount.View, error) {
	roleIds := []uint64{}
	pq := policy.NewQueryPolicyRequest()
	pq.PageSize = 200
	pq.Namespace = ns
	pq.AddUserId(u.Id)
	pq.SetEnabled(true)
	pset, err := i.policySvc.QueryPolicy(ctx, pq)
	if err != nil {
		return nil, err
	}
	seen := map[uint64]struct{}{}
	for _, p := range pset.Items {
		if p == nil || !p.IsEffective() {
			continue
		}
		p.EnsureRoleIds()
		if _, ok := seen[p.RoleId]; ok {
			continue
		}
		seen[p.RoleId] = struct{}{}
		roleIds = append(roleIds, p.RoleId)
	}

	roles := []serviceaccount.RoleRef{}
	if len(roleIds) > 0 {
		roleReq := role.NewQueryRoleRequest().AddRoleId(roleIds...)
		roleReq.PageSize = uint64(len(roleIds))
		roleSet, err := role.GetService().QueryRole(ctx, roleReq)
		if err != nil {
			return nil, err
		}
		for _, r := range roleSet.Items {
			if r == nil {
				continue
			}
			roles = append(roles, serviceaccount.RoleRef{
				Id:          r.Id,
				Name:        r.Name,
				DisplayName: r.DisplayName,
			})
		}
	}

	var apiKeyCount int64
	active := true
	kq := token.NewQueryCredentialRequest(u.Id)
	kq.Active = &active
	kq.PageSize = 1
	kq.PageNumber = 1
	kq.Kind = token.CREDENTIAL_KIND_API_TOKEN
	kset, err := i.tokenSvc.QueryCredential(ctx, kq)
	if err != nil {
		return nil, err
	}
	if kset != nil {
		apiKeyCount = kset.Total
	}

	agentClient := ""
	auditReads := false
	if u.Extras != nil {
		agentClient = strings.TrimSpace(u.Extras[serviceaccount.ExtraAgentClient])
		v := strings.ToLower(strings.TrimSpace(u.Extras[serviceaccount.ExtraAuditReads]))
		auditReads = v == "true" || v == "1" || v == "yes"
	}

	return &serviceaccount.View{
		Id:               u.Id,
		UserName:         u.UserName,
		DisplayName:      firstNonEmpty(u.NickName, u.UserName),
		Description:      u.Description,
		PrimaryNamespace: u.PrimaryNamespace,
		Enabled:          !u.Locked,
		RoleIds:          roleIds,
		Roles:            roles,
		ApiKeyCount:      apiKeyCount,
		CreatedAt:        u.CreatedAt.Format(time.RFC3339),
		AgentClient:      agentClient,
		AuditReads:       auditReads,
	}, nil
}

const (
	highRiskKeyDefaultTTLSec = int64(90 * 24 * 3600)
	highRiskKeyMaxTTLSec     = int64(180 * 24 * 3600)
)

// enforceHighRiskKeyTTL：SA 有效能力含任一 agent_risk=high 时，新 Key 必须过期（默认 90d，上限 180d）。
func (i *ServiceAccountServiceImpl) enforceHighRiskKeyTTL(ctx context.Context, u *user.User, ns string, ttl *int64) error {
	if ttl == nil || u == nil {
		return nil
	}
	view, err := i.toView(ctx, u, ns)
	if err != nil {
		return err
	}
	if len(view.RoleIds) == 0 {
		return nil
	}
	codes, err := permission.GetService().ListPermissionsByRoleIDs(ctx, view.RoleIds)
	if err != nil {
		return err
	}
	if len(codes) == 0 {
		return nil
	}
	for _, c := range codes {
		if c == "*" {
			if *ttl <= 0 {
				*ttl = highRiskKeyDefaultTTLSec
			}
			if *ttl > highRiskKeyMaxTTLSec {
				return exception.NewBadRequest("含高危能力的 API Key 过期时间上限为 180 天")
			}
			return nil
		}
	}
	q := permission.NewQueryPermissionRequest()
	q.PageSize = uint64(len(codes))
	if q.PageSize < 50 {
		q.PageSize = 50
	}
	q.AddCode(codes...)
	set, err := permission.GetService().QueryPermission(ctx, q)
	if err != nil {
		return err
	}
	high := false
	for _, p := range set.Items {
		if p != nil && p.AgentRisk == "high" {
			high = true
			break
		}
	}
	if !high {
		return nil
	}
	if *ttl <= 0 {
		*ttl = highRiskKeyDefaultTTLSec
	}
	if *ttl > highRiskKeyMaxTTLSec {
		return exception.NewBadRequest("含高危能力的 API Key 过期时间上限为 180 天")
	}
	return nil
}

func (i *ServiceAccountServiceImpl) revokeAllKeys(ctx context.Context, userId uint64) error {

	active := true
	q := token.NewQueryCredentialRequest(userId)
	q.Active = &active
	q.PageSize = 200
	q.Kind = token.CREDENTIAL_KIND_API_TOKEN
	set, err := i.tokenSvc.QueryCredential(ctx, q)
	if err != nil {
		return err
	}
	for _, item := range set.Items {
		if item.Locked {
			continue
		}
		tk, err := i.tokenSvc.RevokeCredential(ctx, token.NewRevokeCredentialRequest(item.Id, userId))
		if err != nil {
			return err
		}
		if linked := tk.LinkedSecretId(); linked != "" {
			ns := strings.TrimSpace(tk.NamespaceName)
			i.deactivateLinkedSecret(ctx, ns, linked, "system", tk)
		}
		if linked := tk.LinkedOpsSecretId(); linked != "" {
			ns := strings.TrimSpace(tk.NamespaceName)
			i.deactivateLinkedSecret(ctx, ns, linked, "system", tk)
		}
	}
	return nil
}

func buildSAUserName(ns, name string) string {
	name = strings.ToLower(strings.TrimSpace(name))
	name = strings.ReplaceAll(name, " ", "-")
	return fmt.Sprintf("sa.%s.%s", ns, name)
}

func randomPassword() (string, error) {
	b := make([]byte, 24)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

func enrichAPIKeyUsage(view *serviceaccount.APIKeyView, last, first *time.Time, now time.Time) {
	if view == nil {
		return
	}
	if last != nil {
		view.LastUsedAt = last.UTC().Format(time.RFC3339)
	}
	if first != nil {
		view.FirstUsedAt = first.UTC().Format(time.RFC3339)
	}
	view.UsageStatus = usage.ClassifyUsageStatus(last, now)
}

func userAuditReadsEnabled(u *user.User) bool {
	if u == nil || u.Extras == nil {
		return false
	}
	v := strings.ToLower(strings.TrimSpace(u.Extras[serviceaccount.ExtraAuditReads]))
	return v == "true" || v == "1" || v == "yes"
}

// stampAPIKeyAuditReads 创建/轮换后把 SA 的 W2 开关写入 Key extras。
func (i *ServiceAccountServiceImpl) stampAPIKeyAuditReads(ctx context.Context, tk *token.Token, u *user.User) error {
	if tk == nil {
		return nil
	}
	if tk.Extras == nil {
		tk.Extras = map[string]string{}
	}
	want := userAuditReadsEnabled(u)
	have := strings.EqualFold(strings.TrimSpace(tk.Extras[token.EXTRA_AUDIT_READS]), "true")
	if want == have {
		return nil
	}
	if want {
		tk.Extras[token.EXTRA_AUDIT_READS] = "true"
	} else {
		delete(tk.Extras, token.EXTRA_AUDIT_READS)
	}
	return datasource.DBFromCtx(ctx).Model(tk).Where("id = ?", tk.Id).Select("Extras").Updates(tk).Error
}

// syncAPIKeyAuditReads 更新 SA 开关后同步到全部长期 API Key（不含 runtime）。
func (i *ServiceAccountServiceImpl) syncAPIKeyAuditReads(ctx context.Context, userId uint64, enabled bool) error {
	db := datasource.DBFromCtx(ctx)
	var tokens []*token.Token
	err := db.Where("user_id = ? AND source = ?", userId, token.SOURCE_API).
		Where("extras LIKE ?", "%\"kind\":\""+token.CREDENTIAL_KIND_API_TOKEN+"\"%").
		Find(&tokens).Error
	if err != nil {
		return err
	}
	for _, tk := range tokens {
		if tk == nil {
			continue
		}
		if tk.Extras == nil {
			tk.Extras = map[string]string{}
		}
		if enabled {
			tk.Extras[token.EXTRA_AUDIT_READS] = "true"
		} else {
			delete(tk.Extras, token.EXTRA_AUDIT_READS)
		}
		if err := db.Model(tk).Where("id = ?", tk.Id).Select("Extras").Updates(tk).Error; err != nil {
			return err
		}
	}
	return nil
}

func (i *ServiceAccountServiceImpl) userHasRoleName(ctx context.Context, userId uint64, ns, roleName string) (bool, error) {
	if userId == 0 || ns == "" || roleName == "" {
		return false, nil
	}
	pq := policy.NewQueryPolicyRequest()
	pq.PageSize = 500
	pq.Namespace = ns
	pq.AddUserId(userId)
	pset, err := i.policySvc.QueryPolicy(ctx, pq)
	if err != nil {
		return false, err
	}
	ids := make([]uint64, 0, len(pset.Items))
	seen := map[uint64]struct{}{}
	for _, p := range pset.Items {
		if p == nil || !p.IsEffective() {
			continue
		}
		p.EnsureRoleIds()
		if p.RoleId == 0 {
			continue
		}
		if _, ok := seen[p.RoleId]; ok {
			continue
		}
		seen[p.RoleId] = struct{}{}
		ids = append(ids, p.RoleId)
	}
	if len(ids) == 0 {
		return false, nil
	}
	roleReq := role.NewQueryRoleRequest().AddRoleId(ids...)
	roleReq.PageSize = uint64(len(ids))
	roleSet, err := role.GetService().QueryRole(ctx, roleReq)
	if err != nil {
		return false, err
	}
	for _, r := range roleSet.Items {
		if r != nil && r.Name == roleName {
			return true, nil
		}
	}
	return false, nil
}

func toAPIKeyView(tk *token.Token) *serviceaccount.APIKeyView {
	view := credentialViewToAPIKey(token.NewCredentialViewFromToken(tk))
	if enc, err := encryptionViewFromToken(tk, false); err == nil {
		view.Encryption = enc
	}
	return view
}

func credentialViewToAPIKey(v *token.CredentialView) *serviceaccount.APIKeyView {
	if v == nil {
		return &serviceaccount.APIKeyView{}
	}
	out := &serviceaccount.APIKeyView{
		Id:                  v.Id,
		Name:                v.Name,
		AccessTokenMasked:   v.AccessTokenMasked,
		Scopes:              v.Scopes,
		IssueAt:             v.IssueAt.Format(time.RFC3339),
		Locked:              v.Locked,
		LinkedSecretId:      v.LinkedSecretId,
		LinkedSecretName:    v.LinkedSecretName,
		LinkedOpsSecretId:   v.LinkedOpsSecretId,
		LinkedOpsSecretName: v.LinkedOpsSecretName,
	}
	if v.AccessTokenExpiredAt != nil {
		out.ExpiredAt = v.AccessTokenExpiredAt.Format(time.RFC3339)
		out.Expired = time.Now().After(*v.AccessTokenExpiredAt)
	}
	return out
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}
