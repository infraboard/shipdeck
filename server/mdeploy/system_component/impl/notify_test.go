package impl

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
)

// 未配置 webhook 时必须是**安全空操作**：不能因为没配告警就把安装流程搞坏。
func TestNotifyNoopWhenUnconfigured(t *testing.T) {
	n := newNotifier("", "", 0)
	if n.enabled() {
		t.Fatal("空地址应视为未启用")
	}
	if err := n.Notify(context.Background(), NotifyMessage{Title: "x"}); err != nil {
		t.Fatalf("未启用时不应报错: %v", err)
	}
}

// 真实投递：起一个本地 HTTP 服务，断言收到的报文内容与去重行为。
//
// 这是"告警到底有没有发出去"的**唯一可信验证** —— 只看日志说"已发送"没有意义。
func TestNotifyPostsPayloadAndDedupes(t *testing.T) {
	var count int64
	var mu sync.Mutex
	var got []NotifyMessage

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt64(&count, 1)
		var msg NotifyMessage
		_ = json.NewDecoder(r.Body).Decode(&msg)
		mu.Lock()
		got = append(got, msg)
		mu.Unlock()
		// 鉴权头要带上，接收端才能识别来源
		if r.Header.Get("X-ShipDeck-Token") != "tok-1" {
			t.Errorf("缺少鉴权头: %v", r.Header)
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	n := newNotifier(srv.URL, "tok-1", 0)
	msg := NotifyMessage{
		ComponentId: "apisix-gateway",
		Namespace:   "system",
		Title:       "系统组件版本落后",
		Message:     "已安装内容与平台当前不一致",
		DedupeKey:   "drift|apisix-gateway|system|old|new",
	}
	if err := n.Notify(context.Background(), msg); err != nil {
		t.Fatalf("发送失败: %v", err)
	}
	// 同一去重键：窗口内不应再发（巡检每周期都跑，不去重会把告警刷爆）
	if err := n.Notify(context.Background(), msg); err != nil {
		t.Fatalf("第二次发送失败: %v", err)
	}
	if got := atomic.LoadInt64(&count); got != 1 {
		t.Fatalf("同一去重键应只发 1 次，实际 %d 次", got)
	}

	// 换一个去重键（例如平台又升级了）→ 必须能再发
	msg.DedupeKey = "drift|apisix-gateway|system|old|newer"
	if err := n.Notify(context.Background(), msg); err != nil {
		t.Fatalf("发送失败: %v", err)
	}
	if got := atomic.LoadInt64(&count); got != 2 {
		t.Fatalf("不同去重键应能再发，实际 %d 次", got)
	}

	mu.Lock()
	defer mu.Unlock()
	if len(got) == 0 {
		t.Fatal("没有收到任何报文")
	}
	first := got[0]
	if first.Level != NotifyLevelWarning {
		t.Fatalf("未指定等级应默认 warning，got %q", first.Level)
	}
	if first.At == "" {
		t.Fatal("应带上时间戳（接收端要按时间排序/归档）")
	}
	if first.ComponentId != "apisix-gateway" || first.Title == "" || first.Message == "" {
		t.Fatalf("报文缺少关键信息: %+v", first)
	}
}

// webhook 返回非 2xx 时必须报错（否则"发了但没送到"会被静默吞掉）。
func TestNotifyReportsNon2xx(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()
	n := newNotifier(srv.URL, "", 0)
	if err := n.Notify(context.Background(), NotifyMessage{Title: "x", DedupeKey: "k"}); err == nil {
		t.Fatal("非 2xx 应当报错")
	}
}
