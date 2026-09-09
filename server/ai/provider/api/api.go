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

	ws.Route(ws.GET("/llm").To(h.GetSpaceLLM).
		Doc("查询空间 LLM 出口（覆盖 + 生效）").
		Notes("§7.3 空间可覆盖 enabled/base_url/model/api_key_secret_id。需 ai.assistant:read。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermAiAssistantRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.QueryParameter("namespace", "空间编码").DataType("string")).
		Writes(provider.SpaceLLMView{}).
		Returns(200, "OK", provider.SpaceLLMView{}))

	ws.Route(ws.PUT("/llm").To(h.PutSpaceLLM).
		Doc("设置空间 LLM 出口覆盖").
		Notes("字段 null=继承平台；全部 null 等价删除。enabled 且生效 base_url 为空则拒绝。需 ai.quota:manage。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermAiQuotaManage)).
		Reads(provider.PutSpaceLLMRequest{}).
		Writes(provider.SpaceLLMView{}).
		Returns(200, "OK", provider.SpaceLLMView{}))

	ws.Route(ws.DELETE("/llm").To(h.DeleteSpaceLLM).
		Doc("清除空间 LLM 出口覆盖").
		Notes("恢复平台默认。需 ai.quota:manage。").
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
