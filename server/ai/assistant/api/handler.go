package api

import (
	"fmt"
	"net/http"
	"path/filepath"
	"strings"

	"github.com/emicklei/go-restful/v3"
	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/http/restful/response"
	"github.com/infraboard/shipdeck/server/ai/assistant"
	"github.com/infraboard/shipdeck/server/ai/correlate"
	"github.com/infraboard/shipdeck/server/mcenter/token"
)

func (h *AssistantRestfulApiHandler) GetCatalog(r *restful.Request, w *restful.Response) {
	response.Success(w, h.svc.GetCatalog(r.Request.Context()))
}

func (h *AssistantRestfulApiHandler) DownloadMCPBinary(r *restful.Request, w *restful.Response) {
	goos := r.QueryParameter("os")
	goarch := r.QueryParameter("arch")
	path, ok := assistant.ResolveMCPBinaryPath(goos, goarch)
	if !ok {
		response.Failed(w, exception.NewNotFound(
			"MCP 二进制未就绪（os=%s, arch=%s）：请联系管理员在服务端放置预编译包后再下载",
			goos, goarch,
		))
		return
	}
	name := filepath.Base(path)
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, name))
	http.ServeFile(w.ResponseWriter, r.Request, path)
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

func (h *AssistantRestfulApiHandler) ListUncoveredLines(r *restful.Request, w *restful.Response) {
	req := &assistant.ListUncoveredLinesRequest{}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	if req.Namespace == "" {
		if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
			req.Namespace = tk.CurrentNamespace()
		}
	}
	out, err := h.svc.ListUncoveredLines(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *AssistantRestfulApiHandler) ListImageFindings(r *restful.Request, w *restful.Response) {
	req := &assistant.ListImageFindingsRequest{}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	if req.Namespace == "" {
		if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
			req.Namespace = tk.CurrentNamespace()
		}
	}
	out, err := h.svc.ListImageFindings(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *AssistantRestfulApiHandler) ListSastFindings(r *restful.Request, w *restful.Response) {
	req := &assistant.ListSastFindingsRequest{}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	if req.Namespace == "" {
		if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
			req.Namespace = tk.CurrentNamespace()
		}
	}
	out, err := h.svc.ListSastFindings(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *AssistantRestfulApiHandler) ListScaFindings(r *restful.Request, w *restful.Response) {
	req := &assistant.ListScaFindingsRequest{}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	if req.Namespace == "" {
		if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
			req.Namespace = tk.CurrentNamespace()
		}
	}
	out, err := h.svc.ListScaFindings(r.Request.Context(), req)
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

func (h *AssistantRestfulApiHandler) GetAgentPolicy(r *restful.Request, w *restful.Response) {
	ns := strings.TrimSpace(r.QueryParameter("namespace"))
	if ns == "" {
		if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
			ns = tk.CurrentNamespace()
		}
	}
	out, err := h.svc.GetAgentPolicy(r.Request.Context(), ns)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *AssistantRestfulApiHandler) PutAgentPolicy(r *restful.Request, w *restful.Response) {
	req := &assistant.PutSpaceAgentPolicyRequest{}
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
	out, err := h.svc.PutAgentPolicy(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *AssistantRestfulApiHandler) DeleteAgentPolicy(r *restful.Request, w *restful.Response) {
	ns := strings.TrimSpace(r.QueryParameter("namespace"))
	if ns == "" {
		if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
			ns = tk.CurrentNamespace()
		}
	}
	if err := h.svc.DeleteAgentPolicy(r.Request.Context(), ns); err != nil {
		response.Failed(w, err)
		return
	}
	out, err := h.svc.GetAgentPolicy(r.Request.Context(), ns)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}
