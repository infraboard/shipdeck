package api

import (
	"github.com/infraboard/shipdeck/server/cmdb/resource"
	"github.com/infraboard/shipdeck/server/mcenter/permission"
	"github.com/infraboard/shipdeck/server/mcenter/token/middleware"

	restfulspec "github.com/emicklei/go-restful-openapi/v2"
	"github.com/emicklei/go-restful/v3"
	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/ioc/config/gorestful"
)

func init() {
	ioc.Api().Registry(&ResourceRestfulApiHandler{})
}

// ResourceRestfulApiHandler 通用资源池 HTTP API。
type ResourceRestfulApiHandler struct {
	ioc.ObjectImpl
	svc resource.Service
}

func (h *ResourceRestfulApiHandler) Name() string {
	return resource.APP_NAME
}

func (h *ResourceRestfulApiHandler) Init() error {
	h.svc = resource.GetService()
	tags := []string{"通用资源池"}
	ws := gorestful.ObjectRouter(h)

	// OpenAPI(true) = 对 API Key / PAT 开放（配合 RequiredPerm）
	ws.Route(ws.GET("").To(h.QueryResource).
		Doc("资源列表（默认可见环境下全部分页；可按环境/IP/标签等筛选）").
		Notes("资源列表（默认可见环境下全部分页；可按环境/IP/标签等筛选）。支持分页与筛选（见 Query 参数）。需鉴权；API Key / PAT 须具备本接口权限（见 x-perm）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermCmdbResourceRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.QueryParameter("environment_id", "环境 Id（可选）").DataType("string")).
		Param(restful.QueryParameter("vendor", "云厂商").DataType("string")).
		Param(restful.QueryParameter("type", "跨云资源类").DataType("string")).
		Param(restful.QueryParameter("category", "产品细分").DataType("string")).
		Param(restful.QueryParameter("phase", "运行态").DataType("string")).
		Param(restful.QueryParameter("name", "名称模糊").DataType("string")).
		Param(restful.QueryParameter("keywords", "关键词").DataType("string")).
		Param(restful.QueryParameter("ip", "IP 精确匹配").DataType("string")).
		Param(restful.QueryParameter("ip_scope", "private|public").DataType("string")).
		Param(restful.QueryParameter("ip_family", "ipv4|ipv6").DataType("string")).
		Param(restful.QueryParameter("label_pairs", "标签 AND，如 app=foo,owner=ops").DataType("string")).
		Param(restful.QueryParameter("source", "sync|manual").DataType("string")).
		Param(restful.QueryParameter("namespace", "已分配空间编码").DataType("string")).
		Param(restful.QueryParameter("alloc_mode", "none|auto|manual|conflict").DataType("string")).
		Param(restful.QueryParameter("usage", "shared|exclusive").DataType("string")).
		Param(restful.QueryParameter("application_id", "独占应用 Id").DataType("string")).
		Writes(ResourceSet{}).
		Returns(200, "OK", ResourceSet{}))

	ws.Route(ws.GET("/catalog").To(h.GetResourceCatalog).
		Doc("资源字典目录（厂商/类型/运行态等；前端筛选项唯一数据源）").
		Notes("资源字典目录（厂商/类型/运行态等；前端筛选项唯一数据源）。无筛选参数；返回枚举/选项供前端与集成方使用。需鉴权；API Key / PAT 须具备本接口权限（见 x-perm）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermCmdbResourceRead)).
		Metadata(middleware.OpenAPI(true)).
		Writes(resource.ResourceCatalog{}).
		Returns(200, "OK", resource.ResourceCatalog{}))

	ws.Route(ws.GET("/{id}/attrs").To(h.DescribeResourceAttrs).
		Doc("资源动态属性（侧表独立加载）").
		Notes("资源动态属性（侧表独立加载）。需鉴权；API Key / PAT 须具备本接口权限（见 x-perm）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermCmdbResourceRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.PathParameter("id", "资源 Id")).
		Writes(resource.ResourceAttrs{}).
		Returns(200, "OK", resource.ResourceAttrs{}))

	ws.Route(ws.GET("/{id}").To(h.DescribeResource).
		Doc("资源详情（默认不含 attrs；include_attrs=true 可附带）").
		Notes("资源详情（默认不含 attrs；include_attrs=true 可附带）。路径参数见 Path；部分字段可能按 Query 展开装配。需鉴权；API Key / PAT 须具备本接口权限（见 x-perm）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermCmdbResourceRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.PathParameter("id", "资源 Id")).
		Param(restful.QueryParameter("include_attrs", "是否附带动态属性，默认 false").DataType("boolean")).
		Writes(resource.Resource{}).
		Returns(200, "OK", resource.Resource{}))

	ws.Route(ws.POST("").To(h.CreateResource).
		Doc("创建资源（手动兜底 / 同步也可；开放 API）").
		Notes("向环境资源池登记一台/一项云资源。必填：environment_id、vendor、type、external_id。\n\n"+
			"同步场景更推荐 PUT /resource/upsert（同键幂等）。source 空默认 manual。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermCmdbResourceManage)).
		Metadata(middleware.OpenAPI(true)).
		Reads(resource.CreateResourceRequest{}).
		Writes(resource.Resource{}).
		Returns(200, "OK", resource.Resource{}))

	ws.Route(ws.PUT("/upsert").To(h.UpsertResource).
		Doc("按 environment_id+vendor+external_id 创建或更新（同步主流；开放 API）").
		Notes("同步 Job 主流入口。唯一键 environment_id+vendor+external_id：存在则更新，否则创建。Source 空时默认 sync。\n\n"+
			"labels/attrs/addresses 提交后按创建语义规范化写入。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermCmdbResourceManage)).
		Metadata(middleware.OpenAPI(true)).
		Reads(resource.UpsertResourceRequest{}).
		Writes(resource.Resource{}).
		Returns(200, "OK", resource.Resource{}))

	ws.Route(ws.GET("/sync_policy").To(h.GetNamespaceSyncPolicy).
		Doc("读取当前空间资源自动同步策略").
		Notes("读取当前空间资源自动同步策略。需鉴权；API Key / PAT 须具备本接口权限（见 x-perm）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermCmdbResourceRead)).
		Metadata(middleware.OpenAPI(true)).
		Writes(resource.NamespaceSyncPolicy{}).
		Returns(200, "OK", resource.NamespaceSyncPolicy{}))

	ws.Route(ws.PUT("/sync_policy").To(h.PutNamespaceSyncPolicy).
		Doc("配置当前空间资源自动同步标签（OR）").
		Notes("配置当前空间资源自动同步标签（OR）。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermCmdbResourceManage)).
		Reads(resource.PutNamespaceSyncPolicyRequest{}).
		Writes(resource.NamespaceSyncPolicy{}).
		Returns(200, "OK", resource.NamespaceSyncPolicy{}))

	ws.Route(ws.PUT("/{id}/assign").To(h.AssignResource).
		Doc("手动分配资源到指定空间").
		Notes("手动分配资源到指定空间。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermCmdbResourceManage)).
		Param(restful.PathParameter("id", "资源 Id")).
		Reads(resource.AssignResourceRequest{}).
		Writes(resource.Resource{}).
		Returns(200, "OK", resource.Resource{}))

	ws.Route(ws.PUT("/{id}/unassign").To(h.UnassignResource).
		Doc("取消资源空间分配（回环境池）").
		Notes("取消资源空间分配（回环境池）。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermCmdbResourceManage)).
		Param(restful.PathParameter("id", "资源 Id")).
		Writes(resource.Resource{}).
		Returns(200, "OK", resource.Resource{}))

	ws.Route(ws.PUT("/{id}/usage").To(h.SetResourceUsage).
		Doc("空间内二次分配：公用 / 应用独占").
		Notes("空间内二次分配：公用 / 应用独占。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermCmdbResourceManage)).
		Param(restful.PathParameter("id", "资源 Id")).
		Reads(resource.SetResourceUsageRequest{}).
		Writes(resource.Resource{}).
		Returns(200, "OK", resource.Resource{}))

	ws.Route(ws.PUT("/{id}/reallocate").To(h.ReallocateResource).
		Doc("重算自动分配（跳过手动分配资源）").
		Notes("重算自动分配（跳过手动分配资源）。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermCmdbResourceManage)).
		Param(restful.PathParameter("id", "资源 Id")).
		Writes(resource.Resource{}).
		Returns(200, "OK", resource.Resource{}))

	ws.Route(ws.POST("/{id}/sync").To(h.SyncResource).
		Doc("单资源精准同步：对接系统 resource_sync Job（instance_ids）；云侧不存在则 Job 标记 phase=deleted").
		Notes("单资源精准同步：对接系统 resource_sync Job（instance_ids）；云侧不存在则 Job 标记 phase=deleted。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermCmdbResourceManage)).
		Param(restful.PathParameter("id", "资源 Id")).
		Reads(resource.SyncResourceRequest{}).
		Writes(resource.SyncResourceResult{}).
		Returns(200, "OK", resource.SyncResourceResult{}))

	ws.Route(ws.GET("/{id}/sync-tasks").To(h.ListResourceSyncTasks).
		Doc("列出该资源关联的同步 Task（按 label.resource_id）").
		Notes("列出该资源关联的同步 Task（按 label.resource_id）。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermCmdbResourceManage)).
		Param(restful.PathParameter("id", "资源 Id")).
		Returns(200, "OK", ResourceSyncTaskSet{}))

	ws.Route(ws.PUT("/{id}").To(h.UpdateResource).
		Doc("更新资源（开放 API）").
		Notes("按平台资源 Id 更新。Labels / Attrs / Addresses 提交后整表替换（非增量 patch）；未传的标量字段保留原值。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermCmdbResourceManage)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.PathParameter("id", "资源 Id")).
		Reads(resource.UpdateResourceRequest{}).
		Writes(resource.Resource{}).
		Returns(200, "OK", resource.Resource{}))

	ws.Route(ws.DELETE("/{id}").To(h.DeleteResource).
		Doc("删除资源（默认软删；soft=false 硬删）").
		Notes("删除资源（默认软删；soft=false 硬删）。请求体字段见 Schema；成功返回资源对象。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermCmdbResourceManage)).
		Param(restful.PathParameter("id", "资源 Id")).
		Param(restful.QueryParameter("soft", "是否软删，默认 true").DataType("boolean")).
		Writes(resource.Resource{}).
		Returns(200, "OK", resource.Resource{}))

	return nil
}

// ResourceSet 资源列表响应。
type ResourceSet struct {
	// 符合条件的总数
	Total int64 `json:"total" description:"符合条件的总数"`
	// 当前页资源列表
	Items []*resource.Resource `json:"items" description:"当前页资源列表"`
}
