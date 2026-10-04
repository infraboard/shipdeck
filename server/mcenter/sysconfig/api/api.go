package api

import (
	"github.com/infraboard/shipdeck/server/flow/storagegrade"
	storagegradeimpl "github.com/infraboard/shipdeck/server/flow/storagegrade/impl"
	"github.com/infraboard/shipdeck/server/mcenter/permission"
	"github.com/infraboard/shipdeck/server/mcenter/sysconfig"
	"github.com/infraboard/shipdeck/server/mcenter/token"
	"github.com/infraboard/shipdeck/server/mcenter/token/middleware"

	restfulspec "github.com/emicklei/go-restful-openapi/v2"
	"github.com/emicklei/go-restful/v3"
	"github.com/infraboard/mcube/v2/http/restful/response"
	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/ioc/config/gorestful"
)

func init() {
	ioc.Api().Registry(&SysConfigRestfulApiHandler{})
}

type SysConfigRestfulApiHandler struct {
	ioc.ObjectImpl
	svc sysconfig.Service
}

func (h *SysConfigRestfulApiHandler) Name() string {
	return sysconfig.APP_NAME
}

func (h *SysConfigRestfulApiHandler) Init() error {
	h.svc = sysconfig.GetService()
	tags := []string{"系统配置"}
	ws := gorestful.ObjectRouter(h)

	ws.Route(ws.GET("/storage_retention").To(h.GetStorageRetention).
		Doc("获取数据保留策略").
		Notes("获取数据保留策略。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMcenterSysconfigManage)).
		Writes(storagegrade.RetentionConfig{}).
		Returns(200, "OK", storagegrade.RetentionConfig{}))

	ws.Route(ws.PUT("/storage_retention").To(h.UpdateStorageRetention).
		Doc("更新数据保留策略").
		Notes("更新数据保留策略。请求体字段见 Schema；成功返回资源对象。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMcenterSysconfigManage)).
		Reads(storagegrade.RetentionConfig{}).
		Writes(storagegrade.RetentionConfig{}).
		Returns(200, "OK", storagegrade.RetentionConfig{}))

	ws.Route(ws.GET("/storage_retention/stock").To(h.GetStorageStock).
		Doc("当前数据存量").
		Notes("按数据种类与存储等级统计现存条数，以及按当前保留策略已过期、清理时会删除的条数。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMcenterSysconfigManage)).
		Writes(storagegrade.StockReport{}).
		Returns(200, "OK", storagegrade.StockReport{}))

	ws.Route(ws.POST("/storage_retention/purge").To(h.RunStoragePurge).
		Doc("立即按保留策略清理过期数据").
		Notes("请求马上返回。积压多时在后台按单批上限连续删除，直到没有过期数据；结果写入清理记录。已有清理在进行时返回冲突。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMcenterSysconfigManage)).
		Consumes(restful.MIME_JSON).
		Writes(storagegrade.PurgeAccepted{}).
		Returns(200, "OK", storagegrade.PurgeAccepted{}))

	return nil
}

func (h *SysConfigRestfulApiHandler) GetStorageRetention(r *restful.Request, w *restful.Response) {
	cfg, err := h.svc.GetStorageRetention(r.Request.Context())
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, cfg)
}

func (h *SysConfigRestfulApiHandler) UpdateStorageRetention(r *restful.Request, w *restful.Response) {
	req := storagegrade.DefaultRetentionConfig()
	if err := r.ReadEntity(&req); err != nil {
		response.Failed(w, err)
		return
	}
	updateBy := ""
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		updateBy = tk.UserName
	}
	cfg, err := h.svc.UpdateStorageRetention(r.Request.Context(), &req, updateBy)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, cfg)
}

func (h *SysConfigRestfulApiHandler) GetStorageStock(r *restful.Request, w *restful.Response) {
	report, err := storagegrade.CollectStock(r.Request.Context())
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, report)
}

func (h *SysConfigRestfulApiHandler) RunStoragePurge(r *restful.Request, w *restful.Response) {
	operator := "admin"
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil && tk.UserName != "" {
		operator = tk.UserName
	}
	if err := storagegradeimpl.StartPurge(operator); err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, &storagegrade.PurgeAccepted{
		Accepted: true,
		Message:  "已开始清理。数据多时会分批删完，结果记在清理记录",
	})
}
