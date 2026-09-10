package api

import (
	"github.com/infraboard/shipdeck/server/ai/knowledge"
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
	ioc.Api().Registry(&KnowledgeRestfulApiHandler{})
}

type KnowledgeRestfulApiHandler struct {
	ioc.ObjectImpl
	svc knowledge.Service
}

func (h *KnowledgeRestfulApiHandler) Name() string { return knowledge.APP_NAME }

func (h *KnowledgeRestfulApiHandler) Init() error {
	h.svc = knowledge.GetService()
	tags := []string{"AI 空间知识"}
	ws := gorestful.ObjectRouter(h)

	ws.Route(ws.GET("").To(h.Query).
		Doc("列出空间 Runbook / 知识条目").
		Notes("按 namespace 列出；可选 surface 过滤。需 ai.assistant:read。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermAiAssistantRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.QueryParameter("namespace", "空间编码").DataType("string").Required(true)).
		Param(restful.QueryParameter("surface", "按 surface 过滤").DataType("string")).
		Writes(knowledge.Entry{}).
		Returns(200, "OK", knowledge.Entry{}))

	ws.Route(ws.POST("").To(h.Upsert).
		Doc("创建或更新知识条目").
		Notes("body 含 namespace/title；inline_markdown 与 uri 至少一项。需 ai.knowledge:manage。对 API Key 开放（L1+）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermAiKnowledgeManage)).
		Metadata(middleware.OpenAPI(true)).
		Metadata(middleware.RequiredAudit(true)).
		Reads(knowledge.UpsertEntryRequest{}).
		Writes(knowledge.Entry{}).
		Returns(200, "OK", knowledge.Entry{}))

	ws.Route(ws.DELETE("/{id}").To(h.Delete).
		Doc("删除知识条目").
		Notes("路径 id + query namespace。需 ai.knowledge:manage。对 API Key 开放（L1+）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermAiKnowledgeManage)).
		Metadata(middleware.OpenAPI(true)).
		Metadata(middleware.RequiredAudit(true)).
		Param(restful.PathParameter("id", "条目 Id")).
		Param(restful.QueryParameter("namespace", "空间编码").DataType("string").Required(true)).
		Returns(200, "OK", map[string]string{}))

	return nil
}

func (h *KnowledgeRestfulApiHandler) Query(r *restful.Request, w *restful.Response) {
	req := &knowledge.QueryEntryRequest{
		Namespace: r.QueryParameter("namespace"),
		Surface:   r.QueryParameter("surface"),
	}
	if ns := req.Namespace; ns == "" {
		if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
			req.Namespace = tk.CurrentNamespace()
		}
	}
	set, err := h.svc.Query(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, set)
}

func (h *KnowledgeRestfulApiHandler) Upsert(r *restful.Request, w *restful.Response) {
	req := &knowledge.UpsertEntryRequest{}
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
	out, err := h.svc.Upsert(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *KnowledgeRestfulApiHandler) Delete(r *restful.Request, w *restful.Response) {
	req := &knowledge.DeleteEntryRequest{
		ID:        r.PathParameter("id"),
		Namespace: r.QueryParameter("namespace"),
	}
	if req.Namespace == "" {
		if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
			req.Namespace = tk.CurrentNamespace()
		}
	}
	if err := h.svc.Delete(r.Request.Context(), req); err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, map[string]string{"id": req.ID})
}
