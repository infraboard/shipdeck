package api

import (
	"github.com/emicklei/go-restful/v3"
	"github.com/infraboard/mcube/v2/http/restful/response"
	"github.com/infraboard/shipdeck/server/ai/assistant"
	"github.com/infraboard/shipdeck/server/ai/correlate"
	"github.com/infraboard/shipdeck/server/mcenter/token"
)

func (h *AssistantRestfulApiHandler) GetCatalog(r *restful.Request, w *restful.Response) {
	response.Success(w, h.svc.GetCatalog(r.Request.Context()))
}

func (h *AssistantRestfulApiHandler) BuildContextPack(r *restful.Request, w *restful.Response) {
	ref := &assistant.ContextRef{}
	if err := r.ReadEntity(ref); err != nil {
		response.Failed(w, err)
		return
	}
	if ref.Namespace == "" {
		if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
			ref.Namespace = tk.CurrentNamespace()
		}
	}
	pack, err := h.svc.BuildContextPack(r.Request.Context(), ref)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, pack)
}

func (h *AssistantRestfulApiHandler) Chat(r *restful.Request, w *restful.Response) {
	req := &assistant.ChatRequest{}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	if req.ContextRef != nil && req.ContextRef.Namespace == "" {
		if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
			req.ContextRef.Namespace = tk.CurrentNamespace()
		}
	}
	out, err := h.svc.Chat(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *AssistantRestfulApiHandler) CorrelateChanges(r *restful.Request, w *restful.Response) {
	req := &correlate.Request{}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	if req.Namespace == "" {
		if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
			req.Namespace = tk.CurrentNamespace()
		}
	}
	pack, err := h.svc.CorrelateChanges(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, pack)
}

func (h *AssistantRestfulApiHandler) GetReportExcerpt(r *restful.Request, w *restful.Response) {
	req := &assistant.ReportExcerptRequest{}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	if req.Namespace == "" {
		if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
			req.Namespace = tk.CurrentNamespace()
		}
	}
	out, err := h.svc.GetReportExcerpt(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *AssistantRestfulApiHandler) SearchOpenAPI(r *restful.Request, w *restful.Response) {
	req := &assistant.OpenAPISearchRequest{}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	out, err := h.svc.SearchOpenAPI(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *AssistantRestfulApiHandler) ChatOps(r *restful.Request, w *restful.Response) {
	req := &assistant.ChatOpsRequest{}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	if req.Namespace == "" {
		if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
			req.Namespace = tk.CurrentNamespace()
		}
	}
	out, err := h.svc.ChatOps(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *AssistantRestfulApiHandler) ChatOpsIngress(r *restful.Request, w *restful.Response) {
	req := &assistant.ChatOpsIngressRequest{}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	if req.Namespace == "" {
		if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
			req.Namespace = tk.CurrentNamespace()
		}
	}
	out, err := h.svc.ChatOpsIngress(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}
