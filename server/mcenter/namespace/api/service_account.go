package api

import (
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/infraboard/shipdeck/server/mcenter/authz"
	"github.com/infraboard/shipdeck/server/mcenter/endpoint"
	"github.com/infraboard/shipdeck/server/mcenter/namespace"
	"github.com/infraboard/shipdeck/server/mcenter/permission"
	"github.com/infraboard/shipdeck/server/mcenter/serviceaccount"
	"github.com/infraboard/shipdeck/server/mcenter/token"
	"github.com/infraboard/shipdeck/server/mcenter/token/encryption"
	"github.com/infraboard/shipdeck/server/mcenter/token/middleware"

	restfulspec "github.com/emicklei/go-restful-openapi/v2"
	"github.com/emicklei/go-restful/v3"
	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/http/request"
	"github.com/infraboard/mcube/v2/http/restful/response"
	"github.com/infraboard/mcube/v2/ioc/apps/apidoc"
	"github.com/infraboard/mcube/v2/ioc/config/application"
)

func (h *NamespaceRestfulApiHandler) registerServiceAccountRoutes(ws *restful.WebService) {
	tags := []string{"Service Account"}

	ws.Route(ws.GET("/{id}/service_accounts").To(h.QueryServiceAccounts).
		Doc("空间 Service Account 列表").
		Notes("空间 Service Account 列表。支持分页与筛选（见 Query 参数）。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMcenterServiceAccountManage)).
		Param(restful.PathParameter("id", "Namespace Id")).
		Returns(200, "OK", nil))

	ws.Route(ws.POST("/{id}/service_accounts").To(h.CreateServiceAccount).
		Doc("创建 Service Account").
		Notes("创建 Service Account。请求体字段见 Schema；成功返回资源对象。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMcenterServiceAccountManage)).
		Param(restful.PathParameter("id", "Namespace Id")).
		Reads(serviceaccount.CreateRequest{}).
		Returns(200, "OK", serviceaccount.View{}))

	// 固定路径须在 /{sa_id} 之前。
	ws.Route(ws.GET("/{id}/service_accounts/encryption_catalog").To(h.GetServiceAccountEncryptionCatalog).
		Doc("应用层加密（MLE）字典").
		Notes("算法、状态、错误码说明；前端禁止本地硬编码。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMcenterServiceAccountManage)).
		Param(restful.PathParameter("id", "Namespace Id")).
		Returns(200, "OK", nil))

	ws.Route(ws.GET("/{id}/service_accounts/{sa_id}").To(h.DescribeServiceAccount).
		Doc("Service Account 详情").
		Notes("Service Account 详情。路径参数见 Path。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMcenterServiceAccountManage)).
		Param(restful.PathParameter("id", "Namespace Id")).
		Param(restful.PathParameter("sa_id", "SA Id")).
		Returns(200, "OK", serviceaccount.View{}))

	ws.Route(ws.PUT("/{id}/service_accounts/{sa_id}").To(h.UpdateServiceAccount).
		Doc("更新 / 启停 Service Account").
		Notes("更新 / 启停 Service Account。请求体字段见 Schema；成功返回资源对象。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMcenterServiceAccountManage)).
		Param(restful.PathParameter("id", "Namespace Id")).
		Param(restful.PathParameter("sa_id", "SA Id")).
		Reads(serviceaccount.UpdateRequest{}).
		Returns(200, "OK", serviceaccount.View{}))

	ws.Route(ws.DELETE("/{id}/service_accounts/{sa_id}").To(h.DeleteServiceAccount).
		Doc("删除 Service Account").
		Notes("删除 Service Account。请求体字段见 Schema；成功返回资源对象。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMcenterServiceAccountManage)).
		Param(restful.PathParameter("id", "Namespace Id")).
		Param(restful.PathParameter("sa_id", "SA Id")).
		Returns(200, "OK", serviceaccount.View{}))

	ws.Route(ws.GET("/{id}/service_accounts/{sa_id}/api_keys").To(h.QueryServiceAccountAPIKeys).
		Doc("列出 SA 的 API Key").
		Notes("列出 SA 的 API Key。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMcenterServiceAccountManage)).
		Param(restful.PathParameter("id", "Namespace Id")).
		Param(restful.PathParameter("sa_id", "SA Id")).
		Returns(200, "OK", nil))

	ws.Route(ws.GET("/{id}/service_accounts/{sa_id}/api_keys/scope_options").To(h.QueryServiceAccountAPIKeyScopeOptions).
		Doc("创建 API Key 可选 scopes（含说明与开放接口）").
		Notes("创建 API Key 可选 scopes（含说明与开放接口）。请求体字段见 Schema；成功返回资源对象。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMcenterServiceAccountManage)).
		Param(restful.PathParameter("id", "Namespace Id")).
		Param(restful.PathParameter("sa_id", "SA Id")).
		Returns(200, "OK", serviceaccount.APIKeyScopeOptions{}))

	ws.Route(ws.GET("/{id}/service_accounts/{sa_id}/api_keys/{key_id}/usage").To(h.DescribeServiceAccountAPIKeyUsage).
		Doc("SA API Key 用量统计").
		Notes("合并 Redis 热数据与 DB 冷数据：调用次数、最近 IP/路径、近 20 条摘要。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMcenterServiceAccountManage)).
		Param(restful.PathParameter("id", "Namespace Id")).
		Param(restful.PathParameter("sa_id", "SA Id")).
		Param(restful.PathParameter("key_id", "Credential Id")).
		Returns(200, "OK", nil))

	// MLE 子路径须注册在裸 {key_id} 之前。
	ws.Route(ws.GET("/{id}/service_accounts/{sa_id}/api_keys/{key_id}/encryption").To(h.GetServiceAccountAPIKeyEncryption).
		Doc("获取 API Key 应用层加密配置").
		Notes("返回挂在该 API Key 上的客户端公钥指纹与状态；私钥永不存服务端。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMcenterServiceAccountManage)).
		Param(restful.PathParameter("id", "Namespace Id")).
		Param(restful.PathParameter("sa_id", "SA Id")).
		Param(restful.PathParameter("key_id", "Credential Id")).
		Returns(200, "OK", serviceaccount.APIKeyEncryptionView{}))

	ws.Route(ws.PUT("/{id}/service_accounts/{sa_id}/api_keys/{key_id}/encryption").To(h.PutServiceAccountAPIKeyEncryption).
		Doc("注册/更新 API Key 应用层加密公钥").
		Notes("仅上传 RSA 公钥 JWK；须 ack_private_key_offline=true。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMcenterServiceAccountManage)).
		Param(restful.PathParameter("id", "Namespace Id")).
		Param(restful.PathParameter("sa_id", "SA Id")).
		Param(restful.PathParameter("key_id", "Credential Id")).
		Reads(serviceaccount.PutAPIKeyEncryptionRequest{}).
		Returns(200, "OK", serviceaccount.APIKeyEncryptionView{}))

	ws.Route(ws.DELETE("/{id}/service_accounts/{sa_id}/api_keys/{key_id}/encryption").To(h.DeleteServiceAccountAPIKeyEncryption).
		Doc("关闭 API Key 应用层加密").
		Notes("清除公钥；已发出的密文无法由服务端代解密。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMcenterServiceAccountManage)).
		Param(restful.PathParameter("id", "Namespace Id")).
		Param(restful.PathParameter("sa_id", "SA Id")).
		Param(restful.PathParameter("key_id", "Credential Id")).
		Returns(200, "OK", nil))

	ws.Route(ws.POST("/{id}/service_accounts/{sa_id}/api_keys/{key_id}/encryption:rotate").To(h.RotateServiceAccountAPIKeyEncryption).
		Doc("轮换 API Key 应用层加密公钥").
		Notes("提交新公钥，生成新 kid（version++）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMcenterServiceAccountManage)).
		Param(restful.PathParameter("id", "Namespace Id")).
		Param(restful.PathParameter("sa_id", "SA Id")).
		Param(restful.PathParameter("key_id", "Credential Id")).
		Reads(serviceaccount.PutAPIKeyEncryptionRequest{}).
		Returns(200, "OK", serviceaccount.APIKeyEncryptionView{}))

	ws.Route(ws.POST("/{id}/service_accounts/{sa_id}/api_keys/{key_id}/encryption:test").To(h.TestServiceAccountAPIKeyEncryption).
		Doc("联调：用当前公钥密封一段测试明文").
		Notes("返回 JWE 与 plaintext，便于客户端验解密。限短明文。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMcenterServiceAccountManage)).
		Param(restful.PathParameter("id", "Namespace Id")).
		Param(restful.PathParameter("sa_id", "SA Id")).
		Param(restful.PathParameter("key_id", "Credential Id")).
		Reads(serviceaccount.TestAPIKeyEncryptionRequest{}).
		Returns(200, "OK", serviceaccount.TestAPIKeyEncryptionResult{}))

	ws.Route(ws.GET("/{id}/service_accounts/{sa_id}/api_keys/{key_id}").To(h.DescribeServiceAccountAPIKey).
		Doc("SA API Key 详情").
		Notes("脱敏详情（含联动 Secret、最近使用时间）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMcenterServiceAccountManage)).
		Param(restful.PathParameter("id", "Namespace Id")).
		Param(restful.PathParameter("sa_id", "SA Id")).
		Param(restful.PathParameter("key_id", "Credential Id")).
		Returns(200, "OK", serviceaccount.APIKeyView{}))

	ws.Route(ws.PUT("/{id}/service_accounts/{sa_id}/api_keys/{key_id}").To(h.UpdateServiceAccountAPIKey).
		Doc("调整 SA API Key 能力（scopes）").
		Notes("调整已签发 API Key 的 scopes / 名称；明文与过期策略不变。scopes 须 ⊆ 服务账号角色能力。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMcenterServiceAccountManage)).
		Param(restful.PathParameter("id", "Namespace Id")).
		Param(restful.PathParameter("sa_id", "SA Id")).
		Param(restful.PathParameter("key_id", "Credential Id")).
		Reads(serviceaccount.UpdateAPIKeyRequest{}).
		Returns(200, "OK", serviceaccount.APIKeyView{}))

	ws.Route(ws.POST("/{id}/service_accounts/{sa_id}/api_keys").To(h.CreateServiceAccountAPIKey).
		Doc("为 SA 创建 API Key（scopes 必填）").
		Notes("为 SA 创建 API Key（scopes 必填）。可选 sync_to_secret+sync_ack 同步为 delivery 交付密钥；可选 sync_to_ops_secret+sync_ops_ack 同步为 ops 运维密钥（各自独立；须 flow.secret:manage，缺权整单 403）。明文仅一次回显。需鉴权并具备 service_account:manage。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMcenterServiceAccountManage)).
		Param(restful.PathParameter("id", "Namespace Id")).
		Param(restful.PathParameter("sa_id", "SA Id")).
		Reads(serviceaccount.CreateAPIKeyRequest{}).
		Returns(200, "OK", serviceaccount.APIKeyCreated{}))

	ws.Route(ws.DELETE("/{id}/service_accounts/{sa_id}/api_keys/{key_id}").To(h.RevokeServiceAccountAPIKey).
		Doc("吊销 SA API Key").
		Notes("吊销 SA API Key；若有联动交付密钥则置为 inactive（不删行）。需鉴权并具备对应权限（见 x-perm）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMcenterServiceAccountManage)).
		Param(restful.PathParameter("id", "Namespace Id")).
		Param(restful.PathParameter("sa_id", "SA Id")).
		Param(restful.PathParameter("key_id", "Credential Id")).
		Returns(200, "OK", nil))

	ws.Route(ws.POST("/{id}/service_accounts/{sa_id}/api_keys/{key_id}/rotate").To(h.RotateServiceAccountAPIKey).
		Doc("轮换 SA API Key").
		Notes("轮换 SA API Key：新明文仅一次回显；旧 Key 宽限 24 小时后失效。若已联动交付/运维密钥，将同步更新 Secret 当前版本（失败告警，Key 仍生效）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMcenterServiceAccountManage)).
		Param(restful.PathParameter("id", "Namespace Id")).
		Param(restful.PathParameter("sa_id", "SA Id")).
		Param(restful.PathParameter("key_id", "Credential Id")).
		Returns(200, "OK", serviceaccount.APIKeyCreated{}))

	ws.Route(ws.GET("/{id}/service_accounts/{sa_id}/workload_identities").To(h.QueryWorkloadIdentityBindings).
		Doc("Service Account 的 OIDC workload bindings").
		Notes("查询显式绑定到该 SA 的 OIDC subject；用于 workload_token 兑换 Runtime Token。需 service_account:manage。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMcenterServiceAccountManage)).
		Param(restful.PathParameter("id", "Namespace Id")).
		Param(restful.PathParameter("sa_id", "SA Id")).
		Writes(serviceaccount.WorkloadIdentityBindingSet{}).
		Returns(200, "OK", serviceaccount.WorkloadIdentityBindingSet{}))

	ws.Route(ws.POST("/{id}/service_accounts/{sa_id}/workload_identities").To(h.CreateWorkloadIdentityBinding).
		Doc("绑定 OIDC subject 到 SA").
		Notes("创建或更新 OIDC workload binding（subject fully qualified，如 system:serviceaccount:ns:sa）。需 service_account:manage；exchange 时才会验 JWT 并签发 runtime token。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMcenterServiceAccountManage)).
		Param(restful.PathParameter("id", "Namespace Id")).
		Param(restful.PathParameter("sa_id", "SA Id")).
		Reads(serviceaccount.CreateWorkloadIdentityBindingRequest{}).
		Writes(serviceaccount.WorkloadIdentityBinding{}).
		Returns(200, "OK", serviceaccount.WorkloadIdentityBinding{}))

	ws.Route(ws.DELETE("/{id}/service_accounts/{sa_id}/workload_identities/{binding_id}").To(h.DeleteWorkloadIdentityBinding).
		Doc("删除 OIDC workload binding").
		Notes("删除后该 OIDC subject 不能再兑换此 SA 的 Runtime Token。需 service_account:manage。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMcenterServiceAccountManage)).
		Param(restful.PathParameter("id", "Namespace Id")).
		Param(restful.PathParameter("sa_id", "SA Id")).
		Param(restful.PathParameter("binding_id", "Binding Id")).
		Returns(200, "OK", nil))

	ws.Route(ws.POST("/{id}/service_accounts/{sa_id}/workload_token").To(h.ExchangeServiceAccountWorkloadToken).
		Doc("用 OIDC 工作负载身份换取 SA Runtime Token").
		Notes("请求携带 Kubernetes ServiceAccount OIDC JWT，经 Vault JWT auth 验证并匹配显式 workload binding 后签发短时 Runtime Token；不注入长期 API Key。JWT 是唯一凭证，本接口不要求平台会话。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(false)).
		Param(restful.PathParameter("id", "Namespace Id")).
		Param(restful.PathParameter("sa_id", "SA Id")).
		Reads(serviceaccount.ExchangeWorkloadTokenRequest{}).
		Returns(200, "OK", serviceaccount.APIKeyCreated{}))

	ws.Route(ws.POST("/{id}/service_accounts/{sa_id}/runtime_token").To(h.IssueServiceAccountRuntimeToken).
		Doc("签发 SA Runtime Token").
		Notes("签发短时 Runtime Token（默认 30 分钟，最长 1 小时），用于流水线/插件临时调用开放 API，避免注入长期 API Key。scopes 必填。明文仅一次回显。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMcenterServiceAccountManage)).
		Param(restful.PathParameter("id", "Namespace Id")).
		Param(restful.PathParameter("sa_id", "SA Id")).
		Reads(serviceaccount.IssueRuntimeTokenRequest{}).
		Returns(200, "OK", serviceaccount.APIKeyCreated{}))
}

func (h *NamespaceRestfulApiHandler) parseSAID(r *restful.Request) (uint64, error) {
	id, err := strconv.ParseUint(strings.TrimSpace(r.PathParameter("sa_id")), 10, 64)
	if err != nil || id == 0 {
		return 0, exception.NewBadRequest("invalid service account id")
	}
	return id, nil
}

func (h *NamespaceRestfulApiHandler) loadNamespaceForServiceAccount(r *restful.Request) (*namespace.Namespace, error) {
	ns, err := h.loadNamespaceByPathID(r)
	if err != nil {
		return nil, err
	}
	if err := h.requireNamespaceServiceAccountManage(r, ns); err != nil {
		return nil, err
	}
	return ns, nil
}

func (h *NamespaceRestfulApiHandler) QueryServiceAccounts(r *restful.Request, w *restful.Response) {
	ns, err := h.loadNamespaceForServiceAccount(r)
	if err != nil {
		response.Failed(w, err)
		return
	}
	req := serviceaccount.NewQueryRequest()
	req.Namespace = ns.Code
	if pn := r.QueryParameter("page_number"); pn != "" {
		if v, e := strconv.ParseUint(pn, 10, 64); e == nil {
			req.PageNumber = v
		}
	}
	if ps := r.QueryParameter("page_size"); ps != "" {
		if v, e := strconv.ParseUint(ps, 10, 64); e == nil {
			req.PageSize = v
		}
	}
	if req.PageSize == 0 {
		req.PageSize = 50
	}
	set, err := h.saSvc.Query(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, set)
}

func (h *NamespaceRestfulApiHandler) CreateServiceAccount(r *restful.Request, w *restful.Response) {
	tk := token.GetTokenFromCtx(r.Request.Context())
	if tk == nil {
		response.Failed(w, exception.NewUnauthorized("请先登录"))
		return
	}
	ns, err := h.loadNamespaceForServiceAccount(r)
	if err != nil {
		response.Failed(w, err)
		return
	}
	req := &serviceaccount.CreateRequest{}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	req.Namespace = ns.Code
	req.CreateBy = tk.UserId
	ins, err := h.saSvc.Create(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *NamespaceRestfulApiHandler) DescribeServiceAccount(r *restful.Request, w *restful.Response) {
	ns, err := h.loadNamespaceForServiceAccount(r)
	if err != nil {
		response.Failed(w, err)
		return
	}
	saID, err := h.parseSAID(r)
	if err != nil {
		response.Failed(w, err)
		return
	}
	ins, err := h.saSvc.Describe(r.Request.Context(), &serviceaccount.DescribeRequest{
		Id: saID, Namespace: ns.Code,
	})
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *NamespaceRestfulApiHandler) UpdateServiceAccount(r *restful.Request, w *restful.Response) {
	ns, err := h.loadNamespaceForServiceAccount(r)
	if err != nil {
		response.Failed(w, err)
		return
	}
	saID, err := h.parseSAID(r)
	if err != nil {
		response.Failed(w, err)
		return
	}
	req := &serviceaccount.UpdateRequest{}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	req.Id = saID
	req.Namespace = ns.Code
	ins, err := h.saSvc.Update(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *NamespaceRestfulApiHandler) DeleteServiceAccount(r *restful.Request, w *restful.Response) {
	ns, err := h.loadNamespaceForServiceAccount(r)
	if err != nil {
		response.Failed(w, err)
		return
	}
	saID, err := h.parseSAID(r)
	if err != nil {
		response.Failed(w, err)
		return
	}
	ins, err := h.saSvc.Delete(r.Request.Context(), &serviceaccount.DeleteRequest{
		Id: saID, Namespace: ns.Code,
	})
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *NamespaceRestfulApiHandler) QueryServiceAccountAPIKeys(r *restful.Request, w *restful.Response) {
	ns, err := h.loadNamespaceForServiceAccount(r)
	if err != nil {
		response.Failed(w, err)
		return
	}
	saID, err := h.parseSAID(r)
	if err != nil {
		response.Failed(w, err)
		return
	}
	req := &serviceaccount.QueryAPIKeyRequest{
		PageRequest:      request.NewDefaultPageRequest(),
		ServiceAccountId: saID,
		Namespace:        ns.Code,
	}
	req.PageSize = 100
	set, err := h.saSvc.QueryAPIKeys(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, set)
}

func (h *NamespaceRestfulApiHandler) DescribeServiceAccountAPIKey(r *restful.Request, w *restful.Response) {
	ns, err := h.loadNamespaceForServiceAccount(r)
	if err != nil {
		response.Failed(w, err)
		return
	}
	saID, err := h.parseSAID(r)
	if err != nil {
		response.Failed(w, err)
		return
	}
	keyID, err := strconv.ParseUint(strings.TrimSpace(r.PathParameter("key_id")), 10, 64)
	if err != nil || keyID == 0 {
		response.Failed(w, exception.NewBadRequest("invalid key id"))
		return
	}
	ins, err := h.saSvc.DescribeAPIKey(r.Request.Context(), &serviceaccount.DescribeAPIKeyRequest{
		ServiceAccountId: saID,
		CredentialId:     keyID,
		Namespace:        ns.Code,
	})
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *NamespaceRestfulApiHandler) DescribeServiceAccountAPIKeyUsage(r *restful.Request, w *restful.Response) {
	ns, err := h.loadNamespaceForServiceAccount(r)
	if err != nil {
		response.Failed(w, err)
		return
	}
	saID, err := h.parseSAID(r)
	if err != nil {
		response.Failed(w, err)
		return
	}
	keyID, err := strconv.ParseUint(strings.TrimSpace(r.PathParameter("key_id")), 10, 64)
	if err != nil || keyID == 0 {
		response.Failed(w, exception.NewBadRequest("invalid key id"))
		return
	}
	ins, err := h.saSvc.GetAPIKeyUsage(r.Request.Context(), &serviceaccount.DescribeAPIKeyRequest{
		ServiceAccountId: saID,
		CredentialId:     keyID,
		Namespace:        ns.Code,
	})
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *NamespaceRestfulApiHandler) QueryServiceAccountAPIKeyScopeOptions(r *restful.Request, w *restful.Response) {
	ns, err := h.loadNamespaceForServiceAccount(r)
	if err != nil {
		response.Failed(w, err)
		return
	}
	saID, err := h.parseSAID(r)
	if err != nil {
		response.Failed(w, err)
		return
	}
	sa, err := h.saSvc.Describe(r.Request.Context(), &serviceaccount.DescribeRequest{
		Id:        saID,
		Namespace: ns.Code,
	})
	if err != nil {
		response.Failed(w, err)
		return
	}

	fakeTk := &token.Token{
		UserId:        sa.Id,
		UserName:      sa.UserName,
		NamespaceName: ns.Code,
	}
	eff, err := authz.ResolveEffectiveAuthz(r.Request.Context(), fakeTk, ns.Code)
	if err != nil {
		response.Failed(w, err)
		return
	}

	epSet, err := endpoint.GetService().QueryEndpoint(r.Request.Context(), endpoint.NewQueryEndpointRequest())
	if err != nil {
		response.Failed(w, err)
		return
	}
	openByPerm := map[string][]*serviceaccount.APIKeyOpenEndpoint{}
	apiDocUI, apiDocJSON, apiDocOpenAPI, apiDocTryIt := apiDocPaths()
	tagByRoute := openAPITagByRoute()
	for _, ep := range epSet.Items {
		if ep == nil || !ep.OpenToAPIKey || strings.TrimSpace(ep.Perm) == "" {
			continue
		}
		code := strings.TrimSpace(ep.Perm)
		item := &serviceaccount.APIKeyOpenEndpoint{
			Method:       ep.Method,
			Path:         ep.Path,
			Description:  ep.Description,
			Resource:     ep.Resource,
			FunctionName: ep.FunctionName,
			Tag:          lookupOpenAPITag(tagByRoute, ep.Method, ep.Path),
		}
		if apiDocUI != "" {
			item.DocURL = apidoc.ScalarDeepLink(apiDocUI, item.Tag, ep.FunctionName)
			if item.DocURL == "" {
				item.DocURL = apiDocUI
			}
		}
		openByPerm[code] = append(openByPerm[code], item)
	}

	codes := make([]string, 0)
	hasAll := false
	for _, c := range eff.Permissions {
		c = strings.TrimSpace(c)
		if c == "" {
			continue
		}
		if c == permission.PermAll || c == "*" {
			hasAll = true
			continue
		}
		if strings.HasPrefix(c, "ui.") {
			continue
		}
		codes = append(codes, c)
	}
	if hasAll {
		for code := range openByPerm {
			codes = append(codes, code)
		}
	}
	codes = uniqueSortedStrings(codes)

	permByCode := map[string]*permission.Permission{}
	if len(codes) > 0 {
		q := permission.NewQueryPermissionRequest()
		q.PageSize = uint64(len(codes) + 10)
		q.AddCode(codes...)
		set, qerr := permission.GetService().QueryPermission(r.Request.Context(), q)
		if qerr == nil {
			for _, p := range set.Items {
				if p != nil {
					permByCode[p.Code] = p
				}
			}
		}
	}

	domainLabel := map[string]string{}
	for _, o := range permission.DefaultPermissionCatalog().Domains {
		if o != nil {
			domainLabel[o.Value] = o.Label
		}
	}

	items := make([]*serviceaccount.APIKeyScopeOption, 0, len(codes))
	for _, code := range codes {
		opens := openByPerm[code]
		opt := &serviceaccount.APIKeyScopeOption{
			Code:              code,
			DisplayName:       code,
			Domain:            strings.Split(code, ".")[0],
			HasOpenAPI:        len(opens) > 0,
			OpenEndpointCount: len(opens),
			OpenEndpoints:     trimOpenEndpoints(opens, 12),
		}
		if p := permByCode[code]; p != nil {
			opt.DisplayName = p.DisplayName
			opt.Description = p.Description
			opt.Domain = p.Domain
			opt.Action = p.Action
			opt.AccessMode = p.AccessMode
			opt.Sensitive = p.Sensitive
		}
		if opt.Description == "" {
			if opt.HasOpenAPI {
				opt.Description = "勾选后可调用下方列出的开放接口（须同时满足路由 open_to_api_key）。"
			} else {
				opt.Description = "该能力当前没有对 API Key 开放的接口；勾选后暂无法通过 Key 调用对应 HTTP API。"
			}
		}
		if lab, ok := domainLabel[opt.Domain]; ok {
			opt.DomainLabel = lab
		} else {
			opt.DomainLabel = opt.Domain
		}
		items = append(items, opt)
	}

	hostBase := requestPublicBase(r)
	appName := strings.TrimSpace(application.Get().AppName)
	if appName == "" {
		appName = "devops-server"
	}
	usageCurl := fmt.Sprintf(
		"curl -sS -H 'Authorization: Bearer <api_key>' \\\n  '%s/api/%s/v1/pipeline?page_size=20'",
		hostBase,
		appName,
	)
	for _, it := range items {
		if it == nil || !it.HasOpenAPI || len(it.OpenEndpoints) == 0 {
			continue
		}
		ep := it.OpenEndpoints[0]
		if strings.EqualFold(ep.Method, "GET") && ep.Path != "" {
			usageCurl = fmt.Sprintf(
				"curl -sS -H 'Authorization: Bearer <api_key>' \\\n  '%s%s'",
				hostBase,
				ep.Path,
			)
			break
		}
	}

	out := &serviceaccount.APIKeyScopeOptions{
		ServiceAccount: sa,
		Namespace:      ns.Code,
		Items:          items,
		Presets:        buildAPIKeyPresets(items),
		Usage: &serviceaccount.APIKeyUsageGuide{
			AuthHeader: "Authorization: Bearer <api_key>",
			Notes: []string{
				"API Key 仅绑定本服务账号，权限 = 勾选 scopes（须 ⊆ 账号角色能力）。",
				"只能调用标注 open_to_api_key 的开放接口；会话/PAT 可走的管理接口默认不可用。",
				"明文密钥仅创建时返回一次，请写入 CI Secret 后立即撤销浏览器中的副本。",
				"建议设置过期时间并定期轮换；永不过期需主动吊销。",
				"空间上下文取服务账号主空间（" + ns.Code + "），调用业务接口时无需额外切空间。",
				"完整请求/响应模型见右侧「API Doc」；点击开放接口可跳到对应文档锚点。",
			},
			CurlExample:   usageCurl,
			ApiDocUI:      apiDocUI,
			ApiDocJSON:    apiDocJSON,
			ApiDocOpenAPI: apiDocOpenAPI,
			ApiDocTryIt:   apiDocTryIt,
		},
	}
	response.Success(w, out)
}

func uniqueSortedStrings(in []string) []string {
	seen := map[string]struct{}{}
	out := make([]string, 0, len(in))
	for _, s := range in {
		if _, ok := seen[s]; ok {
			continue
		}
		seen[s] = struct{}{}
		out = append(out, s)
	}
	sort.Strings(out)
	return out
}

func apiDocPaths() (ui, swaggerJSON, openapiJSON, tryIt string) {
	app := "devops-server"
	if n := strings.TrimSpace(application.Get().AppName); n != "" {
		app = n
	}
	base := fmt.Sprintf("/api/%s/v1/apidoc", app)
	return base + "/ui.html", base + "/swagger.json", base + "/openapi.json", base + "/swagger.html"
}

// openAPITagByRoute 从已注册 restful 路由收集 METHOD+path → 首个 OpenAPI tag。
func openAPITagByRoute() map[string]string {
	out := map[string]string{}
	for _, ws := range restful.RegisteredWebServices() {
		if ws == nil {
			continue
		}
		root := strings.TrimRight(ws.RootPath(), "/")
		for _, route := range ws.Routes() {
			tags := routeOpenAPITags(route.Metadata)
			if len(tags) == 0 {
				continue
			}
			full := route.Path
			if root != "" && !strings.HasPrefix(full, root) {
				full = root + "/" + strings.TrimLeft(route.Path, "/")
			}
			key := routeTagKey(route.Method, full)
			if _, ok := out[key]; !ok {
				out[key] = tags[0]
			}
			// 同时索引裸 path，兼容 endpoint 表存储差异
			alt := routeTagKey(route.Method, route.Path)
			if _, ok := out[alt]; !ok {
				out[alt] = tags[0]
			}
		}
	}
	return out
}

func routeOpenAPITags(meta map[string]interface{}) []string {
	if meta == nil {
		return nil
	}
	raw, ok := meta[restfulspec.KeyOpenAPITags]
	if !ok || raw == nil {
		return nil
	}
	switch v := raw.(type) {
	case []string:
		return v
	case []any:
		out := make([]string, 0, len(v))
		for _, it := range v {
			if s, ok := it.(string); ok && strings.TrimSpace(s) != "" {
				out = append(out, s)
			}
		}
		return out
	default:
		return nil
	}
}

func routeTagKey(method, path string) string {
	return strings.ToUpper(strings.TrimSpace(method)) + "\t" + strings.TrimSpace(path)
}

func lookupOpenAPITag(index map[string]string, method, path string) string {
	if len(index) == 0 {
		return ""
	}
	if t := index[routeTagKey(method, path)]; t != "" {
		return t
	}
	// 容错：去重多余斜杠
	clean := strings.TrimRight(path, "/")
	if t := index[routeTagKey(method, clean)]; t != "" {
		return t
	}
	return ""
}

// requestPublicBase 用于 curl 示例：优先请求 Host，便于本地直连调试。
func requestPublicBase(r *restful.Request) string {
	if r == nil || r.Request == nil {
		return "http://127.0.0.1:8080"
	}
	req := r.Request
	scheme := "http"
	if req.TLS != nil {
		scheme = "https"
	}
	if proto := strings.TrimSpace(req.Header.Get("X-Forwarded-Proto")); proto != "" {
		scheme = proto
	}
	host := strings.TrimSpace(req.Host)
	if host == "" {
		host = "127.0.0.1:8080"
	}
	return scheme + "://" + host
}

func trimOpenEndpoints(in []*serviceaccount.APIKeyOpenEndpoint, limit int) []*serviceaccount.APIKeyOpenEndpoint {
	if len(in) <= limit {
		return in
	}
	return in[:limit]
}

func buildAPIKeyPresets(items []*serviceaccount.APIKeyScopeOption) []*serviceaccount.APIKeyScopePreset {
	codesOf := func(match func(*serviceaccount.APIKeyScopeOption) bool) []string {
		out := make([]string, 0)
		for _, it := range items {
			if it != nil && match(it) {
				out = append(out, it.Code)
			}
		}
		return out
	}
	presets := []*serviceaccount.APIKeyScopePreset{}
	if scopes := codesOf(func(it *serviceaccount.APIKeyScopeOption) bool {
		return it.Domain == "flow" && (it.Action == "read" || it.AccessMode == permission.ACCESS_READ)
	}); len(scopes) > 0 {
		presets = append(presets, &serviceaccount.APIKeyScopePreset{
			Key:         "flow_read",
			Label:       "研发只读",
			Description: "流水线/应用/制品/任务等 flow 只读能力，适合查询构建与制品。",
			Scopes:      scopes,
		})
	}
	if scopes := codesOf(func(it *serviceaccount.APIKeyScopeOption) bool {
		return it.Domain == "mdeploy" && (it.Action == "read" || it.AccessMode == permission.ACCESS_READ)
	}); len(scopes) > 0 {
		presets = append(presets, &serviceaccount.APIKeyScopePreset{
			Key:         "mdeploy_read",
			Label:       "部署只读",
			Description: "发布/部署单元/服务发现只读，适合同步发布状态。",
			Scopes:      scopes,
		})
	}
	if scopes := codesOf(func(it *serviceaccount.APIKeyScopeOption) bool {
		return it.HasOpenAPI && (it.Action == "read" || it.AccessMode == permission.ACCESS_READ)
	}); len(scopes) > 0 {
		presets = append(presets, &serviceaccount.APIKeyScopePreset{
			Key:         "all_open_read",
			Label:       "全部开放只读",
			Description: "所有「有开放接口」的只读 scope，最小权限起步推荐。",
			Scopes:      scopes,
		})
	}
	if scopes := codesOf(func(it *serviceaccount.APIKeyScopeOption) bool { return it.HasOpenAPI }); len(scopes) > 0 {
		presets = append(presets, &serviceaccount.APIKeyScopePreset{
			Key:         "all_open",
			Label:       "全部开放接口",
			Description: "勾选当前账号下所有可调用开放 HTTP 接口的能力（含写操作，请谨慎）。",
			Scopes:      scopes,
		})
	}
	return presets
}

func (h *NamespaceRestfulApiHandler) CreateServiceAccountAPIKey(r *restful.Request, w *restful.Response) {
	tk := token.GetTokenFromCtx(r.Request.Context())
	if tk == nil {
		response.Failed(w, exception.NewUnauthorized("请先登录"))
		return
	}
	ns, err := h.loadNamespaceForServiceAccount(r)
	if err != nil {
		response.Failed(w, err)
		return
	}
	saID, err := h.parseSAID(r)
	if err != nil {
		response.Failed(w, err)
		return
	}
	req := &serviceaccount.CreateAPIKeyRequest{}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	req.ServiceAccountId = saID
	req.Namespace = ns.Code
	req.OperatorId = tk.UserId
	if req.SyncToSecret || req.SyncToOpsSecret {
		if req.SyncToSecret && !req.SyncAck {
			response.Failed(w, exception.NewBadRequest("同步为交付密钥须勾选风险确认（sync_ack）"))
			return
		}
		if req.SyncToOpsSecret && !req.SyncOpsAck {
			response.Failed(w, exception.NewBadRequest("同步为运维密钥须勾选风险确认（sync_ops_ack）"))
			return
		}
		eff, err := authz.ResolveEffectiveAuthzCached(r.Request.Context(), tk, ns.Code)
		if err != nil {
			response.Failed(w, err)
			return
		}
		if eff == nil || (!eff.IsAdmin && !authz.HasPermission(eff.Permissions, permission.PermFlowSecretManage)) {
			response.Failed(w, exception.NewPermissionDeny("同步为密钥需要 %s", permission.PermFlowSecretManage))
			return
		}
	}
	sa, err := h.saSvc.Describe(r.Request.Context(), &serviceaccount.DescribeRequest{
		Id:        saID,
		Namespace: ns.Code,
	})
	if err != nil {
		response.Failed(w, err)
		return
	}
	if err := authz.ValidateScopesSubset(r.Request.Context(), sa.Id, sa.UserName, ns.Code, req.Scopes); err != nil {
		response.Failed(w, err)
		return
	}
	ins, err := h.saSvc.CreateAPIKey(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *NamespaceRestfulApiHandler) UpdateServiceAccountAPIKey(r *restful.Request, w *restful.Response) {
	tk := token.GetTokenFromCtx(r.Request.Context())
	if tk == nil {
		response.Failed(w, exception.NewUnauthorized("请先登录"))
		return
	}
	ns, err := h.loadNamespaceForServiceAccount(r)
	if err != nil {
		response.Failed(w, err)
		return
	}
	saID, err := h.parseSAID(r)
	if err != nil {
		response.Failed(w, err)
		return
	}
	keyID, err := strconv.ParseUint(strings.TrimSpace(r.PathParameter("key_id")), 10, 64)
	if err != nil || keyID == 0 {
		response.Failed(w, exception.NewBadRequest("invalid key_id"))
		return
	}
	req := &serviceaccount.UpdateAPIKeyRequest{}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	req.ServiceAccountId = saID
	req.CredentialId = keyID
	req.Namespace = ns.Code
	req.OperatorId = tk.UserId
	sa, err := h.saSvc.Describe(r.Request.Context(), &serviceaccount.DescribeRequest{
		Id:        saID,
		Namespace: ns.Code,
	})
	if err != nil {
		response.Failed(w, err)
		return
	}
	if err := authz.ValidateScopesSubset(r.Request.Context(), sa.Id, sa.UserName, ns.Code, req.Scopes); err != nil {
		response.Failed(w, err)
		return
	}
	view, err := h.saSvc.UpdateAPIKey(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, view)
}

func (h *NamespaceRestfulApiHandler) RevokeServiceAccountAPIKey(r *restful.Request, w *restful.Response) {
	ns, err := h.loadNamespaceForServiceAccount(r)
	if err != nil {
		response.Failed(w, err)
		return
	}
	saID, err := h.parseSAID(r)
	if err != nil {
		response.Failed(w, err)
		return
	}
	keyID, err := strconv.ParseUint(strings.TrimSpace(r.PathParameter("key_id")), 10, 64)
	if err != nil || keyID == 0 {
		response.Failed(w, exception.NewBadRequest("invalid key id"))
		return
	}
	if err := h.saSvc.RevokeAPIKey(r.Request.Context(), &serviceaccount.RevokeAPIKeyRequest{
		ServiceAccountId: saID,
		CredentialId:     keyID,
		Namespace:        ns.Code,
		OperatorId:       operatorUserID(r),
	}); err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, map[string]any{"ok": true})
}

func (h *NamespaceRestfulApiHandler) RotateServiceAccountAPIKey(r *restful.Request, w *restful.Response) {
	ns, err := h.loadNamespaceForServiceAccount(r)
	if err != nil {
		response.Failed(w, err)
		return
	}
	saID, err := h.parseSAID(r)
	if err != nil {
		response.Failed(w, err)
		return
	}
	keyID, err := strconv.ParseUint(strings.TrimSpace(r.PathParameter("key_id")), 10, 64)
	if err != nil || keyID == 0 {
		response.Failed(w, exception.NewBadRequest("invalid key id"))
		return
	}
	ins, err := h.saSvc.RotateAPIKey(r.Request.Context(), &serviceaccount.RotateAPIKeyRequest{
		ServiceAccountId: saID,
		CredentialId:     keyID,
		Namespace:        ns.Code,
		OperatorId:       operatorUserID(r),
	})
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *NamespaceRestfulApiHandler) IssueServiceAccountRuntimeToken(r *restful.Request, w *restful.Response) {
	ns, err := h.loadNamespaceForServiceAccount(r)
	if err != nil {
		response.Failed(w, err)
		return
	}
	saID, err := h.parseSAID(r)
	if err != nil {
		response.Failed(w, err)
		return
	}
	req := &serviceaccount.IssueRuntimeTokenRequest{}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, exception.NewBadRequest("invalid body: %s", err))
		return
	}
	req.ServiceAccountId = saID
	req.Namespace = ns.Code
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.OperatorId = tk.UserId
	}
	sa, err := h.saSvc.Describe(r.Request.Context(), &serviceaccount.DescribeRequest{
		Id:        saID,
		Namespace: ns.Code,
	})
	if err != nil {
		response.Failed(w, err)
		return
	}
	if err := authz.ValidateScopesSubset(r.Request.Context(), sa.Id, sa.UserName, ns.Code, req.Scopes); err != nil {
		response.Failed(w, err)
		return
	}
	ins, err := h.saSvc.IssueRuntimeToken(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *NamespaceRestfulApiHandler) GetServiceAccountEncryptionCatalog(r *restful.Request, w *restful.Response) {
	if _, err := h.loadNamespaceForServiceAccount(r); err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, encryption.DefaultCatalog())
}

func (h *NamespaceRestfulApiHandler) GetServiceAccountAPIKeyEncryption(r *restful.Request, w *restful.Response) {
	ns, saID, keyID, err := h.parseSAKeyPath(r)
	if err != nil {
		response.Failed(w, err)
		return
	}
	ins, err := h.saSvc.GetAPIKeyEncryption(r.Request.Context(), &serviceaccount.DescribeAPIKeyRequest{
		ServiceAccountId: saID,
		CredentialId:     keyID,
		Namespace:        ns.Code,
	})
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *NamespaceRestfulApiHandler) PutServiceAccountAPIKeyEncryption(r *restful.Request, w *restful.Response) {
	ns, saID, keyID, err := h.parseSAKeyPath(r)
	if err != nil {
		response.Failed(w, err)
		return
	}
	req := &serviceaccount.PutAPIKeyEncryptionRequest{}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	req.ServiceAccountId = saID
	req.CredentialId = keyID
	req.Namespace = ns.Code
	req.OperatorId = operatorUserID(r)
	ins, err := h.saSvc.PutAPIKeyEncryption(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *NamespaceRestfulApiHandler) RotateServiceAccountAPIKeyEncryption(r *restful.Request, w *restful.Response) {
	ns, saID, keyID, err := h.parseSAKeyPath(r)
	if err != nil {
		response.Failed(w, err)
		return
	}
	req := &serviceaccount.PutAPIKeyEncryptionRequest{}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	req.ServiceAccountId = saID
	req.CredentialId = keyID
	req.Namespace = ns.Code
	req.OperatorId = operatorUserID(r)
	ins, err := h.saSvc.RotateAPIKeyEncryption(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *NamespaceRestfulApiHandler) DeleteServiceAccountAPIKeyEncryption(r *restful.Request, w *restful.Response) {
	ns, saID, keyID, err := h.parseSAKeyPath(r)
	if err != nil {
		response.Failed(w, err)
		return
	}
	if err := h.saSvc.DeleteAPIKeyEncryption(r.Request.Context(), &serviceaccount.DescribeAPIKeyRequest{
		ServiceAccountId: saID,
		CredentialId:     keyID,
		Namespace:        ns.Code,
	}); err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, map[string]any{"ok": true})
}

func (h *NamespaceRestfulApiHandler) TestServiceAccountAPIKeyEncryption(r *restful.Request, w *restful.Response) {
	ns, saID, keyID, err := h.parseSAKeyPath(r)
	if err != nil {
		response.Failed(w, err)
		return
	}
	req := &serviceaccount.TestAPIKeyEncryptionRequest{}
	_ = r.ReadEntity(req)
	if req == nil {
		req = &serviceaccount.TestAPIKeyEncryptionRequest{}
	}
	req.ServiceAccountId = saID
	req.CredentialId = keyID
	req.Namespace = ns.Code
	ins, err := h.saSvc.TestAPIKeyEncryption(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *NamespaceRestfulApiHandler) parseSAKeyPath(r *restful.Request) (*namespace.Namespace, uint64, uint64, error) {
	ns, err := h.loadNamespaceForServiceAccount(r)
	if err != nil {
		return nil, 0, 0, err
	}
	saID, err := h.parseSAID(r)
	if err != nil {
		return nil, 0, 0, err
	}
	keyID, err := strconv.ParseUint(strings.TrimSpace(r.PathParameter("key_id")), 10, 64)
	if err != nil || keyID == 0 {
		return nil, 0, 0, exception.NewBadRequest("invalid key id")
	}
	return ns, saID, keyID, nil
}

func operatorUserID(r *restful.Request) uint64 {
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		return tk.UserId
	}
	return 0
}

func (h *NamespaceRestfulApiHandler) ExchangeServiceAccountWorkloadToken(r *restful.Request, w *restful.Response) {
	// JWT in body is the only credential on this route (Auth(false)); no operator token required.
	ns, err := h.loadNamespaceByPathID(r)
	if err != nil {
		response.Failed(w, err)
		return
	}
	saID, err := h.parseSAID(r)
	if err != nil {
		response.Failed(w, err)
		return
	}
	req := &serviceaccount.ExchangeWorkloadTokenRequest{}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, exception.NewBadRequest("invalid body: %s", err))
		return
	}
	req.Namespace = ns.Code
	req.ServiceAccountId = saID
	out, err := h.saSvc.ExchangeWorkloadToken(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}
