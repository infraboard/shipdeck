package impl

import (
	"strings"
	"testing"

	"github.com/infraboard/shipdeck/server/mdeploy/apprelease"
)

func TestPromoteImageRef(t *testing.T) {
	t.Parallel()
	if got := promoteImageRef("127.0.0.1:5001/demo-shop-web", "node-ci", "ignored"); got != "127.0.0.1:5001/demo-shop-web:node-ci" {
		t.Fatalf("repo+tag → %s", got)
	}
	if got := promoteImageRef("", "", "127.0.0.1:5001/demo-shop-web@sha256:abc"); got != "127.0.0.1:5001/demo-shop-web@sha256:abc" {
		t.Fatalf("uri fallback → %s", got)
	}
	if got := promoteImageRef("  ", "", "  "); got != "" {
		t.Fatalf("empty → %q", got)
	}
	if got := promoteImageRef("demo-shop-api", "v1.1.0", "127.0.0.1:5001/demo-shop-api:v1.1.0"); got != "127.0.0.1:5001/demo-shop-api:v1.1.0" {
		t.Fatalf("bare repository should prefer uri → %s", got)
	}
}

func TestPromoteLaneParamsPadsEmptyLanes(t *testing.T) {
	t.Parallel()
	params, err := promoteLaneParams([]apprelease.ServiceBinding{
		{ServiceId: "svc-a", ArtifactId: "art-a"},
		{ServiceId: "svc-b", ArtifactId: ""},
		{ServiceId: "svc-c", ArtifactId: "art-c"},
	}, map[string]string{
		"art-a": "reg/a:1",
		"art-c": "reg/c:1",
	})
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	for _, p := range params {
		got[p.Name] = p.Value
	}
	if got["source_image_0"] != "reg/a:1" || got["source_service_id_0"] != "svc-a" || got["source_artifact_id_0"] != "art-a" {
		t.Fatalf("lane 0 = %+v", got)
	}
	if got["source_image_1"] != "reg/c:1" || got["source_artifact_id_1"] != "art-c" {
		t.Fatalf("lane 1 should be the next bound artifact, got image=%s art=%s", got["source_image_1"], got["source_artifact_id_1"])
	}
	if got["source_image_2"] != "" || got["source_image_7"] != "" {
		t.Fatalf("unused lanes should be empty")
	}
	if len(params) != promoteLaneCount*3 {
		t.Fatalf("param count %d", len(params))
	}
}

func TestPromoteLaneParamsRejectsMissingImageAndOverflow(t *testing.T) {
	t.Parallel()
	if _, err := promoteLaneParams([]apprelease.ServiceBinding{{ArtifactId: "art-a"}}, nil); err == nil || !strings.Contains(err.Error(), "没有镜像地址") {
		t.Fatalf("missing image: %v", err)
	}
	bindings := make([]apprelease.ServiceBinding, 0, promoteLaneCount+1)
	images := map[string]string{}
	for i := 0; i < promoteLaneCount+1; i++ {
		id := strings.Repeat("a", i+1)
		bindings = append(bindings, apprelease.ServiceBinding{ArtifactId: id, ServiceId: id})
		images[id] = "reg/x:1"
	}
	if _, err := promoteLaneParams(bindings, images); err == nil || !strings.Contains(err.Error(), "一次最多") {
		t.Fatalf("overflow: %v", err)
	}
}
