package api

import (
	"github.com/infraboard/shipdeck/server/ai/provider"
	"github.com/infraboard/shipdeck/server/mcenter/permission"
	"github.com/infraboard/shipdeck/server/mcenter/token"
	"github.com/infraboard/shipdeck/server/mcenter/token/middleware"

	restfulspec "github.com/emicklei/go-restful-openapi/v2"
	"github.com/emicklei/go-restful/v3"
	"github.com/infraboard/mcube/v2/http/restful/response"
	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/ioc/config/gorestful"
)

func init() {
	ioc.Api().Registry(&ProviderRestfulApiHandler{})
}

type ProviderRestfulApiHandler struct {
	ioc.ObjectImpl
	svc provider.Service
}

func (h *ProviderRestfulApiHandler) Name() string { return provider.APP_NAME }

func (h *ProviderRestfulApiHandler) Init() error {
	h.svc = provider.GetService()
	tags := []string{"AI Provider"}
	ws := gorestful.ObjectRouter(h)

	ws.Route(ws.GET("/quota").To(h.GetSpaceQuota).
		Doc("查询空间 LLM 配额（覆盖 + 生效）").
		Notes("无覆盖时 effective=平台默认。需 ai.assistant:read。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermAiAssistantRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.QueryParameter("namespace", "空间编码").DataType("string")).
		Writes(provider.SpaceQuotaView{}).
		Returns(200, "OK", provider.SpaceQuotaView{}))

	ws.Route(ws.PUT("/quota").To(h.PutSpaceQuota).
		Doc("设置空间 LLM 配额覆盖").
		Notes("字段 null=继承平台；全部 null 等价删除覆盖。需 ai.quota:manage；不对 API Key 开放。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermAiQuotaManage)).
		Reads(provider.PutSpaceQuotaRequest{}).
		Writes(provider.SpaceQuotaView{}).
		Returns(200, "OK", provider.SpaceQuotaView{}))

	ws.Route(ws.DELETE("/quota").To(h.DeleteSpaceQuota).
		Doc("清除空间 LLM 配额覆盖").
		Notes("恢复平台默认。需 ai.quota:manage。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermAiQuotaManage)).
		Param(restful.QueryParameter("namespace", "空间编码").DataType("string")).
		Returns(200, "OK", provider.SpaceQuotaView{}))

	ws.Route(ws.GET("/catalog").To(h.GetCatalog).
		Doc("AI Provider 枚举目录").
		Notes("空间 LLM mode、厂商场景（地址/推荐模型/文档）；前端禁止本地 OPTIONS。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermAiAssistantRead)).
		Metadata(middleware.OpenAPI(true)).
		Writes(provider.Catalog{}).
		Returns(200, "OK", provider.Catalog{}))

	ws.Route(ws.GET("/platform/llm").To(h.GetPlatformLLM).
		Doc("查询平台模型接入总览（目录 + 默认 + 生效）").
		Notes("effective = 默认 Provider 或启动配置。需 ai.assistant:read。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermAiAssistantRead)).
		Writes(provider.PlatformLLMView{}).
		Returns(200, "OK", provider.PlatformLLMView{}))

	ws.Route(ws.PUT("/platform/llm").To(h.PutPlatformLLM).
		Doc("兼容：写入平台默认 Provider").
		Notes("无目录时创建；有默认则更新。推荐改用 /platform/providers。需 ai.quota:manage。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermAiQuotaManage)).
		Reads(provider.PutPlatformLLMRequest{}).
		Writes(provider.PlatformLLMView{}).
		Returns(200, "OK", provider.PlatformLLMView{}))

	ws.Route(ws.DELETE("/platform/llm").To(h.DeletePlatformLLM).
		Doc("兼容：删除平台默认 Provider").
		Notes("恢复启动配置（若无其它 Provider）。需 ai.quota:manage。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermAiQuotaManage)).
		Returns(200, "OK", provider.PlatformLLMView{}))

	ws.Route(ws.GET("/platform/providers").To(h.ListLLMProviders).
		Doc("列出平台 LLM Provider 目录").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermAiAssistantRead)).
		Writes([]*provider.LLMProvider{}).
		Returns(200, "OK", []*provider.LLMProvider{}))

	ws.Route(ws.POST("/platform/providers").To(h.CreateLLMProvider).
		Doc("创建平台 LLM Provider").
		Notes("首条自动为默认；可设 is_default。需 ai.quota:manage。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermAiQuotaManage)).
		Reads(provider.CreateLLMProviderRequest{}).
		Writes(provider.LLMProvider{}).
		Returns(200, "OK", provider.LLMProvider{}))

	ws.Route(ws.GET("/platform/providers/{id}").To(h.GetLLMProvider).
		Doc("查询平台 LLM Provider").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermAiAssistantRead)).
		Param(restful.PathParameter("id", "Provider Id")).
		Writes(provider.LLMProvider{}).
		Returns(200, "OK", provider.LLMProvider{}))

	ws.Route(ws.PUT("/platform/providers/{id}").To(h.UpdateLLMProvider).
		Doc("更新平台 LLM Provider").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermAiQuotaManage)).
		Param(restful.PathParameter("id", "Provider Id")).
		Reads(provider.UpdateLLMProviderRequest{}).
		Writes(provider.LLMProvider{}).
		Returns(200, "OK", provider.LLMProvider{}))

	ws.Route(ws.DELETE("/platform/providers/{id}").To(h.DeleteLLMProvider).
		Doc("删除平台 LLM Provider").
		Notes("若删的是默认，自动将最新一条设为默认。需 ai.quota:manage。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermAiQuotaManage)).
		Param(restful.PathParameter("id", "Provider Id")).
		Returns(200, "OK", map[string]string{}))

	ws.Route(ws.POST("/platform/providers/{id}/default").To(h.SetDefaultLLMProvider).
		Doc("设为平台默认 LLM Provider").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermAiQuotaManage)).
		Param(restful.PathParameter("id", "Provider Id")).
		Writes(provider.LLMProvider{}).
		Returns(200, "OK", provider.LLMProvider{}))

	ws.Route(ws.GET("/llm").To(h.GetSpaceLLM).
		Doc("查询空间大模型选用（模式 + 生效）").
		Notes("mode=platform_default|provider_ref|custom。需 ai.assistant:read。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermAiAssistantRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.QueryParameter("namespace", "空间编码").DataType("string")).
		Writes(provider.SpaceLLMView{}).
		Returns(200, "OK", provider.SpaceLLMView{}))

	ws.Route(ws.PUT("/llm").To(h.PutSpaceLLM).
		Doc("设置空间大模型选用").
		Notes("mode=platform_default 清除；provider_ref 需 provider_id；custom 填兼容字段。需 ai.quota:manage。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermAiQuotaManage)).
		Reads(provider.PutSpaceLLMRequest{}).
		Writes(provider.SpaceLLMView{}).
		Returns(200, "OK", provider.SpaceLLMView{}))

	ws.Route(ws.DELETE("/llm").To(h.DeleteSpaceLLM).
		Doc("清除空间大模型选用（恢复平台默认）").
		Notes("需 ai.quota:manage。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermAiQuotaManage)).
		Param(restful.QueryParameter("namespace", "空间编码").DataType("string")).
		Returns(200, "OK", provider.SpaceLLMView{}))

	return nil
}

func (h *ProviderRestfulApiHandler) resolveNS(r *restful.Request, ns string) string {
	if ns != "" {
		return ns
	}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		return tk.CurrentNamespace()
	}
	return ""
}

func (h *ProviderRestfulApiHandler) GetSpaceQuota(r *restful.Request, w *restful.Response) {
	ns := h.resolveNS(r, r.QueryParameter("namespace"))
	out, err := h.svc.GetSpaceQuota(r.Request.Context(), ns)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *ProviderRestfulApiHandler) PutSpaceQuota(r *restful.Request, w *restful.Response) {
	req := &provider.PutSpaceQuotaRequest{}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.UpdateBy = tk.UserName
		if req.Namespace == "" {
			req.Namespace = tk.CurrentNamespace()
		}
	}
	out, err := h.svc.PutSpaceQuota(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *ProviderRestfulApiHandler) DeleteSpaceQuota(r *restful.Request, w *restful.Response) {
	ns := h.resolveNS(r, r.QueryParameter("namespace"))
	if err := h.svc.DeleteSpaceQuota(r.Request.Context(), ns); err != nil {
		response.Failed(w, err)
		return
	}
	out, err := h.svc.GetSpaceQuota(r.Request.Context(), ns)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *ProviderRestfulApiHandler) GetCatalog(r *restful.Request, w *restful.Response) {
	out, err := h.svc.GetCatalog(r.Request.Context())
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *ProviderRestfulApiHandler) GetPlatformLLM(r *restful.Request, w *restful.Response) {
	out, err := h.svc.GetPlatformLLM(r.Request.Context())
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *ProviderRestfulApiHandler) PutPlatformLLM(r *restful.Request, w *restful.Response) {
	req := &provider.PutPlatformLLMRequest{}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.UpdateBy = tk.UserName
	}
	out, err := h.svc.PutPlatformLLM(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *ProviderRestfulApiHandler) DeletePlatformLLM(r *restful.Request, w *restful.Response) {
	if err := h.svc.DeletePlatformLLM(r.Request.Context()); err != nil {
		response.Failed(w, err)
		return
	}
	out, err := h.svc.GetPlatformLLM(r.Request.Context())
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *ProviderRestfulApiHandler) ListLLMProviders(r *restful.Request, w *restful.Response) {
	out, err := h.svc.ListLLMProviders(r.Request.Context())
	if err != nil {
		response.Failed(w, err)
		return
	}
	if out == nil {
		out = []*provider.LLMProvider{}
	}
	response.Success(w, out)
}

func (h *ProviderRestfulApiHandler) CreateLLMProvider(r *restful.Request, w *restful.Response) {
	req := &provider.CreateLLMProviderRequest{}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.CreateBy = tk.UserName
	}
	out, err := h.svc.CreateLLMProvider(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *ProviderRestfulApiHandler) GetLLMProvider(r *restful.Request, w *restful.Response) {
	out, err := h.svc.GetLLMProvider(r.Request.Context(), r.PathParameter("id"))
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *ProviderRestfulApiHandler) UpdateLLMProvider(r *restful.Request, w *restful.Response) {
	req := &provider.UpdateLLMProviderRequest{}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	req.Id = r.PathParameter("id")
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.UpdateBy = tk.UserName
	}
	out, err := h.svc.UpdateLLMProvider(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *ProviderRestfulApiHandler) DeleteLLMProvider(r *restful.Request, w *restful.Response) {
	if err := h.svc.DeleteLLMProvider(r.Request.Context(), r.PathParameter("id")); err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, map[string]string{"message": "ok"})
}

func (h *ProviderRestfulApiHandler) SetDefaultLLMProvider(r *restful.Request, w *restful.Response) {
	out, err := h.svc.SetDefaultLLMProvider(r.Request.Context(), r.PathParameter("id"))
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *ProviderRestfulApiHandler) GetSpaceLLM(r *restful.Request, w *restful.Response) {
	ns := h.resolveNS(r, r.QueryParameter("namespace"))
	out, err := h.svc.GetSpaceLLM(r.Request.Context(), ns)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *ProviderRestfulApiHandler) PutSpaceLLM(r *restful.Request, w *restful.Response) {
	req := &provider.PutSpaceLLMRequest{}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.UpdateBy = tk.UserName
		if req.Namespace == "" {
			req.Namespace = tk.CurrentNamespace()
		}
	}
	out, err := h.svc.PutSpaceLLM(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *ProviderRestfulApiHandler) DeleteSpaceLLM(r *restful.Request, w *restful.Response) {
	ns := h.resolveNS(r, r.QueryParameter("namespace"))
	if err := h.svc.DeleteSpaceLLM(r.Request.Context(), ns); err != nil {
		response.Failed(w, err)
		return
	}
	out, err := h.svc.GetSpaceLLM(r.Request.Context(), ns)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}
