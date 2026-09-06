package api

import (
	"github.com/infraboard/shipdeck/server/flow/event"
	"github.com/infraboard/shipdeck/server/mcenter/token"

	"github.com/emicklei/go-restful/v3"
	"github.com/gin-gonic/gin/binding"
	"github.com/infraboard/mcube/v2/http/restful/response"
)

func (h *EventRestfulApiHandler) GetEventCatalog(r *restful.Request, w *restful.Response) {
	response.Success(w, event.DefaultEventCatalog())
}

func (h *EventRestfulApiHandler) QueryEvent(r *restful.Request, w *restful.Response) {
	req := event.NewQueryEventRequest()
	if err := binding.Query.Bind(r.Request, req); err != nil {
		response.Failed(w, err)
		return
	}
	req.ApplyConvenienceFilters()
	if req.Namespace == "" {
		if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
			req.Namespace = tk.CurrentNamespace()
		}
	}
	// 环境 / 公共设施等全局资源审计统一落在系统空间
	req.EnsureAuditNamespace()

	set, err := h.svc.QueryEvent(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}

	response.Success(w, &EventSet{
		Total: set.Total,
		Items: set.Items,
	})
}
