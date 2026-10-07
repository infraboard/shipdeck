// Package api 暴露对账结果：**把"平台知道的原因"变成可查询的结论** ✗→✓。
//
// 本会话的痛点：真实原因散落在日志/DB/网关三处，用户为此连问三次 ✗。
// 这里只做一件事：把 `reconcile.Store` 里的最近一次结果读出来（只读、幂等）。
package api

import (
	"time"

	"github.com/infraboard/shipdeck/server/mcenter/permission"
	"github.com/infraboard/shipdeck/server/mcenter/token/middleware"
	"github.com/infraboard/shipdeck/server/mdeploy/reconcile"

	restfulspec "github.com/emicklei/go-restful-openapi/v2"
	"github.com/emicklei/go-restful/v3"
	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/ioc/config/gorestful"
	"strings"
)

func init() {
	ioc.Api().Registry(&ReconcileRestfulApiHandler{})
}

type ReconcileRestfulApiHandler struct {
	ioc.ObjectImpl
}

func (h *ReconcileRestfulApiHandler) Name() string { return "reconcile" }

func (h *ReconcileRestfulApiHandler) Init() error {
	tags := []string{"平台对账"}
	ws := gorestful.ObjectRouter(h)

	ws.Route(ws.POST("/converge").To(h.Converge).
		Doc("执行一键修复").
		Notes("对实现了收敛器的对账项执行修复（当前：发布槽的暴露方式与 gateway_ref），"+
			"并把修正**应用到集群**。只修有确定性依据的缺口；"+
			"「疑似」缺口不自动修（数据源可能过期，自动修会把好槽改坏）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployReleaseWrite)).
		Metadata(middleware.OpenAPI(true)))

	ws.Route(ws.GET("/readiness").To(h.GetReadiness).
		Doc("就绪度总览").
		Notes("只读：返回各资源类型最近一次对账的缺口。判据区分「致命」与「疑似」，"+
			"并单独给出「未能确认」数量（避免把基础设施抖动误读成资源坏了）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployReleaseRead)).
		Metadata(middleware.OpenAPI(true)))
	return nil
}

func (h *ReconcileRestfulApiHandler) GetReadiness(r *restful.Request, w *restful.Response) {
	store := reconcile.DefaultStore()
	// 判定统一走领域函数（**空结果/过期 ⇒ 未知，不代表就绪** ✗ —— 阶段 2 复盘修正）
	// 自检一律取**周期任务写入的快照** ✓（避免在请求路径里对自己发请求 ✗）；
	// 快照还没生成时退回实时注册检查 ✓（轻量、无 IO ✓）。
	snap := store.SelfCheck()
	missing := snap.MissingAPIs
	if snap.At.IsZero() {
		missing = reconcile.MissingAPIs()
	}
	out := reconcile.EvaluateReadinessWithSelfCheck(
		store.Snapshot(), store.LastRunAt, time.Now(), reconcile.DefaultStaleAfter, missing)
	out.SmokeOK = len(snap.SmokeFailed) == 0
	out.SmokeFailed = snap.SmokeFailed
	out.SelfCheckAt = snap.At
	if !out.SmokeOK {
		out.Ready = false
		out.Note = "关键路由冒烟未通过：" + strings.Join(snap.SmokeFailed, "；")
	}
	writeSuccess(w, out)
}

// ConvergeResponse 一键修复结果。
type ConvergeResponse struct {
	// Outcomes 各对账器的收敛结果 —— **含框架强制复核**（缺口是否真的减少 ✓）
	Outcomes map[string]reconcile.ConvergeOutcome `json:"outcomes"`
}

// Converge 执行一键修复（幂等：已就绪的项不会被动）。
func (h *ReconcileRestfulApiHandler) Converge(r *restful.Request, w *restful.Response) {
	writeSuccess(w, ConvergeResponse{Outcomes: reconcile.ConvergeAll(r.Request.Context())})
}
