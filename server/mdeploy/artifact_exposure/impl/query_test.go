package impl

import (
	"context"
	"testing"
	"time"

	"github.com/glebarez/sqlite"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"github.com/infraboard/shipdeck/server/artifact/artifact"
	artifactexposure "github.com/infraboard/shipdeck/server/mdeploy/artifact_exposure"
	deployunit "github.com/infraboard/shipdeck/server/mdeploy/deploy_unit"
	serviceinstance "github.com/infraboard/shipdeck/server/mdeploy/service_instance"
)

const (
	testDigest  = "sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	otherDigest = "sha256:bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
)

func exposureTestCtx(t *testing.T) context.Context {
	t.Helper()
	db, err := gorm.Open(sqlite.Open("file:"+t.Name()+"?mode=memory&cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(
		&artifact.AppArtifact{},
		&deployunit.DeployUnit{},
		&serviceinstance.ServiceInstance{},
		&serviceinstance.ServiceInstanceImage{},
	); err != nil {
		t.Fatal(err)
	}
	return datasource.WithTransactionCtx(context.Background(), db)
}

func addExposureArtifact(t *testing.T, ctx context.Context, id, digest, serviceID, envID, uri string) {
	t.Helper()
	art := artifact.NewAppArtifact(artifact.CreateAppArtifactSpec{
		Namespace: "ns", ServiceId: serviceID, EnvironmentId: envID, Type: artifact.TYPE_IMAGE,
		Digest: digest, Name: id, Repository: "repo/" + id, Tag: "v1", URI: uri,
	})
	art.Id = id
	if err := datasource.DBFromCtx(ctx).Create(art).Error; err != nil {
		t.Fatal(err)
	}
}

func addExposureUnit(t *testing.T, ctx context.Context, id, serviceID, envID, name, desired string) *deployunit.DeployUnit {
	t.Helper()
	unit := deployunit.NewDeployUnit(deployunit.CreateDeployUnitSpec{
		Namespace: "ns", AppId: "app", ServiceId: serviceID, EnvironmentId: envID, Name: name,
		Platform: deployunit.PLATFORM_K8S, Kind: deployunit.KIND_DEPLOYMENT, InstanceModel: deployunit.INSTANCE_MODEL_REPLICAS,
		WorkloadSpec: deployunit.WorkloadSpec{ArtifactId: desired},
		Exposure: deployunit.ExposureSpec{
			Enabled: true, Type: deployunit.EXPOSURE_NODE_PORT, Hosts: []string{"app.example.com"},
			PathPrefix: "/api", Ports: []deployunit.ExposurePort{{Port: 443, Protocol: "TCP"}},
		},
		TrafficBinding: &deployunit.TrafficBinding{IsActive: true, GatewayFacilityRef: "gw-1"},
		SlotRole:       deployunit.SLOT_STABLE,
	})
	unit.Id = id
	if err := datasource.DBFromCtx(ctx).Create(unit).Error; err != nil {
		t.Fatal(err)
	}
	return unit
}

func addExposureInstance(t *testing.T, ctx context.Context, id, unitID, status string, ready bool, at time.Time) *serviceinstance.ServiceInstance {
	t.Helper()
	inst := serviceinstance.NewServiceInstance(serviceinstance.CreateServiceInstanceSpec{
		Namespace: "ns", DeployUnitId: unitID, InstanceKey: id, Kind: serviceinstance.INSTANCE_KIND_POD,
		Location: serviceinstance.InstanceLocation{PodName: id},
	})
	inst.Id = id
	inst.Status = serviceinstance.INSTANCE_STATUS(status)
	inst.Ready = ready
	inst.ObservedAt = &at
	if err := datasource.DBFromCtx(ctx).Create(inst).Error; err != nil {
		t.Fatal(err)
	}
	return inst
}

func addExposureImage(t *testing.T, ctx context.Context, id, instanceID, container, image, digest string) {
	t.Helper()
	row := &serviceinstance.ServiceInstanceImage{
		Id: id, CreateAt: time.Now(), Namespace: "ns", ServiceInstanceId: instanceID,
		ContainerName: container, ContainerType: serviceinstance.CONTAINER_TYPE_APP,
		Image: image, ImageID: "docker-pullable://" + image, ObservedDigest: digest, ObservedAt: time.Now(),
	}
	if err := datasource.DBFromCtx(ctx).Create(row).Error; err != nil {
		t.Fatal(err)
	}
}

func queryExposure(t *testing.T, ctx context.Context, req *artifactexposure.QueryRequest) *artifactexposure.QueryResponse {
	t.Helper()
	got, err := (&ArtifactExposureServiceImpl{}).Query(ctx, req)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Items) != len(req.Digests) {
		t.Fatalf("items = %d, want %d", len(got.Items), len(req.Digests))
	}
	return got
}

func TestQueryExactExposureAndCounts(t *testing.T) {
	ctx := exposureTestCtx(t)
	now := time.Now()
	addExposureArtifact(t, ctx, "art-1", testDigest, "svc-1", "env-1", "repo/art-1:v1")
	addExposureArtifact(t, ctx, "art-2", testDigest, "svc-1", "env-2", "repo/art-2:v1")
	unit := addExposureUnit(t, ctx, "unit-1", "svc-1", "env-1", "unit-one", "art-1")
	inst := addExposureInstance(t, ctx, "inst-1", unit.Id, "running", true, now)
	addExposureImage(t, ctx, "img-1", inst.Id, "app", "repo/art-1@sha256:ignored", testDigest)

	got := queryExposure(t, ctx, &artifactexposure.QueryRequest{
		Namespace: "ns", Digests: []string{testDigest}, IncludeInstances: true,
	})
	item := got.Items[0]
	if item.Summary.ExactDeployments != 1 || item.Summary.ExactRunningInstances != 1 || item.Summary.ReadyInstances != 1 {
		t.Fatalf("summary = %+v", item.Summary)
	}
	if item.Summary.ActiveEntrypoints != 1 {
		t.Fatalf("active entrypoints = %d, want 1", item.Summary.ActiveEntrypoints)
	}
	if len(item.RelatedArtifactIds) != 2 {
		t.Fatalf("related artifact ids = %v", item.RelatedArtifactIds)
	}
	if len(item.Deployments) != 1 || item.Deployments[0].Match.Confidence != "exact" {
		t.Fatalf("deployments = %+v", item.Deployments)
	}
	dep := item.Deployments[0]
	if len(dep.MatchedArtifactIds) != 1 || dep.MatchedArtifactIds[0] != "art-1" {
		t.Fatalf("matched artifacts = %v, want env-specific art-1", dep.MatchedArtifactIds)
	}
	if len(dep.Entrypoints.Declared) != 1 || len(dep.Entrypoints.Active) != 1 {
		t.Fatalf("entrypoints = %+v", dep.Entrypoints)
	}
	if dep.Entrypoints.Active[0].GatewayFacilityId != "gw-1" || dep.Entrypoints.Active[0].Evidence != "traffic_binding" {
		t.Fatalf("active entrypoint = %+v", dep.Entrypoints.Active[0])
	}
	if dep.Entrypoints.Active[0].Reachability != "unverified" {
		t.Fatalf("reachability = %q, want unverified", dep.Entrypoints.Active[0].Reachability)
	}
	if len(dep.Instances) != 1 || len(dep.Instances[0].Images) != 1 {
		t.Fatalf("instance details = %+v", dep.Instances)
	}
	if item.Summary.Coverage.TotalInstances != 1 || item.Summary.Coverage.ObservedInstances != 1 {
		t.Fatalf("coverage = %+v", item.Summary.Coverage)
	}
}

func TestQuerySuspectedDesiredAndUnresolved(t *testing.T) {
	ctx := exposureTestCtx(t)
	now := time.Now()
	addExposureArtifact(t, ctx, "art-1", testDigest, "svc-1", "env-1", "registry/demo:v1")
	suspect := addExposureUnit(t, ctx, "unit-suspect", "svc-1", "env-1", "suspect", "art-1")
	i1 := addExposureInstance(t, ctx, "inst-suspect", suspect.Id, "running", true, now)
	addExposureImage(t, ctx, "img-suspect", i1.Id, "app", "registry/demo:v1", "")
	desired := addExposureUnit(t, ctx, "unit-desired", "svc-1", "env-1", "desired", "art-1")
	i2 := addExposureInstance(t, ctx, "inst-desired", desired.Id, "running", true, now)
	addExposureImage(t, ctx, "img-desired", i2.Id, "app", "registry/other:v1", "")

	got := queryExposure(t, ctx, &artifactexposure.QueryRequest{
		Namespace: "ns", Digests: []string{testDigest}, IncludeInstances: true,
	})
	item := got.Items[0]
	if item.Summary.ExactDeployments != 0 || item.Summary.SuspectedDeployments != 1 || item.Summary.DesiredOnlyDeployments != 1 {
		t.Fatalf("summary confidences = %+v", item.Summary)
	}
	byUnit := map[string]artifactexposure.DeploymentExposure{}
	for _, d := range item.Deployments {
		byUnit[d.DeployUnitId] = d
	}
	if byUnit["unit-suspect"].Match.Confidence != "suspected" || byUnit["unit-desired"].Match.Confidence != "desired_only" {
		t.Fatalf("deployments = %+v", item.Deployments)
	}
	if item.Summary.UnresolvedInstances != 1 || len(item.Unresolved) != 1 || item.Unresolved[0].Reason != "image_tag_only" {
		t.Fatalf("unresolved summary=%d list=%+v", item.Summary.UnresolvedInstances, item.Unresolved)
	}
}

func TestQueryIncludeInstancesFalseHidesDetails(t *testing.T) {
	ctx := exposureTestCtx(t)
	now := time.Now()
	addExposureArtifact(t, ctx, "art-1", testDigest, "svc-1", "env-1", "repo/art-1:v1")
	unit := addExposureUnit(t, ctx, "unit-1", "svc-1", "env-1", "unit-one", "art-1")
	inst := addExposureInstance(t, ctx, "inst-1", unit.Id, "running", true, now)
	addExposureImage(t, ctx, "img-1", inst.Id, "app", "repo/art-1:v1", testDigest)
	got := queryExposure(t, ctx, &artifactexposure.QueryRequest{Namespace: "ns", Digests: []string{testDigest}})
	if got.Items[0].Deployments[0].Instances != nil {
		t.Fatal("include_instances=false must not return instance details")
	}
	if got.Items[0].Deployments[0].InstanceCount != 1 {
		t.Fatal("instance_count should remain visible even without details")
	}
}

func TestQueryEnvironmentFilterAndMissingObservation(t *testing.T) {
	ctx := exposureTestCtx(t)
	now := time.Now()
	addExposureArtifact(t, ctx, "art-1", testDigest, "svc-1", "env-1", "repo/art-1:v1")
	unit := addExposureUnit(t, ctx, "unit-1", "svc-1", "env-1", "unit-one", "art-1")
	_ = addExposureInstance(t, ctx, "inst-1", unit.Id, "running", true, now.Add(-time.Hour))
	got := queryExposure(t, ctx, &artifactexposure.QueryRequest{
		Namespace: "ns", Digests: []string{testDigest}, EnvironmentIds: []string{"env-other"},
	})
	if len(got.Items[0].RelatedArtifactIds) != 0 || len(got.Items[0].Deployments) != 0 {
		t.Fatalf("environment filter should hide env-1: %+v", got.Items[0])
	}
}

func TestQueryValidation(t *testing.T) {
	ctx := exposureTestCtx(t)
	svc := &ArtifactExposureServiceImpl{}
	if _, err := svc.Query(ctx, &artifactexposure.QueryRequest{Namespace: "ns"}); err == nil {
		t.Fatal("empty digests should fail")
	}
	if _, err := svc.Query(ctx, &artifactexposure.QueryRequest{Namespace: "ns", Digests: []string{"not-a-digest"}}); err == nil {
		t.Fatal("invalid digest should fail")
	}
}

func TestQueryStaleExactIsFlagged(t *testing.T) {
	ctx := exposureTestCtx(t)
	addExposureArtifact(t, ctx, "art-1", testDigest, "svc-1", "env-1", "repo/art-1:v1")
	unit := addExposureUnit(t, ctx, "unit-1", "svc-1", "env-1", "unit-one", "art-1")
	inst := addExposureInstance(t, ctx, "inst-1", unit.Id, "running", true, time.Now().Add(-time.Hour))
	addExposureImage(t, ctx, "img-1", inst.Id, "app", "repo/art-1:v1", testDigest)
	got := queryExposure(t, ctx, &artifactexposure.QueryRequest{Namespace: "ns", Digests: []string{testDigest}})
	if got.Items[0].Summary.ExactDeployments != 1 || got.Items[0].Summary.StaleInstances != 1 {
		t.Fatalf("stale exact summary = %+v", got.Items[0].Summary)
	}
}

func TestQueryDefaultExcludesInactiveInstance(t *testing.T) {
	ctx := exposureTestCtx(t)
	addExposureArtifact(t, ctx, "art-1", testDigest, "svc-1", "env-1", "repo/art-1:v1")
	unit := addExposureUnit(t, ctx, "unit-1", "svc-1", "env-1", "unit-one", "art-1")
	inst := addExposureInstance(t, ctx, "inst-stopped", unit.Id, "stopped", false, time.Now())
	addExposureImage(t, ctx, "img-1", inst.Id, "app", "repo/art-1:v1", testDigest)
	got := queryExposure(t, ctx, &artifactexposure.QueryRequest{Namespace: "ns", Digests: []string{testDigest}})
	if got.Items[0].Summary.ExactDeployments != 0 {
		t.Fatalf("stopped instance must not count exact: %+v", got.Items[0].Summary)
	}
	got = queryExposure(t, ctx, &artifactexposure.QueryRequest{
		Namespace: "ns", Digests: []string{testDigest}, IncludeInactive: true,
	})
	if got.Items[0].Summary.ExactDeployments != 1 {
		t.Fatalf("include_inactive should include stopped instance: %+v", got.Items[0].Summary)
	}
}

func TestQueryRejectsNonImageArtifact(t *testing.T) {
	ctx := exposureTestCtx(t)
	art := artifact.NewAppArtifact(artifact.CreateAppArtifactSpec{
		Namespace: "ns", ServiceId: "svc-1", EnvironmentId: "env-1", Type: artifact.TYPE_PACKAGE,
		Digest: testDigest, Name: "pkg-1",
	})
	art.Id = "pkg-1"
	if err := datasource.DBFromCtx(ctx).Create(art).Error; err != nil {
		t.Fatal(err)
	}
	if _, err := (&ArtifactExposureServiceImpl{}).Query(ctx, &artifactexposure.QueryRequest{Namespace: "ns", Digests: []string{testDigest}}); err == nil {
		t.Fatal("non-image artifact must be rejected instead of returning no exposure")
	}
}

func TestQueryPaginationSetsTruncatedAndTotal(t *testing.T) {
	ctx := exposureTestCtx(t)
	addExposureArtifact(t, ctx, "art-1", testDigest, "svc-1", "env-1", "repo/art-1:v1")
	now := time.Now()
	for _, n := range []string{"one", "two", "three"} {
		unit := addExposureUnit(t, ctx, "unit-"+n, "svc-1", "env-1", "unit-"+n, "art-1")
		inst := addExposureInstance(t, ctx, "inst-"+n, unit.Id, "running", true, now)
		addExposureImage(t, ctx, "img-"+n, inst.Id, "app", "repo/art-1:"+n, testDigest)
	}
	svc := &ArtifactExposureServiceImpl{}
	page1, err := svc.Query(ctx, &artifactexposure.QueryRequest{
		Namespace: "ns", Digests: []string{testDigest}, PageSize: 1, PageNumber: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	it := page1.Items[0]
	if it.TotalDeployments != 3 || len(it.Deployments) != 1 || !it.Truncated {
		t.Fatalf("page1 total=%d items=%d truncated=%t", it.TotalDeployments, len(it.Deployments), it.Truncated)
	}
	page2, err := svc.Query(ctx, &artifactexposure.QueryRequest{
		Namespace: "ns", Digests: []string{testDigest}, PageSize: 1, PageNumber: 2,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(page2.Items[0].Deployments) != 1 || page2.Items[0].Deployments[0].DeployUnitId == it.Deployments[0].DeployUnitId {
		t.Fatalf("page2 should advance: %+v", page2.Items[0].Deployments)
	}
}

type exposureCountingLogger struct {
	logger.Interface
	n int
}

func (l *exposureCountingLogger) Trace(_ context.Context, _ time.Time, _ func() (string, int64), _ error) {
	l.n++
}

// 回归守卫：实例数增加只改变 IN 查询的返回行数，不增加查询次数（read model 不允许 per-instance N+1）。
func TestQuerySQLCountDoesNotGrowWithInstances(t *testing.T) {
	cl := &exposureCountingLogger{Interface: logger.Default.LogMode(logger.Silent)}
	db, err := gorm.Open(sqlite.Open("file:"+t.Name()+"?mode=memory&cache=shared"), &gorm.Config{Logger: cl})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&artifact.AppArtifact{}, &deployunit.DeployUnit{}, &serviceinstance.ServiceInstance{}, &serviceinstance.ServiceInstanceImage{}); err != nil {
		t.Fatal(err)
	}
	ctx := datasource.WithTransactionCtx(context.Background(), db)
	addExposureArtifact(t, ctx, "art-1", testDigest, "svc-1", "env-1", "repo/art-1:v1")
	unit := addExposureUnit(t, ctx, "unit-1", "svc-1", "env-1", "unit-one", "art-1")
	now := time.Now()
	inst := addExposureInstance(t, ctx, "inst-1", unit.Id, "running", true, now)
	addExposureImage(t, ctx, "img-1", inst.Id, "app", "repo/art-1:v1", testDigest)
	svc := &ArtifactExposureServiceImpl{}
	q := &artifactexposure.QueryRequest{Namespace: "ns", Digests: []string{testDigest}, IncludeInstances: true}
	cl.n = 0
	if _, err := svc.Query(ctx, q); err != nil {
		t.Fatal(err)
	}
	one := cl.n
	for i := 2; i <= 20; i++ {
		id := "inst-" + string(rune('a'+i))
		inst := addExposureInstance(t, ctx, id, unit.Id, "running", true, now)
		addExposureImage(t, ctx, "img-"+id, inst.Id, "app", "repo/art-1:v1", testDigest)
	}
	cl.n = 0
	out, err := svc.Query(ctx, q)
	if err != nil {
		t.Fatal(err)
	}
	if out.Items[0].Summary.ExactRunningInstances != 20 {
		t.Fatalf("exact running = %d, want 20", out.Items[0].Summary.ExactRunningInstances)
	}
	if cl.n != one {
		t.Fatalf("SQL count grew with instances: one=%d twenty=%d", one, cl.n)
	}
}
