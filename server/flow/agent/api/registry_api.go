package api

import (
	"github.com/infraboard/shipdeck/server/flow/agent"
	"fmt"

	restfulspec "github.com/emicklei/go-restful-openapi/v2"
	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/ioc/config/application"
	"github.com/infraboard/mcube/v2/ioc/config/gorestful"
	"github.com/infraboard/mcube/v2/ioc/config/log"
	"github.com/rs/zerolog"
)

func init() {
	ioc.Api().Registry(&RegistryHandler{})
}

type RegistryHandler struct {
	ioc.ObjectImpl

	svc agent.Service
	log *zerolog.Logger
}

func (h *RegistryHandler) Name() string {
	return "websocket_agents"
}

// 普通restful 管理接口:   /api/devops-server/v1/agents
// 指定websocket 连接路由: /ws/devops-server/v1/agents
// 方便通过nginx反向代理到不同的端口
// func (h *RegistryHandler) ApiPath() string {
// 	return fmt.Sprintf("ws/%s/v1/%s", application.Get().GetAppName(), "agents")
// }

func (h *RegistryHandler) Meta() ioc.ObjectMeta {
	meta := ioc.DefaultObjectMeta()
	meta.CustomPathPrefix = fmt.Sprintf("/ws/%s/v1/%s", application.Get().GetAppName(), "agents")
	return meta
}

func (h *RegistryHandler) Init() error {
	h.svc = agent.GetService()
	h.log = log.Sub(h.Name())

	tags := []string{"Agent注册管理(Websocket)"}
	ws := gorestful.ObjectRouter(h)

	// 角色管理
	ws.Route(ws.GET("").To(h.Registry).
		Doc("Agent注册").
		Notes("Agent注册。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Writes("").
		Returns(200, "OK", ""))
	return nil
}
