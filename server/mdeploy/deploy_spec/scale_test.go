package deployspec

import "testing"

func TestApplyScaleK8s(t *testing.T) {
	in := map[string]any{
		"cpu_request": "100m", "cpu_limit": "500m",
		"memory_request": "128Mi", "memory_limit": "512Mi",
		"recommended_replicas": 2,
	}
	out, err := ApplyScale(MODE_K8S, in, 2, 2)
	if err != nil {
		t.Fatal(err)
	}
	if out["cpu_request"] != "200m" {
		t.Fatalf("cpu_request=%v", out["cpu_request"])
	}
	if out["memory_request"] != "256Mi" {
		t.Fatalf("memory_request=%v", out["memory_request"])
	}
	if out["recommended_replicas"] != 2 {
		t.Fatalf("replicas should not scale: %v", out["recommended_replicas"])
	}
}
