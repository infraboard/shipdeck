package api

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/infraboard/shipdeck/server/mcenter/permission"
	"github.com/infraboard/shipdeck/server/mcenter/token"
	"github.com/infraboard/shipdeck/server/mcenter/token/middleware"
	instanceops "github.com/infraboard/shipdeck/server/mdeploy/instance_ops"

	restfulspec "github.com/emicklei/go-restful-openapi/v2"
	"github.com/emicklei/go-restful/v3"
	"github.com/gorilla/websocket"
	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/http/restful/response"
	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/ioc/config/application"
	"github.com/infraboard/mcube/v2/ioc/config/gorestful"
	"github.com/infraboard/mcube/v2/ioc/config/log"
	"github.com/rs/zerolog"
	"k8s.io/client-go/tools/remotecommand"
)

func init() {
	ioc.Api().Registry(&InstanceOpsWSHandler{})
}

var wsUpgrader = websocket.Upgrader{
	HandshakeTimeout:  30 * time.Second,
	ReadBufferSize:    8192,
	WriteBufferSize:   8192,
	EnableCompression: true,
	CheckOrigin:       func(r *http.Request) bool { return true },
}

type InstanceOpsWSHandler struct {
	ioc.ObjectImpl
	svc instanceops.Service
	log *zerolog.Logger
}

func (h *InstanceOpsWSHandler) Name() string { return "instance_ops_ws" }

func (h *InstanceOpsWSHandler) Meta() ioc.ObjectMeta {
	meta := ioc.DefaultObjectMeta()
	meta.CustomPathPrefix = "/ws/" + application.Get().GetAppName() + "/v1/instance_ops"
	return meta
}

func (h *InstanceOpsWSHandler) Init() error {
	h.svc = instanceops.GetService()
	h.log = log.Sub(h.Name())
	tags := []string{"实例运维"}
	ws := gorestful.ObjectRouter(h)
	ws.Route(ws.GET("/instance/{id}/logs").To(h.StreamLogs).
		Doc("实例日志 WebSocket").
		Notes("升级为 WebSocket 后持续推送实例容器日志。Query：tail（默认 200）、follow（默认 true）。需登录会话；默认不对 API Key 开放。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployInstanceOpsRead)).
		Param(restful.PathParameter("id", "服务实例 Id").DataType("string")).
		Param(restful.QueryParameter("tail", "起始拉取的尾部行数，默认 200").DataType("integer")).
		Param(restful.QueryParameter("follow", "是否持续跟随，默认 true；传 false 关闭").DataType("string")))
	ws.Route(ws.GET("/instance/{id}/exec").To(h.ExecShell).
		Doc("实例终端 WebSocket").
		Notes("升级为 WebSocket 后进入实例交互式 Shell。需登录会话并具备实例运维执行权限；默认不对 API Key 开放。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployInstanceOpsExecute)).
		Param(restful.PathParameter("id", "服务实例 Id").DataType("string")))
	return nil
}

func (h *InstanceOpsWSHandler) authRequest(r *http.Request) (context.Context, error) {
	tkStr := token.GetAccessTokenFromHTTP(r)
	if tkStr == "" {
		return nil, exception.NewUnauthorized("请先登录")
	}
	tk, err := token.GetService().ValiateToken(r.Context(), token.NewValiateTokenRequest(tkStr))
	if err != nil {
		return nil, err
	}
	ctx := context.WithValue(r.Context(), token.CTX_TOKEN_KEY, tk)
	return ctx, nil
}

func (h *InstanceOpsWSHandler) StreamLogs(r *restful.Request, w *restful.Response) {
	ctx, err := h.authRequest(r.Request)
	if err != nil {
		response.Failed(w, err)
		return
	}
	tail := int64(200)
	if v := r.QueryParameter("tail"); v != "" {
		if n, err := strconv.ParseInt(v, 10, 64); err == nil && n > 0 {
			tail = n
		}
	}
	follow := r.QueryParameter("follow") != "false"
	req := &instanceops.OpenInstanceLogsRequest{
		ServiceInstanceId: r.PathParameter("id"),
		TailLines:         tail,
		Follow:            follow,
	}
	if tk := token.GetTokenFromCtx(ctx); tk != nil {
		req.Namespace = tk.CurrentNamespace()
	}

	conn, err := wsUpgrader.Upgrade(w, r.Request, nil)
	if err != nil {
		h.log.Error().Err(err).Msg("upgrade logs websocket failed")
		return
	}
	defer conn.Close()

	stream, err := h.svc.OpenInstanceLogs(ctx, req)
	if err != nil {
		_ = conn.WriteMessage(websocket.TextMessage, []byte("ERROR: "+err.Error()))
		return
	}
	defer stream.Close()

	buf := make([]byte, 4096)
	for {
		n, readErr := stream.Read(buf)
		if n > 0 {
			if werr := conn.WriteMessage(websocket.BinaryMessage, buf[:n]); werr != nil {
				return
			}
		}
		if readErr != nil {
			if readErr != io.EOF {
				_ = conn.WriteMessage(websocket.TextMessage, []byte("ERROR: "+readErr.Error()))
			}
			return
		}
	}
}

type resizeMsg struct {
	Type   string `json:"type"`
	Cols   uint16 `json:"cols"`
	Rows   uint16 `json:"rows"`
	Width  uint16 `json:"width"`
	Height uint16 `json:"height"`
}

type wsSizeQueue struct {
	ch chan remotecommand.TerminalSize
}

func newWSSizeQueue() *wsSizeQueue {
	return &wsSizeQueue{ch: make(chan remotecommand.TerminalSize, 1)}
}

func (q *wsSizeQueue) Next() *remotecommand.TerminalSize {
	s, ok := <-q.ch
	if !ok {
		return nil
	}
	return &s
}

func (q *wsSizeQueue) Push(cols, rows uint16) {
	if cols == 0 || rows == 0 {
		return
	}
	select {
	case q.ch <- remotecommand.TerminalSize{Width: cols, Height: rows}:
	default:
	}
}

func (q *wsSizeQueue) Close() { close(q.ch) }

type wsStream struct {
	conn *websocket.Conn
	mu   sync.Mutex
}

func (s *wsStream) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.conn.WriteMessage(websocket.BinaryMessage, p); err != nil {
		return 0, err
	}
	return len(p), nil
}

type wsReader struct {
	conn     *websocket.Conn
	buf      []byte
	sizeQ    *wsSizeQueue
	onResize func(cols, rows uint16)
}

func (r *wsReader) Read(p []byte) (int, error) {
	for len(r.buf) == 0 {
		_, msg, err := r.conn.ReadMessage()
		if err != nil {
			return 0, err
		}
		if len(msg) > 0 && msg[0] == '{' {
			var m resizeMsg
			if json.Unmarshal(msg, &m) == nil && m.Type == "resize" {
				cols, rows := m.Cols, m.Rows
				if cols == 0 {
					cols = m.Width
				}
				if rows == 0 {
					rows = m.Height
				}
				r.sizeQ.Push(cols, rows)
				if r.onResize != nil {
					r.onResize(cols, rows)
				}
				continue
			}
		}
		r.buf = msg
	}
	n := copy(p, r.buf)
	r.buf = r.buf[n:]
	return n, nil
}

func (h *InstanceOpsWSHandler) ExecShell(r *restful.Request, w *restful.Response) {
	ctx, err := h.authRequest(r.Request)
	if err != nil {
		response.Failed(w, err)
		return
	}
	req := &instanceops.ExecInstanceRequest{ServiceInstanceId: r.PathParameter("id")}
	if tk := token.GetTokenFromCtx(ctx); tk != nil {
		req.Namespace = tk.CurrentNamespace()
	}

	conn, err := wsUpgrader.Upgrade(w, r.Request, nil)
	if err != nil {
		h.log.Error().Err(err).Msg("upgrade exec websocket failed")
		return
	}
	defer conn.Close()

	sizeQ := newWSSizeQueue()
	defer sizeQ.Close()
	reader := &wsReader{conn: conn, sizeQ: sizeQ}
	out := &wsStream{conn: conn}

	req.Stdin = reader
	req.Stdout = out
	req.Stderr = out
	req.SizeQueue = sizeQ

	if err := h.svc.ExecInstance(ctx, req); err != nil {
		_ = conn.WriteMessage(websocket.TextMessage, []byte("ERROR: "+err.Error()))
	}
}
