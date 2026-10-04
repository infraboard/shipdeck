package deployunit

import "testing"

func TestBackendRefFromServiceOffClusterNeedsNodePort(t *testing.T) {
	ref := BackendRefFromService(ServiceEndpoint{Name: "svc", Namespace: "default", Port: 80}, "host.docker.internal:30101")
	if ref != "" {
		t.Fatalf("no nodeport must be empty, got %q", ref)
	}
	ref = BackendRefFromService(ServiceEndpoint{Name: "svc", Port: 80, NodePort: 31234}, "host.docker.internal:30101")
	if ref != "host.docker.internal:31234" {
		t.Fatalf("got %q", ref)
	}
}

func TestPreReleaseNeedsNodePort(t *testing.T) {
	if !PreReleaseNeedsNodePort("host.docker.internal:30101") {
		t.Fatal("docker desktop serving must force nodeport")
	}
	if PreReleaseNeedsNodePort("10.0.0.8:80") {
		t.Fatal("cluster ip is not off-cluster")
	}
}

func TestPreReleaseExposureTypeIngressOffCluster(t *testing.T) {
	serving := &DeployUnit{CreateDeployUnitSpec: CreateDeployUnitSpec{
		Exposure:       ExposureSpec{Enabled: true, Type: EXPOSURE_INGRESS, PathPrefix: "/version"},
		TrafficBinding: &TrafficBinding{BackendRef: "host.docker.internal:30101", Provider: TRAFFIC_PROVIDER_APISIX},
	}}
	if got := preReleaseExposureType(serving); got != EXPOSURE_NODE_PORT {
		t.Fatalf("got %s", got)
	}
}
