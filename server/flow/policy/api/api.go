package api

import (
	"github.com/infraboard/shipdeck/server/flow/policy"
	"github.com/infraboard/shipdeck/server/mcenter/permission"
	"github.com/infraboard/shipdeck/server/mcenter/token/middleware"

	restfulspec "github.com/emicklei/go-restful-openapi/v2"
	"github.com/emicklei/go-restful/v3"
	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/ioc/config/gorestful"
)

func init() {
	ioc.Api().Registry(&PolicyRestfulApiHandler{})
}

type PolicyRestfulApiHandler struct {
	ioc.ObjectImpl
	svc policy.Service
}

func (h *PolicyRestfulApiHandler) Name() string { return policy.APP_NAME }

func (h *PolicyRestfulApiHandler) Init() error {
	h.svc = policy.GetService()
	tags := []string{"DevSecOps 策略"}
	ws := gorestful.ObjectRouter(h)

	ws.Route(ws.GET("/policy-bundles").To(h.QueryPolicyBundles).
		Doc("策略包列表").
		Notes("列出当前空间的策略包版本；draft 可编辑，active 才参与评估。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowArtifactRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.QueryParameter("limit", "最多返回条数").DataType("integer")).
		Writes(policy.PolicyBundleSet{}).
		Returns(200, "OK", policy.PolicyBundleSet{}))

	ws.Route(ws.POST("/policy-bundles").To(h.CreatePolicyBundle).
		Doc("创建策略包版本").
		Notes("创建 draft 策略包。规则使用 expr 表达式（输入包含 action 与 input），effect 支持 allow|warn|deny|needs_approval；不自动激活。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMcenterNamespaceManage)).
		Metadata(middleware.RequiredAudit(true)).
		Reads(policy.CreatePolicyBundleRequest{}).
		Writes(policy.PolicyBundle{}).
		Returns(200, "OK", policy.PolicyBundle{}))

	ws.Route(ws.POST("/policy-bundles/{id}/activate").To(h.ActivatePolicyBundle).
		Doc("启用策略包版本").
		Notes("把指定版本置为当前空间唯一 active 策略包；旧 active 版本自动 retired。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMcenterNamespaceManage)).
		Metadata(middleware.RequiredAudit(true)).
		Param(restful.PathParameter("id", "策略包 Id")).
		Writes(policy.PolicyBundle{}).
		Returns(200, "OK", policy.PolicyBundle{}))

	ws.Route(ws.GET("/decisions").To(h.QueryPolicyDecisions).
		Doc("策略决策日志").
		Notes("查询当前空间的策略评估决策日志（只追加）。可按 action 过滤，按评估时间倒序。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowArtifactRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.QueryParameter("action", "按 action 过滤").DataType("string")).
		Param(restful.QueryParameter("limit", "最多返回条数").DataType("integer")).
		Writes(policy.PolicyDecisionSet{}).
		Returns(200, "OK", policy.PolicyDecisionSet{}))

	ws.Route(ws.POST("/evaluate").To(h.EvaluatePolicy).
		Doc("统一策略评估（预演入口）").
		Notes("按当前空间 active 策略包对 action + input 求值，写入只追加决策日志（bundle 摘要、输入摘要、结果、命中规则）。没有 active 策略时默认 allow 并在 message 说明。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermFlowArtifactRead)).
		Metadata(middleware.OpenAPI(true)).
		Reads(policy.EvaluatePolicyRequest{}).
		Writes(policy.PolicyDecision{}).
		Returns(200, "OK", policy.PolicyDecision{}))

	return nil
}
