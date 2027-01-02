package api

import (
	"github.com/emicklei/go-restful/v3"
	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/http/restful/response"

	"github.com/infraboard/shipdeck/server/artifact/attestation"
	"github.com/infraboard/shipdeck/server/mcenter/token"
)

type Handler struct{ svc attestation.Service }

func NewHandler(svc attestation.Service) *Handler { return &Handler{svc: svc} }

func (h *Handler) AttestationStatus(r *restful.Request, w *restful.Response) {
	ctx := r.Request.Context()
	tk := token.GetTokenFromCtx(ctx)
	if tk == nil {
		response.Failed(w, exception.NewUnauthorized("authentication required"))
		return
	}
	out, err := h.svc.Query(ctx, &attestation.QueryAttestationRequest{
		ArtifactId: r.PathParameter("id"), Namespace: tk.CurrentNamespace(),
	})
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}
