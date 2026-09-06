package api

import (
	"context"
	"github.com/infraboard/shipdeck/server/flow/agent"
	"net/http"
	"strings"
	"time"

	"github.com/emicklei/go-restful/v3"
	"github.com/gorilla/websocket"
	"github.com/infraboard/mcube/v2/http/restful/response"
)

var (
	upgrader = websocket.Upgrader{
		HandshakeTimeout:  60 * time.Second,
		ReadBufferSize:    8192,
		WriteBufferSize:   8192,
		EnableCompression: true,
		CheckOrigin: func(r *http.Request) bool {
			// Agent 不是浏览器；带 Origin 的请求一律拒绝。
			return r.Header.Get("Origin") == ""
		},
	}
)

// 从请求头构建 Agent 注册信息
func buildAgentRegistryRequest(r *restful.Request) *agent.AgentRegistryRequest {
	req := agent.NewAgentRegistryRequest()
	req.AgentId = r.Request.Header.Get(agent.HEADER_AGENT_ID)
	req.AgentKey = r.Request.Header.Get(agent.HEADER_AGENT_KEY)
	req.HostName = r.Request.Header.Get(agent.HEADER_AGENT_HOSTNAME)
	req.Address = r.Request.Header.Get(agent.HEADER_AGENT_ADDRESS)
	req.GitTag = r.Request.Header.Get(agent.HEADER_AGENT_GIT_TAG)
	req.GitCommit = r.Request.Header.Get(agent.HEADER_AGENT_GIT_COMMIT)
	req.GitBranch = r.Request.Header.Get(agent.HEADER_AGENT_GIT_BRANCH)
	req.BuildTime = r.Request.Header.Get(agent.HEADER_AGENT_BUILD_TIME)
	req.EncKid = strings.TrimSpace(r.Request.Header.Get(agent.HEADER_AGENT_ENC_KID))
	req.EncReady = strings.EqualFold(strings.TrimSpace(r.Request.Header.Get(agent.HEADER_AGENT_ENC_READY)), "true") ||
		r.Request.Header.Get(agent.HEADER_AGENT_ENC_READY) == "1"
	req.ProtoVer = parseHandshakeProto(r.Request.Header.Get(agent.HEADER_AGENT_PROTO_VER))
	return req
}

func parseHandshakeProto(raw string) int {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return 0
	}
	n := 0
	for _, c := range raw {
		if c < '0' || c > '9' {
			return -1
		}
		n = n*10 + int(c-'0')
	}
	return n
}

func (h *RegistryHandler) Registry(r *restful.Request, w *restful.Response) {
	req := buildAgentRegistryRequest(r)
	if req.ProtoVer < 0 {
		response.Failed(w, agent.AsAPIException(agent.NewError(agent.CodeProtoUnsupported, "invalid proto_ver")))
		return
	}
	if agent.GetRegister().IsGatewayDraining() {
		response.Failed(w, agent.AsAPIException(agent.NewError(agent.CodeGWDraining, "gateway draining")))
		return
	}

	ws, err := upgrader.Upgrade(w, r.Request, nil)
	if err != nil {
		response.Failed(w, err)
		return
	}

	// 注册Agent
	req.SetWebSocketConn(ws)
	h.log.Info().Msgf("agent %s registry start ...", req.AgentId)
	conn, err := agent.GetRegister().RegisterAgent(r.Request.Context(), req)
	if err != nil {
		ws.Close()
		h.log.Error().Msgf("agent %s registry failed: %s", req.AgentId, err)
		ws.WriteControl(websocket.CloseMessage, []byte(err.Error()), time.Now().Add(time.Second*5))
		return
	}
	h.log.Info().Msgf("agent %s[%s] registry success", conn.Agent.Name, conn.Agent.Id)

	// WebSocket 连接在独立 goroutine 中维护，避免阻塞 HTTP handler 导致 Shutdown 无法完成
	go h.watchConnection(conn, ws)
}

func (h *RegistryHandler) watchConnection(conn *agent.Connection, ws *websocket.Conn) {
	ctx := agent.GetRegister().ShutdownContext()
	// 监听关闭 - 使用独立的 context 确保断开时数据库状态能正确更新
	defer func() {
		h.log.Info().Msgf("agent %s[%s] connection closed", conn.Agent.Name, conn.Agent.Id)
		closeCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		err := agent.GetRegister().CloseConnection(closeCtx, agent.NewCloseConnectionRequest(conn.Agent.Id))
		if err != nil {
			h.log.Error().Msgf("close agent %s[%s] connection error: %s", conn.Agent.Name, conn.Agent.Id, err)
		} else {
			h.log.Info().Msgf("agent %s[%s] session removed", conn.Agent.Name, conn.Agent.Id)
		}
	}()

	// 心跳处理
	ws.SetPingHandler(func(message string) error {
		h.log.Debug().Msgf("agent %s[%s] ping: %s", conn.Agent.Name, conn.Agent.Id, message)
		err := ws.WriteControl(websocket.PongMessage, []byte(message), time.Now().Add(5*time.Second))
		if err != nil {
			h.log.Error().Msgf("agent %s[%s] 回复Pong失败: %s", conn.Agent.Name, conn.Agent.Id, err)
			return err
		}
		h.log.Debug().Msgf("agent %s[%s] 已回复Pong: %s", conn.Agent.Name, conn.Agent.Id, message)

		go func() {
			_, err := agent.GetRegister().HeartbeatReport(ctx, agent.NewHeartbeatReportRequest(conn.Agent.Id))
			if err != nil {
				h.log.Error().Msgf("agent %s[%s] heartbeat report error: %s", conn.Agent.Name, conn.Agent.Id, err)
				return
			}
			h.log.Debug().Msgf("agent %s[%s] heartbeat report success", conn.Agent.Name, conn.Agent.Id)
		}()
		return nil
	})

	select {
	case err := <-conn.GetErrorChan():
		h.log.Info().Str("agent_id", conn.Agent.Id).Str("agent_name", conn.Agent.Name).Err(err).Msg("Agent 连接错误，断开连接")
	case <-ctx.Done():
		h.log.Info().Str("agent_id", conn.Agent.Id).Str("agent_name", conn.Agent.Name).Msg("服务关闭，断开Agent连接")
	}
}
