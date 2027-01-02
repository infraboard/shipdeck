package api

import (
	"github.com/emicklei/go-restful/v3"
	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/http/restful/response"

	artifactattestation "github.com/infraboard/shipdeck/server/flow/artifact/attestation"
	"github.com/infraboard/shipdeck/server/mcenter/token"
)

func (h *ArtifactRestfulApiHandler) AttestationStatus(r *restful.Request, w *restful.Response) {
	ctx := r.Request.Context()
	tk := token.GetTokenFromCtx(ctx)
	if tk == nil {
		response.Failed(w, exception.NewUnauthorized("authentication required"))
		return
	}
	out, err := artifactattestation.NewService(h.svc).Query(ctx, &artifactattestation.QueryAttestationRequest{
		ArtifactId: r.PathParameter("id"), Namespace: tk.CurrentNamespace(),
	})
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}
