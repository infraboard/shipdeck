package api

import (
	"github.com/infraboard/shipdeck/server/flow/crontab"
	"github.com/infraboard/shipdeck/server/mcenter/token"

	"github.com/emicklei/go-restful/v3"
	"github.com/gin-gonic/gin/binding"
	"github.com/infraboard/mcube/v2/http/restful/response"
)

func namespaceFromToken(r *restful.Request) string {
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		return tk.CurrentNamespace()
	}
	return ""
}

func (h *CrontabRestfulApiHandler) GetCrontabCatalog(r *restful.Request, w *restful.Response) {
	response.Success(w, crontab.DefaultCrontabCatalog())
}

func (h *CrontabRestfulApiHandler) QuerySchedule(r *restful.Request, w *restful.Response) {
	req := crontab.NewQueryScheduleRequest()
	if err := binding.Query.Bind(r.Request, req); err != nil {
		response.Failed(w, err)
		return
	}
	if req.Namespace == "" {
		req.Namespace = namespaceFromToken(r)
	}

	set, err := h.svc.QuerySchedule(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, &ScheduleSet{Total: set.Total, Items: set.Items})
}

func (h *CrontabRestfulApiHandler) DescribeSchedule(r *restful.Request, w *restful.Response) {
	req := crontab.NewDescribeScheduleRequest(r.PathParameter("id"))
	req.Namespace = namespaceFromToken(r)

	ins, err := h.svc.DescribeSchedule(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *CrontabRestfulApiHandler) CreateSchedule(r *restful.Request, w *restful.Response) {
	req := crontab.NewCreateScheduleRequest()
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Creator = tk.UserName
		req.CreatorUserId = int(tk.UserId)
		if req.Namespace == "" {
			req.Namespace = tk.CurrentNamespace()
		}
	}

	ins, err := h.svc.CreateSchedule(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *CrontabRestfulApiHandler) UpdateSchedule(r *restful.Request, w *restful.Response) {
	req := crontab.NewUpdateScheduleRequest(r.PathParameter("id"))
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	if req.ID == "" {
		req.ID = r.PathParameter("id")
	}

	ins, err := h.svc.UpdateSchedule(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *CrontabRestfulApiHandler) DeleteSchedule(r *restful.Request, w *restful.Response) {
	req := crontab.NewDeleteScheduleRequest(r.PathParameter("id"))
	req.Namespace = namespaceFromToken(r)

	if err := h.svc.DeleteSchedule(r.Request.Context(), req); err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, nil)
}

func (h *CrontabRestfulApiHandler) ManualTrigger(r *restful.Request, w *restful.Response) {
	req := crontab.NewManualTriggerRequest(r.PathParameter("id"))
	req.Namespace = namespaceFromToken(r)
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.TriggerUser = tk.UserName
	}

	rec, err := h.svc.ManualTrigger(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, rec)
}

func (h *CrontabRestfulApiHandler) QueryCronRecord(r *restful.Request, w *restful.Response) {
	req := crontab.NewQueryCronRecordRequest()
	if err := binding.Query.Bind(r.Request, req); err != nil {
		response.Failed(w, err)
		return
	}
	if req.Namespace == "" {
		req.Namespace = namespaceFromToken(r)
	}

	set, err := h.svc.QueryCronRecord(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, &CronRecordSet{Total: set.Total, Items: set.Items})
}

func (h *CrontabRestfulApiHandler) DescribeCronRecord(r *restful.Request, w *restful.Response) {
	req := crontab.NewDescribeCronRecordRequest(r.PathParameter("id"))
	req.Namespace = namespaceFromToken(r)

	ins, err := h.svc.DescribeCronRecord(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}
