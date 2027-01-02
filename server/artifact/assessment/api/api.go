package api

import (
	"strconv"
	"strings"

	"github.com/emicklei/go-restful/v3"
	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/http/restful/response"

	"github.com/infraboard/shipdeck/server/artifact/artifact"
	"github.com/infraboard/shipdeck/server/artifact/assessment"
	"github.com/infraboard/shipdeck/server/mcenter/token"
)

// Handler 是该领域的 HTTP 适配器，只做请求解析、调用 Service 和响应转换。
type Handler struct{ svc assessment.Service }

// NewHandler 构造该领域的 HTTP handler。
func NewHandler(svc assessment.Service) *Handler { return &Handler{svc: svc} }

// QuerySBOMDispositions 查询 artifact 的人工安全评估记录。
func (h *Handler) QuerySBOMDispositions(r *restful.Request, w *restful.Response) {
	ctx := r.Request.Context()
	tk := token.GetTokenFromCtx(ctx)
	if tk == nil {
		response.Failed(w, exception.NewUnauthorized("authentication required"))
		return
	}
	out, err := h.svc.QuerySBOMDispositions(ctx, &artifact.QuerySBOMDispositionsRequest{
		Namespace: tk.CurrentNamespace(), ArtifactId: r.PathParameter("id"),
		ActiveOnly: queryBool(r, "active_only"),
	})
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

// CreateSBOMDisposition 为当前 SBOM finding fingerprint 创建 pending 状态的人工安全评估。
func (h *Handler) CreateSBOMDisposition(r *restful.Request, w *restful.Response) {
	ctx := r.Request.Context()
	tk := token.GetTokenFromCtx(ctx)
	if tk == nil {
		response.Failed(w, exception.NewUnauthorized("authentication required"))
		return
	}
	req := &artifact.CreateSBOMDispositionRequest{}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, exception.NewBadRequest("invalid request: %s", err))
		return
	}
	req.Namespace = tk.CurrentNamespace()
	req.ArtifactId = r.PathParameter("id")
	req.CreatedBy = tk.UserName
	out, err := h.svc.CreateSBOMDisposition(ctx, req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

// ApproveSBOMDisposition 审批通过人工安全评估，使 active 评估生效。
func (h *Handler) ApproveSBOMDisposition(r *restful.Request, w *restful.Response) {
	ctx := r.Request.Context()
	tk := token.GetTokenFromCtx(ctx)
	if tk == nil {
		response.Failed(w, exception.NewUnauthorized("authentication required"))
		return
	}
	out, err := h.svc.ApproveSBOMDisposition(ctx, &artifact.ApproveSBOMDispositionRequest{
		Namespace: tk.CurrentNamespace(), ArtifactId: r.PathParameter("id"),
		Id: r.PathParameter("disposition_id"), ApprovedBy: tk.UserName,
	})
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

// RevokeSBOMDisposition 撤销一条人工安全评估。
func (h *Handler) RevokeSBOMDisposition(r *restful.Request, w *restful.Response) {
	ctx := r.Request.Context()
	tk := token.GetTokenFromCtx(ctx)
	if tk == nil {
		response.Failed(w, exception.NewUnauthorized("authentication required"))
		return
	}
	out, err := h.svc.RevokeSBOMDisposition(ctx, &artifact.RevokeSBOMDispositionRequest{
		Namespace: tk.CurrentNamespace(), ArtifactId: r.PathParameter("id"),
		Id: r.PathParameter("disposition_id"), RevokedBy: tk.UserName,
	})
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func queryBool(r *restful.Request, key string) bool {
	v, err := strconv.ParseBool(strings.TrimSpace(r.QueryParameter(key)))
	return err == nil && v
}
