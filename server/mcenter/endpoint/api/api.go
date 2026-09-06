package api

import (
	"context"
	"github.com/infraboard/shipdeck/server/mcenter/endpoint"
	"github.com/infraboard/shipdeck/server/mcenter/permission"
	"github.com/infraboard/shipdeck/server/mcenter/token/middleware"

	restfulspec "github.com/emicklei/go-restful-openapi/v2"
	"github.com/emicklei/go-restful/v3"
	"github.com/infraboard/mcube/v2/http/restful/response"
	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/ioc/config/gorestful"
	"github.com/infraboard/mcube/v2/ioc/config/log"
	"github.com/rs/zerolog"
)

func init() {
	ioc.Api().Registry(&EndpointRestfulApiHandler{})
}

// EndpointRestfulApiHandler 提供 API 目录查询，并在全部路由注册后同步 endpoints。
type EndpointRestfulApiHandler struct {
	ioc.ObjectImpl
	svc endpoint.Service
	log *zerolog.Logger
}

func (h *EndpointRestfulApiHandler) Name() string { return "endpoint" }

// Priority 低于其它 API，确保扫描时路由已齐全。
func (h *EndpointRestfulApiHandler) Priority() int { return -1000 }

func (h *EndpointRestfulApiHandler) Init() error {
	h.svc = endpoint.GetService()
	h.log = log.Sub(h.Name())

	tags := []string{"API 目录"}
	ws := gorestful.ObjectRouter(h)
	ws.Route(ws.GET("").To(h.QueryEndpoint).
		Doc("已注册 API 列表").
		Notes("已注册 API 列表。支持分页与筛选（见 Query 参数）。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMcenterEndpointRead)).
		Returns(200, "OK", nil))

	return h.registryFromRouter(context.Background())
}

func (h *EndpointRestfulApiHandler) registryFromRouter(ctx context.Context) error {
	entries := endpoint.NewEntryFromRestfulContainer(gorestful.RootRouter())
	if len(entries) == 0 {
		h.log.Warn().Msg("no routes found for endpoint registry")
		return nil
	}
	set, err := h.svc.RegistryEndpoint(ctx, endpoint.NewRegistryEndpointRequest().AddItem(entries...))
	if err != nil {
		return err
	}
	h.log.Info().Int("count", len(set.Items)).Msg("endpoints registered")
	return nil
}

func (h *EndpointRestfulApiHandler) QueryEndpoint(r *restful.Request, w *restful.Response) {
	req := endpoint.NewQueryEndpointRequest()
	if v := r.QueryParameter("service"); v != "" {
		req.WithService(v)
	}
	set, err := h.svc.QueryEndpoint(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, set)
}
