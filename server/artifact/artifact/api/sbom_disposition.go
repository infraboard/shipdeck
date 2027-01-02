package api

import (
	"github.com/emicklei/go-restful/v3"
	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/http/restful/response"

	"github.com/infraboard/shipdeck/server/artifact/artifact"
	"github.com/infraboard/shipdeck/server/mcenter/token"
)

func (h *ArtifactRestfulApiHandler) QuerySBOMDispositions(r *restful.Request, w *restful.Response) {
	ctx := r.Request.Context()
	tk := token.GetTokenFromCtx(ctx)
	if tk == nil {
		response.Failed(w, exception.NewUnauthorized("authentication required"))
		return
	}
	out, err := h.svc.QuerySBOMDispositions(ctx, &artifact.QuerySBOMDispositionsRequest{
		Namespace: tk.CurrentNamespace(), ArtifactId: r.PathParameter("id"),
		ActiveOnly: runtimeExposureQueryBool(r, "active_only"),
	})
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *ArtifactRestfulApiHandler) CreateSBOMDisposition(r *restful.Request, w *restful.Response) {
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

func (h *ArtifactRestfulApiHandler) ApproveSBOMDisposition(r *restful.Request, w *restful.Response) {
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

func (h *ArtifactRestfulApiHandler) RevokeSBOMDisposition(r *restful.Request, w *restful.Response) {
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
