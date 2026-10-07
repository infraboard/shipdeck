package deployunit

import "testing"

func TestBackendRefFromServiceOffClusterNeedsNodePort(t *testing.T) {
	ref := BackendRefFromService(ServiceEndpoint{Name: "svc", Namespace: "default", Port: 80}, "host.docker.internal:30101", false)
	if ref != "" {
		t.Fatalf("no nodeport must be empty, got %q", ref)
	}
	ref = BackendRefFromService(ServiceEndpoint{Name: "svc", Port: 80, NodePort: 31234}, "host.docker.internal:30101", false)
	if ref != "host.docker.internal:31234" {
		t.Fatalf("got %q", ref)
	}
}

// 网关在集群内（生产常态）：用 Service DNS，**不再依赖 NodePort**。
func TestBackendRefFromServiceInClusterUsesServiceDNS(t *testing.T) {
	ref := BackendRefFromService(ServiceEndpoint{Name: "demo-web", Namespace: "default", Port: 80}, "host.docker.internal:30101", true)
	if ref != "demo-web.default.svc:80" {
		t.Fatalf("集群内必须用 Service DNS，got %q", ref)
	}
	// 名字缺失时退回 ClusterIP
	ref = BackendRefFromService(ServiceEndpoint{ClusterIP: "10.104.83.63", Port: 8080}, "host.docker.internal:30101", true)
	if ref != "10.104.83.63:8080" {
		t.Fatalf("无 Service 名时退回 ClusterIP，got %q", ref)
	}
}

func TestPreReleaseNeedsNodePort(t *testing.T) {
	if !PreReleaseNeedsNodePort("host.docker.internal:30101", false) {
		t.Fatal("集群外网关：docker desktop serving must force nodeport")
	}
	if PreReleaseNeedsNodePort("10.0.0.8:80", false) {
		t.Fatal("cluster ip is not off-cluster")
	}
	if PreReleaseNeedsNodePort("host.docker.internal:30101", true) {
		t.Fatal("网关在集群内时不应强制 NodePort（用 ClusterIP + Service DNS）")
	}
}

func TestPreReleaseExposureTypeIngressOffCluster(t *testing.T) {
	serving := &DeployUnit{CreateDeployUnitSpec: CreateDeployUnitSpec{
		Exposure:       ExposureSpec{Enabled: true, Type: EXPOSURE_INGRESS, PathPrefix: "/version"},
		TrafficBinding: &TrafficBinding{BackendRef: "host.docker.internal:30101", Provider: TRAFFIC_PROVIDER_APISIX},
	}}
	if got := preReleaseExposureType(serving, false); got != EXPOSURE_NODE_PORT {
		t.Fatalf("got %s", got)
	}
	if got := preReleaseExposureType(serving, true); got != EXPOSURE_CLUSTER_IP {
		t.Fatalf("网关在集群内应得 ClusterIP，got %s", got)
	}
}
