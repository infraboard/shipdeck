package api

import (
	"github.com/infraboard/shipdeck/server/flow/secret"
	"github.com/infraboard/shipdeck/server/mcenter/permission"
	"github.com/infraboard/shipdeck/server/mcenter/token/encryption"
	"github.com/infraboard/shipdeck/server/mcenter/token/middleware"

	restfulspec "github.com/emicklei/go-restful-openapi/v2"
	"github.com/emicklei/go-restful/v3"
	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/ioc/config/gorestful"
)

func init() {
	ioc.Api().Registry(&SecretRestfulApiHandler{})
}

type SecretRestfulApiHandler struct {
	ioc.ObjectImpl

	svc secret.Service
}

func (h *SecretRestfulApiHandler) Name() string {
	return "secret"
}

func (h *SecretRestfulApiHandler) Init() error {
	h.svc = secret.GetService()

	tags := []string{"密钥管理"}
	ws := gorestful.ObjectRouter(h)

	ws.Route(ws.GET("").To(h.QuerySecret).
		Doc("密钥列表查询").
		Notes("密钥列表查询。支持分页与筛选（见 Query 参数）。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowSecretManage)).
		Param(restful.QueryParameter("page_size", "页大小").DataType("integer")).
		Param(restful.QueryParameter("page_number", "页码").DataType("integer")).
		Param(restful.QueryParameter("keywords", "关键词").DataType("string")).
		Param(restful.QueryParameter("namespace", "空间编码；传 system 可查询系统空间 Secret").DataType("string")).
		Param(restful.QueryParameter("label_kind", "用途类型，如 cloud_account / kubeconfig").DataType("string")).
		Param(restful.QueryParameter("security_level", "安全等级 l1~l4").DataType("string")).
		Param(restful.QueryParameter("domain", "产品域 delivery|ops").DataType("string")).
		Param(restful.QueryParameter("expiry_state", "到期状态 none|ok|remind|overdue").DataType("string")).
		Param(restful.QueryParameter("last_rotation_status", "最近轮转状态 succeeded|failed|incomplete").DataType("string")).
		Writes(SecretSet{}).
		Returns(200, "OK", SecretSet{}))

	ws.Route(ws.GET("/platform_encryption").To(h.GetPlatformEncryption).
		Doc("平台请求加密加密公钥（MLE）").
		Notes("返回服务端平台公钥 JWK。机器客户端创建/更新 Secret 时可用其对 secret_value 做 JWE 密封后以 secret_value_sealed 提交。与 API Key 响应加密公钥正交。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.OpenAPI(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowSecretManage)).
		Writes(encryption.PlatformEncView{}).
		Returns(200, "OK", encryption.PlatformEncView{}))

	ws.Route(ws.POST("").To(h.CreateSecret).
		Doc("创建密钥").
		Notes("创建密钥。OpenAPI 可用；可传 secret_value 明文，或 secret_value_sealed（用 GET /secret/platform_encryption 公钥密封）。二者勿同时传。需 flow.secret:manage。平台 CI 约定名请用 POST /secret/provision_platform_ci。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.OpenAPI(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowSecretManage)).
		Reads(secret.CreateSecretSpec{}).
		Writes(secret.Secret{}).
		Returns(200, "OK", secret.Secret{}))

	ws.Route(ws.POST("/provision_platform_ci").To(h.ProvisionPlatformCI).
		Doc("开通平台 CI 托管引用").
		Notes("业务空间幂等创建 devops_api_token / registry 托管 reference（本地无密文）。需 flow.secret:provision_platform_ci。系统空间禁止调用。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowSecretProvisionPlatformCI)).
		Reads(secret.ProvisionPlatformCIRequest{}).
		Writes(secret.ProvisionPlatformCIResult{}).
		Returns(200, "OK", secret.ProvisionPlatformCIResult{}))

	ws.Route(ws.GET("/platform_ci_status").To(h.DescribePlatformCIStatus).
		Doc("平台 CI 凭据开通状态").
		Notes("查询约定名 devops_api_token / registry 是否已开通可解析引用。需 flow.secret:provision_platform_ci（与开通同权，便于 Run 引导）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowSecretProvisionPlatformCI)).
		Param(restful.QueryParameter("domain", "产品域 delivery|ops").DataType("string")).
		Writes(secret.PlatformCIStatus{}).
		Returns(200, "OK", secret.PlatformCIStatus{}))

	ws.Route(ws.PUT("").To(h.UpdateSecret).
		Doc("更新密钥").
		Notes("更新密钥。OpenAPI 可用；可传 secret_value 或 secret_value_sealed（平台公钥密封）。需 flow.secret:manage。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.OpenAPI(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowSecretManage)).
		Reads(secret.UpdateSecretRequest{}).
		Writes(secret.Secret{}).
		Returns(200, "OK", secret.Secret{}))

	ws.Route(ws.DELETE("").To(h.DeleteSecret).
		Doc("删除密钥").
		Notes("删除密钥。请求体字段见 Schema；成功返回资源对象。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowSecretManage)).
		Reads(secret.DeleteSecretRequest{}).
		Writes(secret.Secret{}).
		Returns(200, "OK", secret.Secret{}).
		Returns(404, "Not Found", nil))

	// 固定子路径须注册在 /{id} 之前，避免被路径参数吞掉。
	ws.Route(ws.GET("/{id}/versions").To(h.ListVersions).
		Doc("密钥版本列表").
		Notes("密钥版本列表。支持分页与筛选（见 Query 参数）。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowSecretManage)).
		Param(restful.PathParameter("id", "Secret Id")).
		Param(restful.QueryParameter("page_size", "页大小").DataType("integer")).
		Param(restful.QueryParameter("page_number", "页码").DataType("integer")).
		Writes(SecretVersionSet{}).
		Returns(200, "OK", SecretVersionSet{}))

	ws.Route(ws.GET("/{id}/usage").To(h.DescribeSecretUsage).
		Doc("密钥引用与授权态势").
		Notes("返回产品域、归属 SA、访问白名单摘要，供凭证中心与选择器提示授权缺口。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowSecretManage)).
		Param(restful.PathParameter("id", "Secret Id")).
		Writes(secret.SecretUsageView{}).
		Returns(200, "OK", secret.SecretUsageView{}))

	ws.Route(ws.POST("/{id}/migrate-domain").To(h.MigrateSecretDomain).
		Doc("迁移密钥产品域").
		Notes("显式纠错 domain（delivery↔ops）。UpdateSecret 故意忽略 domain；须 confirm=true。取密硬边界随之切换。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowSecretManage)).
		Param(restful.PathParameter("id", "Secret Id")).
		Reads(secret.MigrateSecretDomainRequest{}).
		Writes(secret.Secret{}).
		Returns(200, "OK", secret.Secret{}))

	ws.Route(ws.POST("/{id}/migrate-storage").To(h.MigrateStorage).
		Doc("迁移密钥存储引擎").
		Notes("显式迁仓 application↔vault。须 confirm=true；可选 destroy_source 销毁源引擎数据。见 STORAGE_BACKEND_DESIGN §10。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowSecretManage)).
		Param(restful.PathParameter("id", "Secret Id")).
		Reads(secret.MigrateStorageRequest{}).
		Writes(secret.Secret{}).
		Returns(200, "OK", secret.Secret{}))

	ws.Route(ws.GET("/{id}/versions/{version}").To(h.GetVersion).
		Doc("密钥版本详情（元数据，无密文）").
		Notes("密钥版本详情（元数据，无密文）。路径参数见 Path。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowSecretManage)).
		Param(restful.PathParameter("id", "Secret Id")).
		Param(restful.PathParameter("version", "版本号").DataType("integer")).
		Writes(secret.SecretVersionView{}).
		Returns(200, "OK", secret.SecretVersionView{}).
		Returns(404, "Not Found", nil))

	ws.Route(ws.POST("/{id}/versions/rollback").To(h.RollbackVersion).
		Doc("回滚密钥到历史版本（生成新版本）").
		Notes("回滚密钥到历史版本（生成新版本）。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowSecretManage)).
		Param(restful.PathParameter("id", "Secret Id")).
		Reads(secret.RollbackVersionRequest{}).
		Writes(secret.Secret{}).
		Returns(200, "OK", secret.Secret{}))

	// 轮转 Token API：无登录态，靠 X-Rotation-Token（须在 /{id} 之前注册固定路径）
	ws.Route(ws.GET("/rotate/context").To(h.GetRotationContext).
		Doc("轮转上下文（元数据，无明文）").
		Notes("轮转上下文（元数据，无明文）。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(false)).
		Writes(secret.RotationContext{}).
		Returns(200, "OK", secret.RotationContext{}))

	ws.Route(ws.POST("/rotate").To(h.RotateWithToken).
		Doc("凭轮转 Token 回写新密钥值").
		Notes("凭轮转 Token 回写新密钥值。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(false)).
		Reads(secret.RotateWithTokenRequest{}).
		Writes(secret.RotateWithTokenResult{}).
		Returns(200, "OK", secret.RotateWithTokenResult{}))

	ws.Route(ws.POST("/{id}/rotate/trigger").To(h.TriggerRotationNow).
		Doc("立即触发一轮自动轮转").
		Notes("立即触发一轮自动轮转。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowSecretManage)).
		Param(restful.PathParameter("id", "Secret Id")).
		Writes(secret.TriggerRotationNowResult{}).
		Returns(200, "OK", secret.TriggerRotationNowResult{}))

	ws.Route(ws.PUT("/{id}/rotation").To(h.UpdateRotationPolicy).
		Doc("更新 Secret 轮转绑定配置（与基础信息编辑分离）").
		Notes("更新 Secret 轮转绑定配置（与基础信息编辑分离）。请求体字段见 Schema；成功返回资源对象。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowSecretManage)).
		Param(restful.PathParameter("id", "Secret Id")).
		Reads(secret.UpdateRotationPolicyRequest{}).
		Writes(secret.Secret{}).
		Returns(200, "OK", secret.Secret{}))

	ws.Route(ws.PUT("/{id}/access").To(h.UpdateAccessPolicy).
		Doc("更新 Secret 访问策略（与基础信息编辑分离）").
		Notes("更新 Secret 访问策略（与基础信息编辑分离）。请求体字段见 Schema；成功返回资源对象。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowSecretManage)).
		Param(restful.PathParameter("id", "Secret Id")).
		Reads(secret.UpdateAccessPolicyRequest{}).
		Writes(secret.Secret{}).
		Returns(200, "OK", secret.Secret{}))

	ws.Route(ws.PUT("/{id}/share").To(h.UpdateSharePolicy).
		Doc("更新 Secret 跨空间引用授权（目标显式授权后，其它空间可创建一级指针）").
		Notes("更新 Secret 跨空间引用授权（目标显式授权后，其它空间可创建一级指针）。请求体字段见 Schema；成功返回资源对象。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowSecretManage)).
		Param(restful.PathParameter("id", "Secret Id")).
		Reads(secret.UpdateSharePolicyRequest{}).
		Writes(secret.Secret{}).
		Returns(200, "OK", secret.Secret{}))

	ws.Route(ws.PUT("/{id}/owners").To(h.UpdateOwners).
		Doc("更新 Secret 负责人与维护人").
		Notes("独立配置责任人；用于生命周期通知收件。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowSecretManage)).
		Param(restful.PathParameter("id", "Secret Id")).
		Reads(secret.UpdateOwnersRequest{}).
		Writes(secret.Secret{}).
		Returns(200, "OK", secret.Secret{}))

	ws.Route(ws.PUT("/{id}/lifecycle").To(h.UpdateLifecyclePolicy).
		Doc("更新 Secret 生命周期与通知策略").
		Notes("配置到期、临期提醒、通道与轮转结果通知。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowSecretManage)).
		Param(restful.PathParameter("id", "Secret Id")).
		Reads(secret.UpdateLifecyclePolicyRequest{}).
		Writes(secret.Secret{}).
		Returns(200, "OK", secret.Secret{}))

	ws.Route(ws.POST("/{id}/notify/preview").To(h.PreviewNotify).
		Doc("预览生命周期通知文案").
		Notes("按当前或草稿策略渲染「若现在提醒」标题/正文；不投递、不落账本。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowSecretManage)).
		Param(restful.PathParameter("id", "Secret Id")).
		Reads(secret.PreviewNotifyRequest{}).
		Writes(secret.NotifyPreview{}).
		Returns(200, "OK", secret.NotifyPreview{}))

	ws.Route(ws.GET("/{id}/notify/preview").To(h.PreviewNotify).
		Doc("预览生命周期通知文案（按已保存策略）").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowSecretManage)).
		Param(restful.PathParameter("id", "Secret Id")).
		Writes(secret.NotifyPreview{}).
		Returns(200, "OK", secret.NotifyPreview{}))

	ws.Route(ws.POST("/{id}/notify/test").To(h.TestNotify).
		Doc("测试通知通道").
		Notes("按已保存策略向站内/Webhook 发送一条测试消息；写入账本但不依赖临期状态。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowSecretManage)).
		Param(restful.PathParameter("id", "Secret Id")).
		Writes(secret.TestNotifyResult{}).
		Returns(200, "OK", secret.TestNotifyResult{}))

	ws.Route(ws.POST("/lifecycle/scan").To(h.ScanLifecycleNotifications).
		Doc("扫描临期/逾期并投递通知").
		Notes("供运维或平台定时调用；去重账本防刷屏。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowSecretManage)).
		Writes(secret.LifecycleScanResult{}).
		Returns(200, "OK", secret.LifecycleScanResult{}))

	ws.Route(ws.GET("/lifecycle/stats").To(h.GetLifecycleStats).
		Doc("密钥生命周期与通知投递指标").
		Notes("临期/逾期数量、轮转异常、近 7 日通知投递成功率。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowSecretManage)).
		Param(restful.QueryParameter("domain", "产品域 delivery|ops").DataType("string")).
		Param(restful.QueryParameter("namespace", "空间编码").DataType("string")).
		Writes(secret.LifecycleStats{}).
		Returns(200, "OK", secret.LifecycleStats{}))

	ws.Route(ws.GET("/notify/inbox").To(h.ListNotifyInbox).
		Doc("当前用户 Secret 站内通知").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowSecretManage)).
		Param(restful.QueryParameter("page_size", "页大小").DataType("integer")).
		Param(restful.QueryParameter("page_number", "页码").DataType("integer")).
		Param(restful.QueryParameter("unread_only", "仅未读").DataType("boolean")).
		Returns(200, "OK", nil))

	ws.Route(ws.POST("/notify/inbox/read").To(h.MarkNotifyInboxRead).
		Doc("标记 Secret 站内通知已读").
		Notes("ids 为空则标记当前用户全部未读为已读。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowSecretManage)).
		Reads(secret.MarkNotifyInboxReadRequest{}).
		Returns(200, "OK", nil))

	ws.Route(ws.GET("/shareable").To(h.QueryShareableSecrets).
		Doc("查询已授权给当前空间的可引用目标 Secret").
		Notes("查询已授权给当前空间的可引用目标 Secret。支持分页与筛选（见 Query 参数）。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowSecretManage)).
		Param(restful.QueryParameter("page_size", "页大小").DataType("integer")).
		Param(restful.QueryParameter("page_number", "页码").DataType("integer")).
		Param(restful.QueryParameter("keywords", "关键词").DataType("string")).
		Param(restful.QueryParameter("label_kind", "用途类型过滤").DataType("string")).
		Param(restful.QueryParameter("domain", "产品域 delivery|ops").DataType("string")).
		Writes(SecretSet{}).
		Returns(200, "OK", SecretSet{}))

	ws.Route(ws.GET("/catalog").To(h.GetSecretCatalog).
		Doc("密钥字典目录（用途/安全等级等；前端筛选项唯一数据源）").
		Notes("密钥字典目录（用途/安全等级等；前端筛选项唯一数据源）。返回枚举/选项目录。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowSecretManage)).
		Writes(secret.SecretCatalog{}).
		Returns(200, "OK", secret.SecretCatalog{}))

	ws.Route(ws.GET("/storage/status").To(h.GetStorageStatus).
		Doc("Secret 存储后端状态").
		Notes("返回默认引擎、已注册引擎与 Vault 健康快照（无凭证）。refresh=true 时对 Vault 再探测一次。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowSecretManage)).
		Param(restful.QueryParameter("refresh", "是否重新 Ping Vault").DataType("boolean")).
		Writes(secret.StorageStatus{}).
		Returns(200, "OK", secret.StorageStatus{}))

	// OpenAPI 敏感读（MLE）：固定子路径在 /{id} 之前。
	ws.Route(ws.POST("/{id}/resolve").To(h.ResolveSecret).
		Doc("解析密钥明文（OpenAPI；支持应用层密封）").
		Notes("经 AccessPolicy 取密。Accept-Sealed: jwe → value_sealed（无明文）。可选 Accept-Signed: jws → 另附 value_jws（平台对 JWE 的 RS256 签名，用 GET /secret/platform_encryption 公钥校验）。须 flow.secret:manage。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.OpenAPI(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowSecretManage)).
		Param(restful.PathParameter("id", "Secret Id")).
		Param(restful.HeaderParameter(encryption.HeaderAcceptSealed, "jwe：密封敏感字段").DataType("string")).
		Param(restful.HeaderParameter(encryption.HeaderAcceptSigned, "jws：平台对 JWE 再签名").DataType("string")).
		Reads(secret.ResolveSecretRequest{}).
		Writes(secret.ResolveSecretResponse{}).
		Returns(200, "OK", secret.ResolveSecretResponse{}))

	ws.Route(ws.GET("/{id}").To(h.GetSecret).
		Doc("密钥详情查询").
		Notes("密钥详情查询。支持分页与筛选（见 Query 参数）。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowSecretManage)).
		Param(restful.PathParameter("id", "Secret Id")).
		Writes(secret.Secret{}).
		Returns(200, "OK", secret.Secret{}))

	return nil
}

type SecretSet struct {
	Total int64            `json:"total" description:"总数"`
	Items []*secret.Secret `json:"items" description:"列表项"`
}

type SecretVersionSet struct {
	Total int64                       `json:"total" description:"总数"`
	Items []*secret.SecretVersionView `json:"items" description:"列表项"`
}
