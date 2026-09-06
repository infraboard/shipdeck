package api

import (
	"github.com/infraboard/shipdeck/server/mcenter/permission"
	"github.com/infraboard/shipdeck/server/mcenter/token/encryption"
	"github.com/infraboard/shipdeck/server/mcenter/token/middleware"
	deployconfig "github.com/infraboard/shipdeck/server/mdeploy/deploy_config"

	restfulspec "github.com/emicklei/go-restful-openapi/v2"
	"github.com/emicklei/go-restful/v3"
	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/ioc/config/gorestful"
)

func init() {
	ioc.Api().Registry(&DeployConfigRestfulApiHandler{})
}

type DeployConfigRestfulApiHandler struct {
	ioc.ObjectImpl
	svc deployconfig.Service
}

func (h *DeployConfigRestfulApiHandler) Name() string { return deployconfig.APP_NAME }

func (h *DeployConfigRestfulApiHandler) Init() error {
	h.svc = deployconfig.GetService()
	tags := []string{"应用配置"}
	ws := gorestful.ObjectRouter(h)

	// catalog 必须在 /{id} 之前
	ws.Route(ws.GET("/catalog").To(h.Catalog).
		Doc("应用配置字典").
		Notes("应用配置字典。无筛选参数；返回枚举/选项供前端与集成方使用。需鉴权；API Key / PAT 须具备本接口权限（见 x-perm）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployDeployRead)).
		Metadata(middleware.OpenAPI(true)).
		Writes(deployconfig.CatalogResponse{}).
		Returns(200, "OK", deployconfig.CatalogResponse{}))

	// ---- blocks ----
	ws.Route(ws.GET("/blocks/available").To(h.QueryAvailableBlocks).
		Doc("单元可挂载配置块").
		Notes("单元可挂载配置块。需鉴权；API Key / PAT 须具备本接口权限（见 x-perm）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployDeployRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.QueryParameter("page_size", "页大小").DataType("integer")).
		Param(restful.QueryParameter("page_number", "页码").DataType("integer")).
		Param(restful.QueryParameter("deploy_unit_id", "部署单元 Id").DataType("string").Required(true)).
		Param(restful.QueryParameter("kind", "块类型：env|file").DataType("string")).
		Writes(ConfigBlockSet{}).
		Returns(200, "OK", ConfigBlockSet{}))

	ws.Route(ws.GET("/blocks").To(h.QueryConfigBlock).
		Doc("配置块列表").
		Notes("配置块列表。支持分页与筛选（见 Query 参数）。需鉴权；API Key / PAT 须具备本接口权限（见 x-perm）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployDeployRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.QueryParameter("page_size", "页大小").DataType("integer")).
		Param(restful.QueryParameter("page_number", "页码").DataType("integer")).
		Param(restful.QueryParameter("environment_id", "环境 Id").DataType("string")).
		Param(restful.QueryParameter("visibility", "可见性：private|public").DataType("string")).
		Param(restful.QueryParameter("kind", "块类型：env|file").DataType("string")).
		Param(restful.QueryParameter("service_id", "服务 Id").DataType("string")).
		Param(restful.QueryParameter("keywords", "关键词").DataType("string")).
		Param(restful.QueryParameter("status", "状态：active|disabled").DataType("string")).
		Param(restful.QueryParameter("owner_deploy_unit_id", "归属部署单元 Id").DataType("string")).
		Writes(ConfigBlockSet{}).
		Returns(200, "OK", ConfigBlockSet{}))

	ws.Route(ws.POST("/blocks").To(h.CreateConfigBlock).
		Doc("创建配置块").
		Notes("创建配置块。请求体字段见 Schema；成功返回资源对象。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployDeployWrite)).
		Reads(deployconfig.CreateConfigBlockRequest{}).
		Writes(deployconfig.ConfigBlock{}).
		Returns(200, "OK", deployconfig.ConfigBlock{}))

	ws.Route(ws.GET("/blocks/{id}/revisions/diff").To(h.DiffBlockRevisions).
		Doc("配置块版本对比").
		Notes("配置块版本对比。需鉴权；API Key / PAT 须具备本接口权限（见 x-perm）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployDeployRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.PathParameter("id", "配置块 Id")).
		Param(restful.QueryParameter("from", "对比起始版本号").DataType("integer").Required(true)).
		Param(restful.QueryParameter("to", "对比目标版本号").DataType("integer").Required(true)).
		Writes(deployconfig.BlockRevisionDiff{}).
		Returns(200, "OK", deployconfig.BlockRevisionDiff{}))

	ws.Route(ws.GET("/blocks/{id}/revisions/{rev}/refs").To(h.DescribeBlockRevisionRefs).
		Doc("配置块版本引用").
		Notes("配置块版本引用。需鉴权；API Key / PAT 须具备本接口权限（见 x-perm）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployDeployRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.PathParameter("id", "配置块 Id")).
		Param(restful.PathParameter("rev", "版本号")).
		Writes(deployconfig.BlockRevisionRefs{}).
		Returns(200, "OK", deployconfig.BlockRevisionRefs{}))

	ws.Route(ws.GET("/blocks/{id}/revisions/{rev}").To(h.DescribeBlockRevision).
		Doc("配置块某版内容").
		Notes("配置块某版内容。需鉴权；API Key / PAT 须具备本接口权限（见 x-perm）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployDeployRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.PathParameter("id", "配置块 Id")).
		Param(restful.PathParameter("rev", "版本号")).
		Writes(deployconfig.ConfigBlockRevision{}).
		Returns(200, "OK", deployconfig.ConfigBlockRevision{}))

	ws.Route(ws.GET("/blocks/{id}/revisions").To(h.QueryBlockRevisions).
		Doc("配置块版本列表").
		Notes("配置块版本列表。支持分页与筛选（见 Query 参数）。需鉴权；API Key / PAT 须具备本接口权限（见 x-perm）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployDeployRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.PathParameter("id", "配置块 Id")).
		Writes(ConfigBlockRevisionSet{}).
		Returns(200, "OK", ConfigBlockRevisionSet{}))

	ws.Route(ws.POST("/blocks/{id}/rollback").To(h.RollbackConfigBlock).
		Doc("配置块级回滚").
		Notes("配置块级回滚。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployDeployWrite)).
		Reads(deployconfig.RollbackConfigBlockRequest{}).
		Writes(deployconfig.ConfigBlock{}).
		Returns(200, "OK", deployconfig.ConfigBlock{}))

	ws.Route(ws.POST("/blocks/{id}/disable").To(h.DisableConfigBlock).
		Doc("停用配置块").
		Notes("停用配置块。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployDeployWrite)).
		Writes(deployconfig.ConfigBlock{}).
		Returns(200, "OK", deployconfig.ConfigBlock{}))

	ws.Route(ws.GET("/blocks/{id}").To(h.DescribeConfigBlock).
		Doc("配置块详情").
		Notes("配置块详情。路径参数见 Path；部分字段可能按 Query 展开装配。需鉴权；API Key / PAT 须具备本接口权限（见 x-perm）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployDeployRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.PathParameter("id", "配置块 Id")).
		Writes(deployconfig.ConfigBlock{}).
		Returns(200, "OK", deployconfig.ConfigBlock{}))

	ws.Route(ws.PUT("/blocks/{id}").To(h.UpdateConfigBlock).
		Doc("更新配置块内容（升版）").
		Notes("更新配置块内容（升版）。请求体字段见 Schema；成功返回资源对象。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployDeployWrite)).
		Reads(deployconfig.UpdateConfigBlockRequest{}).
		Writes(deployconfig.ConfigBlock{}).
		Returns(200, "OK", deployconfig.ConfigBlock{}))

	ws.Route(ws.PUT("/blocks/{id}/meta").To(h.UpdateConfigBlockMeta).
		Doc("更新配置块元数据").
		Notes("更新配置块元数据。请求体字段见 Schema；成功返回资源对象。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployDeployWrite)).
		Reads(deployconfig.UpdateConfigBlockMetaRequest{}).
		Writes(deployconfig.ConfigBlock{}).
		Returns(200, "OK", deployconfig.ConfigBlock{}))

	ws.Route(ws.DELETE("/blocks/{id}").To(h.DeleteConfigBlock).
		Doc("删除配置块").
		Notes("删除配置块。请求体字段见 Schema；成功返回资源对象。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployDeployWrite)).
		Writes(deployconfig.ConfigBlock{}).
		Returns(200, "OK", deployconfig.ConfigBlock{}))

	// ---- attachments ----
	ws.Route(ws.GET("/attachments").To(h.QueryAttachments).
		Doc("配置关联列表").
		Notes("配置关联列表。支持分页与筛选（见 Query 参数）。需鉴权；API Key / PAT 须具备本接口权限（见 x-perm）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployDeployRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.QueryParameter("page_size", "页大小").DataType("integer")).
		Param(restful.QueryParameter("page_number", "页码").DataType("integer")).
		Param(restful.QueryParameter("deploy_unit_id", "部署单元 Id").DataType("string")).
		Param(restful.QueryParameter("config_block_id", "配置块 Id").DataType("string")).
		Param(restful.QueryParameter("enabled", "是否启用").DataType("boolean")).
		Writes(ConfigAttachmentSet{}).
		Returns(200, "OK", ConfigAttachmentSet{}))

	ws.Route(ws.POST("/attachments").To(h.CreateAttachment).
		Doc("关联配置块").
		Notes("关联配置块。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployDeployWrite)).
		Reads(deployconfig.CreateAttachmentRequest{}).
		Writes(deployconfig.ConfigAttachment{}).
		Returns(200, "OK", deployconfig.ConfigAttachment{}))

	ws.Route(ws.PUT("/attachments/{id}").To(h.UpdateAttachment).
		Doc("更新配置关联").
		Notes("更新配置关联。请求体字段见 Schema；成功返回资源对象。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployDeployWrite)).
		Reads(deployconfig.UpdateAttachmentRequest{}).
		Writes(deployconfig.ConfigAttachment{}).
		Returns(200, "OK", deployconfig.ConfigAttachment{}))

	ws.Route(ws.DELETE("/attachments/{id}").To(h.DeleteAttachment).
		Doc("解除配置关联").
		Notes("解除配置关联。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployDeployWrite)).
		Writes(deployconfig.ConfigAttachment{}).
		Returns(200, "OK", deployconfig.ConfigAttachment{}))

	// ---- unit composition ----
	ws.Route(ws.GET("/by-deploy-unit").To(h.DescribeByDeployUnit).
		Doc("按部署单元查询配置根").
		Notes("按部署单元查询配置根。支持分页与筛选（见 Query 参数）。需鉴权；API Key / PAT 须具备本接口权限（见 x-perm）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployDeployRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.QueryParameter("deploy_unit_id", "部署单元 Id").DataType("string").Required(true)).
		Writes(deployconfig.DeployConfig{}).
		Returns(200, "OK", deployconfig.DeployConfig{}))

	ws.Route(ws.GET("/preview-effective").To(h.PreviewEffectiveConfig).
		Doc("预览生效配置").
		Notes("预览生效配置。OpenAPI 可用。默认 mask_secret=true。API Key/Runtime：禁止明文 mask_secret=false；若需解开 Secret，须同时带 Accept-Sealed: jwe，敏感 env/文件以 env_sealed / files_content_sealed 下发。亦可经 POST /secret/{id}/resolve 取单密。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployDeployRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.QueryParameter("deploy_unit_id", "部署单元 Id").DataType("string").Required(true)).
		Param(restful.QueryParameter("mask_secret", "是否脱敏（默认 true；API Key 明文解开须配合 Accept-Sealed: jwe）").DataType("boolean")).
		Param(restful.HeaderParameter(encryption.HeaderAcceptSealed, "jwe：密封敏感字段").DataType("string")).
		Param(restful.QueryParameter("release_no", "指定发布号；空则预览当前组合").DataType("integer")).
		Writes(deployconfig.EffectiveConfig{}).
		Returns(200, "OK", deployconfig.EffectiveConfig{}))

	ws.Route(ws.POST("/publish").To(h.PublishConfig).
		Doc("发布单元配置组合").
		Notes("发布单元配置组合。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployDeployWrite)).
		Reads(deployconfig.PublishConfigRequest{}).
		Writes(deployconfig.ConfigRelease{}).
		Returns(200, "OK", deployconfig.ConfigRelease{}))

	ws.Route(ws.GET("/releases").To(h.QueryConfigReleases).
		Doc("单元配置发布历史").
		Notes("单元配置发布历史。需鉴权；API Key / PAT 须具备本接口权限（见 x-perm）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployDeployRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.QueryParameter("page_size", "页大小").DataType("integer")).
		Param(restful.QueryParameter("page_number", "页码").DataType("integer")).
		Param(restful.QueryParameter("deploy_unit_id", "部署单元 Id").DataType("string").Required(true)).
		Writes(ConfigReleaseSet{}).
		Returns(200, "OK", ConfigReleaseSet{}))

	ws.Route(ws.GET("/releases/{id}").To(h.DescribeConfigRelease).
		Doc("配置发布详情").
		Notes("配置发布详情。路径参数见 Path；部分字段可能按 Query 展开装配。需鉴权；API Key / PAT 须具备本接口权限（见 x-perm）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployDeployRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.PathParameter("id", "发布记录 Id")).
		Writes(deployconfig.ConfigRelease{}).
		Returns(200, "OK", deployconfig.ConfigRelease{}))

	ws.Route(ws.POST("/rollback").To(h.RollbackUnitConfig).
		Doc("单元配置组合回滚").
		Notes("单元配置组合回滚。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployDeployWrite)).
		Reads(deployconfig.RollbackUnitConfigRequest{}).
		Writes(deployconfig.ConfigRelease{}).
		Returns(200, "OK", deployconfig.ConfigRelease{}))

	ws.Route(ws.GET("/copy-preview").To(h.CopyPreview).
		Doc("跨环境复制预览").
		Notes("跨环境复制预览。需鉴权；API Key / PAT 须具备本接口权限（见 x-perm）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployDeployRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.QueryParameter("source_deploy_unit_id", "源部署单元 Id").DataType("string").Required(true)).
		Param(restful.QueryParameter("target_deploy_unit_id", "目标部署单元 Id").DataType("string").Required(true)).
		Param(restful.QueryParameter("attachment_ids", "可选：仅复制指定关联 Id").DataType("string").AllowMultiple(true)).
		Writes(deployconfig.CopyPreviewResult{}).
		Returns(200, "OK", deployconfig.CopyPreviewResult{}))

	ws.Route(ws.POST("/copy-apply").To(h.CopyApply).
		Doc("跨环境复制应用").
		Notes("跨环境复制应用。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployDeployWrite)).
		Reads(deployconfig.CopyApplyRequest{}).
		Writes(deployconfig.CopyApplyResult{}).
		Returns(200, "OK", deployconfig.CopyApplyResult{}))

	// ---- policies ----
	ws.Route(ws.GET("/config-policies/effective").To(h.DescribeEffectiveConfigPolicy).
		Doc("生效配置策略").
		Notes("生效配置策略。需鉴权；API Key / PAT 须具备本接口权限（见 x-perm）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployDeployRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.QueryParameter("environment_id", "环境 Id").DataType("string").Required(true)).
		Writes(deployconfig.ConfigPolicy{}).
		Returns(200, "OK", deployconfig.ConfigPolicy{}))

	ws.Route(ws.GET("/config-policies").To(h.QueryConfigPolicy).
		Doc("配置策略列表").
		Notes("配置策略列表。支持分页与筛选（见 Query 参数）。需鉴权；API Key / PAT 须具备本接口权限（见 x-perm）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployDeployRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.QueryParameter("page_size", "页大小").DataType("integer")).
		Param(restful.QueryParameter("page_number", "页码").DataType("integer")).
		Param(restful.QueryParameter("scope", "作用域：environment|env_type").DataType("string")).
		Param(restful.QueryParameter("scope_ref", "作用域引用 Id/值").DataType("string")).
		Writes(ConfigPolicySet{}).
		Returns(200, "OK", ConfigPolicySet{}))

	ws.Route(ws.POST("/config-policies").To(h.EnsureConfigPolicy).
		Doc("Ensure 配置策略").
		Notes("Ensure 配置策略。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployDeployWrite)).
		Reads(deployconfig.EnsureConfigPolicyRequest{}).
		Writes(deployconfig.ConfigPolicy{}).
		Returns(200, "OK", deployconfig.ConfigPolicy{}))

	ws.Route(ws.PUT("/config-policies/{id}").To(h.UpdateConfigPolicy).
		Doc("更新配置策略").
		Notes("更新配置策略。请求体字段见 Schema；成功返回资源对象。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployDeployWrite)).
		Reads(deployconfig.UpdateConfigPolicyRequest{}).
		Writes(deployconfig.ConfigPolicy{}).
		Returns(200, "OK", deployconfig.ConfigPolicy{}))

	ws.Route(ws.DELETE("/config-policies/{id}").To(h.DeleteConfigPolicy).
		Doc("删除配置策略").
		Notes("删除配置策略。请求体字段见 Schema；成功返回资源对象。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployDeployWrite)).
		Writes(deployconfig.ConfigPolicy{}).
		Returns(200, "OK", deployconfig.ConfigPolicy{}))

	return nil
}

type ConfigBlockSet struct {
	Total int64                       `json:"total" description:"总数"`
	Items []*deployconfig.ConfigBlock `json:"items" description:"列表项"`
}

type ConfigBlockRevisionSet struct {
	Total int64                               `json:"total" description:"总数"`
	Items []*deployconfig.ConfigBlockRevision `json:"items" description:"列表项"`
}

type ConfigAttachmentSet struct {
	Total int64                            `json:"total" description:"总数"`
	Items []*deployconfig.ConfigAttachment `json:"items" description:"列表项"`
}

type ConfigReleaseSet struct {
	Total int64                         `json:"total" description:"总数"`
	Items []*deployconfig.ConfigRelease `json:"items" description:"列表项"`
}

type ConfigPolicySet struct {
	Total int64                        `json:"total" description:"总数"`
	Items []*deployconfig.ConfigPolicy `json:"items" description:"列表项"`
}
