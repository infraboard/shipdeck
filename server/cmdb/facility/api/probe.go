package api

import (
	"github.com/infraboard/shipdeck/server/cmdb/facility"

	"github.com/emicklei/go-restful/v3"
	"github.com/infraboard/mcube/v2/http/restful/response"
)

func (h *FacilityRestfulApiHandler) ProbeKubernetes(r *restful.Request, w *restful.Response) {
	req := &facility.ProbeKubernetesRequest{}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	out, err := facility.ProbeKubernetes(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}
