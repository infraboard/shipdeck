package impl

import (
	"context"
	"fmt"
	"testing"

	"github.com/infraboard/shipdeck/server/pkg/clusterproxy"
)

// 隧道作用域必须按**物理集群身份**归并，而不是按环境 id。
//
// 为什么这条要有用例守着（2026-10-08 实测 ✓）：一套物理网关会被 dev/test/prod
// **各登记一条**设施（平台把设施绑在环境上）。共集群的多个环境若各建一条隧道，
// 就会抢同一组本机端口 ⇒ 第二个环境 `address already in use` ⇒ 设施登记不上
// （表现为"网关入口停在环境内 DNS、不可达"）。
func TestTunnelScopeMergesCoLocatedEnvironments(t *testing.T) {
	restore := clusterproxy.ResolveClusterIDFunc
	defer func() { clusterproxy.ResolveClusterIDFunc = restore }()

	// 三个环境共集群（本地 k8s：docker-desktop）⇒ 必须落在**同一个**作用域。
	clusterproxy.ResolveClusterIDFunc = func(context.Context, string) (string, error) {
		return "k8s:127.0.0.1:6443", nil
	}
	ctx := context.Background()
	dev, prod := tunnelScope(ctx, "env-dev"), tunnelScope(ctx, "env-prod")
	if dev != prod {
		t.Fatalf("共集群的环境必须落在同一个隧道作用域（否则第二条隧道会撞本机端口）: %q vs %q", dev, prod)
	}
	if dev != "k8s:127.0.0.1:6443" {
		t.Fatalf("作用域应直接用集群身份: %q", dev)
	}

	// 不同集群 ⇒ 不同作用域（否则会把另一套网关的隧道当成自己的，静默连错）。
	clusterproxy.ResolveClusterIDFunc = func(context.Context, string) (string, error) {
		return "k8s:10.0.0.9:6443", nil
	}
	if other := tunnelScope(ctx, "env-dev"); other == dev {
		t.Fatalf("不同集群必须是不同作用域: %q", other)
	}
}

// 解析不出集群身份时退化为**按环境**作用域：只会少共享，不会错共享。
func TestTunnelScopeFallsBackToEnvironment(t *testing.T) {
	restore := clusterproxy.ResolveClusterIDFunc
	defer func() { clusterproxy.ResolveClusterIDFunc = restore }()

	clusterproxy.ResolveClusterIDFunc = func(context.Context, string) (string, error) {
		return "", fmt.Errorf("环境未解析到 k8s 设施")
	}
	ctx := context.Background()
	// 断言"两个环境退化后仍然是两把不同的键" —— 这是安全侧：宁可多建（会显式失败），
	// 也不能把它们并成一条（那就可能连到别的集群上）。
	if a, b := tunnelScope(ctx, "env-a"), tunnelScope(ctx, "env-b"); a == b {
		t.Fatalf("退化作用域仍必须按环境区分: %q", a)
	}
	if got := tunnelScope(ctx, "env-a"); got != "env:env-a" {
		t.Fatalf("退化作用域应带 env: 前缀，避免与集群身份撞键: %q", got)
	}
}
