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

	ws.Route(ws.POST("/storage_retention/purge").To(h.RunStoragePurge).
		Doc("立即执行一轮数据保留清理").
		Notes("立即执行一轮数据保留清理。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMcenterSysconfigManage)).
		Writes(storagegrade.PurgeResult{}).
		Returns(200, "OK", storagegrade.PurgeResult{}))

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

func (h *SysConfigRestfulApiHandler) RunStoragePurge(r *restful.Request, w *restful.Response) {
	operator := "admin"
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil && tk.UserName != "" {
		operator = tk.UserName
	}
	res, err := storagegradeimpl.PurgeOnce(r.Request.Context(), operator)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, res)
}
