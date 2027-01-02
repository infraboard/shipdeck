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

type Handler struct{ svc assessment.Service }

func NewHandler(svc assessment.Service) *Handler { return &Handler{svc: svc} }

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
