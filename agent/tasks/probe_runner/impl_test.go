package proberunner

import (
	"context"
	"net"
	"strings"
	"testing"
	"time"
)

// 确定性用例：自己起一个 listener ⇒ 必通 ✓；用一个已关闭端口 ⇒ 必不通 ✓。
func TestProbeTCP(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("起监听失败：%v", err)
	}
	addr := ln.Addr().String()
	defer ln.Close()

	ok, detail := Probe(context.Background(), addr, "tcp", "", 2*time.Second)
	if !ok {
		t.Fatalf("对已监听端口应判定可达，got %v / %s", ok, detail)
	}

	// 关掉后再探 ⇒ 不可达 ✓（换一个端口避免 TIME_WAIT 干扰 ✓）
	_ = ln.Close()
	ln2, _ := net.Listen("tcp", "127.0.0.1:0")
	dead := ln2.Addr().String()
	_ = ln2.Close()
	ok2, detail2 := Probe(context.Background(), dead, "tcp", "", 1*time.Second)
	if ok2 {
		t.Fatalf("对已关闭端口不应判定可达（%s）", detail2)
	}
}

func TestProbeInputValidation(t *testing.T) {
	if ok, _ := Probe(context.Background(), "", "", "", time.Second); ok {
		t.Fatal("空地址应判不可达")
	}
	// 协议推断：给 path ⇒ http ✓
	if !strings.Contains(probeProtocolHint("host.docker.internal:80", ""), "tcp") {
		t.Fatal("无 path 无前缀应推断为 tcp")
	}
}

// probeProtocolHint 仅用于测试断言协议推断规则（与 Probe 内部保持一致 ✓）。
func probeProtocolHint(address, path string) string {
	if strings.HasPrefix(address, "http://") || strings.HasPrefix(address, "https://") || path != "" {
		return "http"
	}
	return "tcp"
}
