package clusterproxy

import "testing"

// 这次架构升级的**核心判据** ✓：集群内地址必须由集群内视角判定 ✓
// （本会话 502 的根因就是"平台用自己的网卡去判集群内地址" ✗）。
func TestClassifyAddress(t *testing.T) {
	cases := []struct {
		addr string
		want AddressKind
	}{
		// 集群内（推荐形态 ✓）
		{"demo-shop-web-prod-gray.default:80", AddressClusterInternal},
		{"demo-shop-web-prod-serving.default.svc:80", AddressClusterInternal},
		{"demo-payment-prod-gray.default.svc.cluster.local:8080", AddressClusterInternal},
		{"10.104.83.63:80", AddressClusterInternal},
		{"172.16.5.9:8080", AddressClusterInternal},
		{"192.168.1.10:80", AddressClusterInternal},
		// 集群外（平台本机可判 ✓）
		{"host.docker.internal:30106", AddressExternal},
		{"127.0.0.1:30106", AddressExternal},
		{"api.example.com:443", AddressExternal},
		{"172.32.0.1:80", AddressExternal}, // 172.32 不在 16-31 ⇒ 外部 ✓
	}
	for _, c := range cases {
		got, err := ClassifyAddress(c.addr)
		if err != nil {
			t.Fatalf("%s: 不该报错：%v", c.addr, err)
		}
		if got != c.want {
			t.Errorf("%s: 期望 %v，得到 %v", c.addr, c.want, got)
		}
	}
	// 空地址/缺端口 ⇒ 明确报错（不猜 ✓）
	for _, bad := range []string{"", "abc", "host:", ":80"} {
		if _, err := ClassifyAddress(bad); err == nil {
			t.Errorf("%q 应报错", bad)
		}
	}
}

// ClassifyEndpoint 必须先去 scheme/path，再做与 ClassifyAddress 相同的判定 ✓
// （真实坑：带 scheme 的 `http://10.104.83.63:80` 直接喂给 ClassifyAddress 会被误判为集群外 ✗）。
func TestClassifyEndpoint(t *testing.T) {
	cases := []struct {
		endpoint string
		want     AddressKind
	}{
		{"http://apisix.shipdeck-gateway.svc:9180", AddressClusterInternal},
		{"apisix.shipdeck-gateway.svc:9180", AddressClusterInternal},
		{"http://10.104.83.63:9180/apisix/admin", AddressClusterInternal},
		{"http://127.0.0.1:29180", AddressExternal},
		{"http://host.docker.internal:29180", AddressExternal},
	}
	for _, c := range cases {
		got, err := ClassifyEndpoint(c.endpoint)
		if err != nil {
			t.Fatalf("%s: 不该报错：%v", c.endpoint, err)
		}
		if got != c.want {
			t.Errorf("%s: 期望 %v，得到 %v", c.endpoint, c.want, got)
		}
	}
}

func TestSplitHostPort(t *testing.T) {
	h, p, err := SplitHostPort("Demo.Example.COM:8080")
	if err != nil || h != "demo.example.com" || p != "8080" {
		t.Fatalf("拆分/归一化失败: %q %q %v", h, p, err)
	}
}
