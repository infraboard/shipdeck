package clusterproxy

import (
	"testing"

	"github.com/infraboard/shipdeck/server/cmdb/facility"
)

// TestNormalizeClusterEndpoint 归一规则是**纯函数** ✓：
// 同一物理集群的**不同写法**必须收敛到同一个身份 ✓（否则多环境共集群仍会互相覆盖 `cluster_ref` ✗）。
//
// 用例里的地址取**真实线上输入** ✓（只读核实：dev/test/prod 的 k8s 设施都是 `https://127.0.0.1:6443` ✓；
// `host`+`port` 落库形态来自 `facility.EffectiveAPIEndpoint` 的既有约定 ✓）。
func TestNormalizeClusterEndpoint(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{"真实线上写法（带 scheme）", "https://127.0.0.1:6443", "127.0.0.1:6443"},
		{"host:port 落库形态（无 scheme）", "127.0.0.1:6443", "127.0.0.1:6443"},
		{"两种写法必须等价", "HTTPS://127.0.0.1:6443/", "127.0.0.1:6443"},
		{"尾斜杠", "https://127.0.0.1:6443/", "127.0.0.1:6443"},
		{"首尾空白", "  https://127.0.0.1:6443  ", "127.0.0.1:6443"},
		{"path 不参与身份", "https://api.k8s.internal:6443/k8s/clusters/c-1", "api.k8s.internal:6443"},
		{"query/fragment 不参与身份", "https://api.k8s.internal:6443?a=1#b", "api.k8s.internal:6443"},
		{"userinfo 不进标签值", "https://admin:secret@api.k8s.internal:6443", "api.k8s.internal:6443"},
		{"大写主机归一", "https://API.K8S.INTERNAL:6443", "api.k8s.internal:6443"},
		{"只有主机名", "https://k8s.internal", "k8s.internal"},
		{"空串", "   ", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := NormalizeClusterEndpoint(tt.in); got != tt.want {
				t.Fatalf("NormalizeClusterEndpoint(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

// TestClusterIdentity 设施 → 物理集群身份 ✓：
// **不同环境、不同设施 Id、地址相同 ⇒ 同一个身份** ✓（这就是 A29 的判据 ✓）。
func TestClusterIdentity(t *testing.T) {
	dev := &facility.Facility{
		Id: "8ce71986-78e0-44ad-834a-823306136ab1", // dev 的 k8s 设施（真实 Id ✓）
		CreateFacilitySpec: facility.CreateFacilitySpec{
			Name:               "docker-desktop-k8s",
			UpdateFacilitySpec: facility.UpdateFacilitySpec{Address: "https://127.0.0.1:6443"},
		},
	}
	prod := &facility.Facility{
		Id: "7997d360-858d-433f-ac78-b64f3fe00931", // prod 的 k8s 设施（真实 Id ✓）
		CreateFacilitySpec: facility.CreateFacilitySpec{
			Name:               "docker-desktop",
			UpdateFacilitySpec: facility.UpdateFacilitySpec{Address: "https://127.0.0.1:6443/"},
		},
	}
	devID, prodID := ClusterIdentity(dev), ClusterIdentity(prod)
	if devID == "" {
		t.Fatal("两个环境都该解析出集群身份")
	}
	if devID != prodID {
		t.Fatalf("同一物理集群必须归一为同一身份：dev=%q prod=%q", devID, prodID)
	}
	if devID != ClusterIdentityPrefix+"127.0.0.1:6443" {
		t.Fatalf("身份值 = %q，want %q", devID, ClusterIdentityPrefix+"127.0.0.1:6443")
	}

	// 换集群（不同地址）⇒ 必须是**另一个**身份 ✓（否则会把探测打到别的集群 ✗）
	other := &facility.Facility{
		CreateFacilitySpec: facility.CreateFacilitySpec{
			UpdateFacilitySpec: facility.UpdateFacilitySpec{Address: "https://10.0.0.9:6443"},
		},
	}
	if ClusterIdentity(other) == devID {
		t.Fatal("不同物理集群不该归一为同一身份")
	}
}

// TestClusterIdentityUsesEffectiveEndpoint 端点取值复用平台既有约定 ✓：
// 没有 `address` 时用 `host:port` ✓（且与 `address` 写法**等价** ✓ —— 同一集群两种落库形态不会分裂身份 ✗）。
func TestClusterIdentityUsesEffectiveEndpoint(t *testing.T) {
	byHostPort := &facility.Facility{
		CreateFacilitySpec: facility.CreateFacilitySpec{
			UpdateFacilitySpec: facility.UpdateFacilitySpec{Host: "127.0.0.1", Port: 6443},
		},
	}
	byAddress := &facility.Facility{
		CreateFacilitySpec: facility.CreateFacilitySpec{
			UpdateFacilitySpec: facility.UpdateFacilitySpec{Address: "https://127.0.0.1:6443"},
		},
	}
	if ClusterIdentity(byHostPort) != ClusterIdentity(byAddress) {
		t.Fatalf("host:port 与 address 两种形态必须同身份：%q vs %q",
			ClusterIdentity(byHostPort), ClusterIdentity(byAddress))
	}
}

// TestClusterIdentityUnknownEndpoint 取不到端点 ⇒ **空身份** ✓（宁可不绑，也不要猜一个 ✗）。
func TestClusterIdentityUnknownEndpoint(t *testing.T) {
	if got := ClusterIdentity(nil); got != "" {
		t.Fatalf("nil 设施应返回空身份，实际 %q", got)
	}
	empty := &facility.Facility{}
	if got := ClusterIdentity(empty); got != "" {
		t.Fatalf("无地址设施应返回空身份，实际 %q", got)
	}
}
