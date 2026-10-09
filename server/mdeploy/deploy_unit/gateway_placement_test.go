package deployunit

import (
	"context"
	"errors"
	"testing"

	"github.com/infraboard/shipdeck/server/cmdb/facility"
)

// 受管网关设施：系统组件安装流程登记（带 managed-component 标签）。
func managedGatewayFacility() *facility.Facility {
	return &facility.Facility{CreateFacilitySpec: facility.CreateFacilitySpec{
		UpdateFacilitySpec: facility.UpdateFacilitySpec{
			Labels: map[string]string{facility.LabelManagedComponent: "apisix-gateway"},
		},
	}}
}

// 手工登记的设施（例：宿主机 docker APISIX）—— 不带受管标签。
func manualGatewayFacility() *facility.Facility {
	return &facility.Facility{CreateFacilitySpec: facility.CreateFacilitySpec{
		UpdateFacilitySpec: facility.UpdateFacilitySpec{
			Labels: map[string]string{"gateway.last_probe_ok": "true"},
		},
	}}
}

// stubGatewayPlacement 替换两条判据来源（脱离 DB / 集群），返回"地址形态被调用次数"的读取器。
func stubGatewayPlacement(t *testing.T, gw *facility.Facility, gwErr error, addrInCluster bool, addrErr error) func() int {
	t.Helper()
	prevPick, prevAddr := PickGatewayFacilityFunc, GatewayAddressInClusterFunc
	addrCalls := 0
	PickGatewayFacilityFunc = func(context.Context, string, string) (*facility.Facility, error) {
		return gw, gwErr
	}
	GatewayAddressInClusterFunc = func(context.Context, string, string) (bool, error) {
		addrCalls++
		return addrInCluster, addrErr
	}
	t.Cleanup(func() {
		PickGatewayFacilityFunc = prevPick
		GatewayAddressInClusterFunc = prevAddr
	})
	return func() int { return addrCalls }
}

// 真实故障复现（2026-10-08）：集群内 APISIX 用 port_forward 暴露，
// Admin 地址是 127.0.0.1:29180 ⇒ 按地址形态判"集群外" ✗。
// 受管网关必须判为**集群内**，且**不再走地址形态**（真相优先，避免重复解析设施）。
func TestManagedGatewayIsInClusterDespiteLoopbackAddress(t *testing.T) {
	calls := stubGatewayPlacement(t, managedGatewayFacility(), nil, false, nil)
	if !GatewayPlacementInCluster(context.Background(), "env-prod", "") {
		t.Fatal("受管系统组件的网关必须判为集群内（与 port_forward 回环地址无关）")
	}
	if n := calls(); n != 0 {
		t.Fatalf("受管网关已给出真相，不应再走地址形态判据（调用 %d 次）", n)
	}
}

// 手工登记的网关没有受管标签 ⇒ 必须回到地址形态（防"本机回环地址一概当成集群内"✗）。
func TestManualGatewayFallsBackToAddressShape(t *testing.T) {
	stubGatewayPlacement(t, manualGatewayFacility(), nil, false, nil)
	if GatewayPlacementInCluster(context.Background(), "env-dev", "") {
		t.Fatal("手工登记 + 地址形态判集群外 ⇒ 应保持集群外（保留 NodePort 形态）")
	}

	stubGatewayPlacement(t, manualGatewayFacility(), nil, true, nil)
	if !GatewayPlacementInCluster(context.Background(), "env-dev", "") {
		t.Fatal("手工登记 + 地址形态判集群内（如 .svc / ClusterIP）⇒ 应判集群内")
	}
}

// 解析设施失败不应阻断：回落到地址形态。
func TestPickGatewayErrorFallsBackToAddressShape(t *testing.T) {
	stubGatewayPlacement(t, nil, errors.New("设施解析失败"), true, nil)
	if !GatewayPlacementInCluster(context.Background(), "env-test", "") {
		t.Fatal("设施解析失败时应回落到地址形态，而不是直接判集群外")
	}
}

// 两条判据都拿不到结论 ⇒ 保守按集群外（保留 NodePort，幂等动作不阻断）。
func TestPlacementUnresolvedIsConservativelyExternal(t *testing.T) {
	stubGatewayPlacement(t, nil, errors.New("设施解析失败"), false, errors.New("地址形态解析失败"))
	if GatewayPlacementInCluster(context.Background(), "env-test", "") {
		t.Fatal("无法判定时必须保守返回集群外")
	}
}
