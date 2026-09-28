package api

import (
	"github.com/infraboard/shipdeck/server/ai/airesource"
	"github.com/infraboard/shipdeck/server/ai/assistant"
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
	ioc.Api().Registry(&AIResourceRestfulApiHandler{})
}

type AIResourceRestfulApiHandler struct {
	ioc.ObjectImpl
	svc airesource.Service
}

func (h *AIResourceRestfulApiHandler) Name() string { return airesource.APP_NAME }

func (h *AIResourceRestfulApiHandler) Init() error {
	h.svc = airesource.GetService()
	tags := []string{"空间 AI 资源"}
	ws := gorestful.ObjectRouter(h)

	ws.Route(ws.GET("/catalog").To(h.GetCatalog).
		Doc("作业角色 / 资源类型 / 套装 / 落点字典").
		Notes("前端禁止再写死 audiences/kinds/bundles/pin_layouts。需 ai.assistant:read。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermAiAssistantRead)).
		Metadata(middleware.OpenAPI(true)).
		Writes(airesource.ModuleCatalog{}).
		Returns(200, "OK", airesource.ModuleCatalog{}))

	ws.Route(ws.GET("").To(h.Directory).
		Doc("列出空间 AI 资源（角色基线 ∪ 本项目覆盖）").
		Notes("空空间仍返回角色基线。需 ai.assistant:read。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermAiAssistantRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.QueryParameter("namespace", "空间编码").DataType("string").Required(true)).
		Param(restful.QueryParameter("audience", "all|dev|test|ops").DataType("string")).
		Param(restful.QueryParameter("kind", "standard|playbook|skill|knowledge|mcp_snippet").DataType("string")).
		Writes(airesource.Hit{}).
		Returns(200, "OK", airesource.Hit{}))

	ws.Route(ws.POST("/search").To(h.Search).
		Doc("检索空间 AI 资源（含正文）").
		Notes("MCP 主入口。指定工种时正文只展开该工种+全员，其它工种只回标题（body_elided）。需 ai.assistant:read。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermAiAssistantRead)).
		Metadata(middleware.OpenAPI(true)).
		Reads(airesource.SearchRequest{}).
		Writes(airesource.Hit{}).
		Returns(200, "OK", airesource.Hit{}))

	ws.Route(ws.POST("/apply-plan").To(h.ApplyPlan).
		Doc("生成工作区安装计划（不写磁盘）").
		Notes("client × audience/bundle。onboarding 无角色只装全员。live 不钉盘；mcp_snippet 为 create_only。需 ai.assistant:read。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermAiAssistantRead)).
		Metadata(middleware.OpenAPI(true)).
		Reads(airesource.ApplyPlanRequest{}).
		Writes(airesource.ApplyPlan{}).
		Returns(200, "OK", airesource.ApplyPlan{}))

	ws.Route(ws.POST("/export").To(h.Export).
		Doc("导出无密钥片段（Team Repo / 其它 harness）").
		Notes("路径落在 shipdeck/ 下，不覆盖 TeamAI skills；不含 knowledge；正文禁 Key。需 ai.assistant:read。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermAiAssistantRead)).
		Metadata(middleware.OpenAPI(true)).
		Reads(airesource.ExportRequest{}).
		Writes(airesource.ExportBundle{}).
		Returns(200, "OK", airesource.ExportBundle{}))

	ws.Route(ws.GET("/baselines").To(h.DirectoryBaselines).
		Doc("列出平台作业规范（内置 ∪ 平台覆盖，不含空间）").
		Notes("需 mcenter.sysconfig:manage。不对 API Key 开放。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMcenterSysconfigManage)).
		Param(restful.QueryParameter("audience", "all|dev|test|ops").DataType("string")).
		Param(restful.QueryParameter("kind", "standard|playbook|skill|mcp_snippet").DataType("string")).
		Writes(airesource.Hit{}).
		Returns(200, "OK", airesource.Hit{}))

	ws.Route(ws.POST("/baselines").To(h.UpsertBaseline).
		Doc("创建或更新平台作业规范覆盖").
		Notes("写入 _platform；同 key 覆盖代码内置。需 ai.baseline:manage。不对 API Key 开放。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermAiBaselineManage)).
		Metadata(middleware.RequiredAudit(true)).
		Reads(airesource.UpsertBaselineRequest{}).
		Writes(airesource.Resource{}).
		Returns(200, "OK", airesource.Resource{}))

	ws.Route(ws.GET("/baselines/{id}").To(h.GetBaseline).
		Doc("取一条平台作业规范（已合并平台覆盖）").
		Notes("id 可为 role.* 或平台覆盖 Id。需 mcenter.sysconfig:manage。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMcenterSysconfigManage)).
		Param(restful.PathParameter("id", "基线 Id")).
		Writes(airesource.Hit{}).
		Returns(200, "OK", airesource.Hit{}))

	ws.Route(ws.DELETE("/baselines/{id}").To(h.DeleteBaseline).
		Doc("删除平台覆盖（恢复代码内置）").
		Notes("不能删代码内置。需 ai.baseline:manage。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermAiBaselineManage)).
		Metadata(middleware.RequiredAudit(true)).
		Param(restful.PathParameter("id", "role.* 或平台覆盖 Id")).
		Returns(200, "OK", map[string]string{}))

	ws.Route(ws.GET("/{id}").To(h.Get).
		Doc("取一条资源（基线或覆盖，已合并）").
		Notes("id 以 role. 开头为角色基线。需 ai.assistant:read。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermAiAssistantRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.PathParameter("id", "资源 Id")).
		Param(restful.QueryParameter("namespace", "空间编码").DataType("string")).
		Writes(airesource.Hit{}).
		Returns(200, "OK", airesource.Hit{}))

	ws.Route(ws.POST("").To(h.Upsert).
		Doc("创建或更新本项目覆盖").
		Notes("不能改角色基线正文；同 kind/logical_name/audience 则覆盖。需 ai.resource:manage。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermAiResourceManage)).
		Metadata(middleware.RequiredAudit(true)).
		Reads(airesource.UpsertOverlayRequest{}).
		Writes(airesource.Resource{}).
		Returns(200, "OK", airesource.Resource{}))

	ws.Route(ws.DELETE("/{id}").To(h.Delete).
		Doc("删除本项目覆盖（恢复继承基线）").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermAiResourceManage)).
		Metadata(middleware.RequiredAudit(true)).
		Param(restful.PathParameter("id", "覆盖 Id")).
		Param(restful.QueryParameter("namespace", "空间编码").DataType("string").Required(true)).
		Returns(200, "OK", map[string]string{}))

	return nil
}

func (h *AIResourceRestfulApiHandler) GetCatalog(r *restful.Request, w *restful.Response) {
	response.Success(w, airesource.DefaultModuleCatalog())
}

func (h *AIResourceRestfulApiHandler) Directory(r *restful.Request, w *restful.Response) {
	ns := r.QueryParameter("namespace")
	if err := assistant.EnforceAPIKeyNamespace(r.Request.Context(), &ns); err != nil {
		response.Failed(w, err)
		return
	}
	if ns == "" {
		if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
			ns = tk.CurrentNamespace()
		}
	}
	set, err := h.svc.Directory(r.Request.Context(), &airesource.DirectoryRequest{
		Namespace: ns,
		Audience:  r.QueryParameter("audience"),
		Kind:      r.QueryParameter("kind"),
	})
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, set)
}

func (h *AIResourceRestfulApiHandler) Search(r *restful.Request, w *restful.Response) {
	req := &airesource.SearchRequest{}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	if err := assistant.EnforceAPIKeyNamespace(r.Request.Context(), &req.Namespace); err != nil {
		response.Failed(w, err)
		return
	}
	if req.Namespace == "" {
		if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
			req.Namespace = tk.CurrentNamespace()
		}
	}
	req.IncludeBody = true
	set, err := h.svc.Search(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, set)
}

func (h *AIResourceRestfulApiHandler) ApplyPlan(r *restful.Request, w *restful.Response) {
	req := &airesource.ApplyPlanRequest{}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	if err := assistant.EnforceAPIKeyNamespace(r.Request.Context(), &req.Namespace); err != nil {
		response.Failed(w, err)
		return
	}
	if req.Namespace == "" {
		if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
			req.Namespace = tk.CurrentNamespace()
		}
	}
	plan, err := h.svc.ApplyPlan(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, plan)
}

func (h *AIResourceRestfulApiHandler) Export(r *restful.Request, w *restful.Response) {
	req := &airesource.ExportRequest{}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	if err := assistant.EnforceAPIKeyNamespace(r.Request.Context(), &req.Namespace); err != nil {
		response.Failed(w, err)
		return
	}
	if req.Namespace == "" {
		if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
			req.Namespace = tk.CurrentNamespace()
		}
	}
	bundle, err := h.svc.Export(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, bundle)
}

func (h *AIResourceRestfulApiHandler) DirectoryBaselines(r *restful.Request, w *restful.Response) {
	set, err := h.svc.DirectoryBaselines(r.Request.Context(), &airesource.DirectoryBaselinesRequest{
		Audience: r.QueryParameter("audience"),
		Kind:     r.QueryParameter("kind"),
	})
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, set)
}

func (h *AIResourceRestfulApiHandler) GetBaseline(r *restful.Request, w *restful.Response) {
	hit, err := h.svc.GetBaseline(r.Request.Context(), &airesource.GetRequest{
		ID: r.PathParameter("id"),
	})
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, hit)
}

func (h *AIResourceRestfulApiHandler) UpsertBaseline(r *restful.Request, w *restful.Response) {
	req := &airesource.UpsertBaselineRequest{}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Operator = tk.UserName
	}
	out, err := h.svc.UpsertBaseline(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *AIResourceRestfulApiHandler) DeleteBaseline(r *restful.Request, w *restful.Response) {
	req := &airesource.DeleteBaselineRequest{ID: r.PathParameter("id")}
	if err := h.svc.DeleteBaseline(r.Request.Context(), req); err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, map[string]string{"id": req.ID})
}

func (h *AIResourceRestfulApiHandler) Get(r *restful.Request, w *restful.Response) {
	ns := r.QueryParameter("namespace")
	if err := assistant.EnforceAPIKeyNamespace(r.Request.Context(), &ns); err != nil {
		response.Failed(w, err)
		return
	}
	if ns == "" {
		if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
			ns = tk.CurrentNamespace()
		}
	}
	hit, err := h.svc.Get(r.Request.Context(), &airesource.GetRequest{
		ID:        r.PathParameter("id"),
		Namespace: ns,
	})
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, hit)
}

func (h *AIResourceRestfulApiHandler) Upsert(r *restful.Request, w *restful.Response) {
	req := &airesource.UpsertOverlayRequest{}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Operator = tk.UserName
		if req.Namespace == "" {
			req.Namespace = tk.CurrentNamespace()
		}
	}
	out, err := h.svc.UpsertOverlay(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *AIResourceRestfulApiHandler) Delete(r *restful.Request, w *restful.Response) {
	req := &airesource.DeleteOverlayRequest{
		ID:        r.PathParameter("id"),
		Namespace: r.QueryParameter("namespace"),
	}
	if req.Namespace == "" {
		if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
			req.Namespace = tk.CurrentNamespace()
		}
	}
	if err := h.svc.DeleteOverlay(r.Request.Context(), req); err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, map[string]string{"id": req.ID})
}
