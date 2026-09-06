package connect

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/infraboard/shipdeck/server/flow/agent"
	"github.com/infraboard/shipdeck/server/flow/agent/protocol"

	"github.com/gorilla/websocket"
	"github.com/rs/zerolog"
)

func TestSendDumpOverWebsocketContainsExecuting(t *testing.T) {
	got := make(chan []string, 2)
	up := websocket.Upgrader{CheckOrigin: func(*http.Request) bool { return true }}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := up.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		defer conn.Close()
		_, data, err := conn.ReadMessage()
		if err != nil {
			return
		}
		msg, err := protocol.DecodeMessage(data)
		if err != nil || msg.GetMessageType() != protocol.MSG_TYPE_DUMP {
			got <- nil
			return
		}
		var dump agent.DumpMessage
		if err := msg.GetJSONBody(&dump); err != nil {
			got <- nil
			return
		}
		got <- dump.TaskIDs
	}))
	t.Cleanup(srv.Close)

	wsURL := "ws" + strings.TrimPrefix(srv.URL, "http")
	dial := func() *websocket.Conn {
		t.Helper()
		conn, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
		if err != nil {
			t.Fatal(err)
		}
		return conn
	}

	l := zerolog.Nop()
	c := &Client{log: &l}
	if err := c.claimExecuting("t-ws", "docker_runner"); err != nil {
		t.Fatal(err)
	}

	send := func() []string {
		t.Helper()
		conn := dial()
		c.mu.Lock()
		c.conn = conn
		c.isConnected = true
		c.mu.Unlock()
		c.afterConnected()
		select {
		case ids := <-got:
			_ = conn.Close()
			return ids
		case <-time.After(2 * time.Second):
			_ = conn.Close()
			t.Fatal("Dump 未到达")
			return nil
		}
	}

	first := send()
	found := false
	for _, id := range first {
		if id == "t-ws" {
			found = true
		}
	}
	if !found {
		t.Fatalf("第一次连接 Dump 必须含 executing, got %v", first)
	}

	second := send()
	found = false
	for _, id := range second {
		if id == "t-ws" {
			found = true
		}
	}
	if !found {
		t.Fatalf("断开再连 Dump 必须再报同一 task_id, got %v", second)
	}
}
