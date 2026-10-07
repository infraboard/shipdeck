package deployunit

import "testing"

// 真实事故回归：网关在集群外 ⇒ serving 是 NodePort，灰度槽却建成 ClusterIP
// ⇒ 平台够不着它 ⇒ 按设计放弃进入灰度 ⇒ 灰度测试必然 502。
func TestGrayExposureNeedsHealOnRealIncident(t *testing.T) {
	serving := &DeployUnit{CreateDeployUnitSpec: CreateDeployUnitSpec{
		Exposure: ExposureSpec{Enabled: true, Type: "node_port"},
	}}
	gray := &DeployUnit{CreateDeployUnitSpec: CreateDeployUnitSpec{
		ReleaseShape: SHAPE_GRAY,
		Exposure:     ExposureSpec{Enabled: true, Type: "cluster_ip"},
	}}
	if !GrayExposureNeedsHeal(gray, serving, false) {
		t.Fatal("集群外网关：灰度槽与 serving 暴露类型不一致时必须对齐")
	}
	// 已对齐则不再反复改（幂等）
	gray.Exposure.Type = "node_port"
	if GrayExposureNeedsHeal(gray, serving, false) {
		t.Fatal("已对齐时不应再 heal")
	}
	// 未启用暴露也必须 heal
	gray.Exposure.Type = "node_port"
	gray.Exposure.Enabled = false
	if !GrayExposureNeedsHeal(gray, serving, false) {
		t.Fatal("灰度槽未启用暴露时必须 heal")
	}
	// 非灰度单元不归这条规则管（避免误改正式槽）
	if GrayExposureNeedsHeal(serving, serving, false) {
		t.Fatal("非灰度单元不应被灰度规则改动")
	}
}

// 网关在集群内：灰度槽应该是 ClusterIP（用 Service DNS 被网关访问）；
// serving 是 node_port（历史错误形态）也不抄。
func TestGrayExposureInClusterGatewayWantsClusterIP(t *testing.T) {
	serving := &DeployUnit{CreateDeployUnitSpec: CreateDeployUnitSpec{
		Exposure: ExposureSpec{Enabled: true, Type: "node_port"},
	}}
	gray := &DeployUnit{CreateDeployUnitSpec: CreateDeployUnitSpec{
		ReleaseShape: SHAPE_GRAY,
		Exposure:     ExposureSpec{Enabled: true, Type: "node_port"},
	}}
	if !GrayExposureNeedsHeal(gray, serving, true) {
		t.Fatal("网关在集群内：node_port 灰度槽必须被判为需要修")
	}
	ApplyGrayExposureToUnit(gray, serving, true)
	if gray.Exposure.Type != EXPOSURE_CLUSTER_IP {
		t.Fatalf("网关在集群内：灰度槽必须是 ClusterIP，got %s", gray.Exposure.Type)
	}
}

// 对齐后：暴露与 Host 跟随 serving，但**发布形态必须仍是灰度**（不能被改成预发）。
func TestApplyGrayExposureKeepsGrayShape(t *testing.T) {
	serving := &DeployUnit{CreateDeployUnitSpec: CreateDeployUnitSpec{
		Exposure: ExposureSpec{Enabled: true, Type: "node_port", Hosts: []string{"demo-shop-api-prod.local"}},
	}}
	serving.TrafficBinding = &TrafficBinding{GatewayFacilityRef: "gw-1", Provider: TRAFFIC_PROVIDER_APISIX}

	gray := &DeployUnit{CreateDeployUnitSpec: CreateDeployUnitSpec{
		Name:         "demo-shop-api-prod-gray",
		ReleaseShape: SHAPE_GRAY,
		Exposure:     ExposureSpec{Enabled: true, Type: "cluster_ip"},
	}}
	ApplyGrayExposureToUnit(gray, serving, false)

	if gray.Exposure.Type != "node_port" {
		t.Fatalf("集群外网关：暴露类型必须对齐 node_port，got %s", gray.Exposure.Type)
	}
	if len(gray.Exposure.Hosts) != 1 || gray.Exposure.Hosts[0] != "demo-shop-api-prod.local" {
		t.Fatalf("Host 必须沿用 serving（不能用预发生成的 Host），got %v", gray.Exposure.Hosts)
	}
	if gray.ReleaseShape != SHAPE_GRAY {
		t.Fatalf("发布形态必须保持灰度，got %s", gray.ReleaseShape)
	}
	if gray.TrafficBinding == nil || gray.TrafficBinding.GatewayFacilityRef != "gw-1" {
		t.Fatalf("网关引用应补齐自 serving，got %+v", gray.TrafficBinding)
	}
}
