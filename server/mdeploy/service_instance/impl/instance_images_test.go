package impl

import (
	"context"
	"testing"
	"time"

	serviceinstance "github.com/infraboard/shipdeck/server/mdeploy/service_instance"
	"github.com/infraboard/shipdeck/server/pkg/kube"

	"github.com/glebarez/sqlite"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"gorm.io/gorm"
)

func imageTestCtx(t *testing.T) context.Context {
	t.Helper()
	db, err := gorm.Open(sqlite.Open("file:"+t.Name()+"?mode=memory&cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&serviceinstance.ServiceInstance{}, &serviceinstance.ServiceInstanceImage{}); err != nil {
		t.Fatal(err)
	}
	return datasource.WithTransactionCtx(context.Background(), db)
}

func seedImageTestInstance(t *testing.T, ctx context.Context) *serviceinstance.ServiceInstance {
	t.Helper()
	ins := serviceinstance.NewServiceInstance(serviceinstance.CreateServiceInstanceSpec{
		Namespace: "ns-1", DeployUnitId: "unit-1", InstanceKey: "pod-1", Kind: serviceinstance.INSTANCE_KIND_POD,
	})
	if err := datasource.DBFromCtx(ctx).Create(ins).Error; err != nil {
		t.Fatal(err)
	}
	return ins
}

func TestReplaceInstanceImagesAndCascadeDelete(t *testing.T) {
	ctx := imageTestCtx(t)
	ins := seedImageTestInstance(t, ctx)
	now := time.Now()
	const d1 = "sha256:1111111111111111111111111111111111111111111111111111111111111111"
	const d2 = "sha256:2222222222222222222222222222222222222222222222222222222222222222"
	err := replaceInstanceImages(ctx, ins.Id, ins.Namespace, []kube.PodContainerImage{
		{Name: "app", Kind: "app", Image: "repo/app@" + d1, ImageID: "docker-pullable://repo/app@" + d1},
		{Name: "sidecar", Kind: "app", Image: "repo/side@" + d2},
		{Name: "init", Kind: "init", Image: "repo/init:tag"},
	}, now)
	if err != nil {
		t.Fatal(err)
	}
	var rows []*serviceinstance.ServiceInstanceImage
	if err := datasource.DBFromCtx(ctx).Order("container_name").Find(&rows).Error; err != nil {
		t.Fatal(err)
	}
	if len(rows) != 3 {
		t.Fatalf("rows = %d, want 3", len(rows))
	}
	byName := map[string]*serviceinstance.ServiceInstanceImage{}
	for _, r := range rows {
		byName[r.ContainerName] = r
	}
	if got := byName["app"]; got == nil || got.ObservedDigest != d1 || got.ContainerType != serviceinstance.CONTAINER_TYPE_APP {
		t.Fatalf("app row = %+v, want observed digest %s", got, d1)
	}
	if got := byName["sidecar"]; got == nil || got.ObservedDigest != d2 {
		t.Fatalf("sidecar row = %+v, want digest %s", got, d2)
	}
	if got := byName["init"]; got == nil || got.ObservedDigest != "" || got.ContainerType != serviceinstance.CONTAINER_TYPE_INIT {
		t.Fatalf("tag-only init row = %+v, want empty digest and init kind", got)
	}

	// 同事务替换：旧 sidecar/init 必须消失，不能累积历史。
	if err := replaceInstanceImages(ctx, ins.Id, ins.Namespace, []kube.PodContainerImage{{Name: "app", Kind: "app", Image: "repo/app@" + d2}}, now.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	var count int64
	if err := datasource.DBFromCtx(ctx).Model(&serviceinstance.ServiceInstanceImage{}).Count(&count).Error; err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("after replace count = %d, want 1", count)
	}

	if err := deleteServiceInstanceCascade(ctx, ins.Id); err != nil {
		t.Fatal(err)
	}
	count = 0
	if err := datasource.DBFromCtx(ctx).Model(&serviceinstance.ServiceInstanceImage{}).Count(&count).Error; err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("after cascade delete image rows = %d, want 0", count)
	}
}

func TestUpsertPreservesObservedAtWhenInputNil(t *testing.T) {
	ctx := imageTestCtx(t)
	svc := &ServiceInstanceServiceImpl{}
	obs := time.Now().Add(-time.Minute)
	base := serviceinstance.UpsertServiceInstanceRequest{
		CreateServiceInstanceSpec: serviceinstance.CreateServiceInstanceSpec{
			Namespace: "ns-1", DeployUnitId: "unit-1", InstanceKey: "pod-at", Kind: serviceinstance.INSTANCE_KIND_POD,
		},
		ServiceInstanceStatus: serviceinstance.ServiceInstanceStatus{
			Status: serviceinstance.INSTANCE_STATUS_RUNNING, Ready: true, ObservedAt: &obs,
		},
	}
	if _, err := svc.UpsertServiceInstance(ctx, &base); err != nil {
		t.Fatal(err)
	}
	second := base
	second.ServiceInstanceStatus.ObservedAt = nil
	second.ServiceInstanceStatus.Ready = false
	got, err := svc.UpsertServiceInstance(ctx, &second)
	if err != nil {
		t.Fatal(err)
	}
	if got.ObservedAt == nil || !got.ObservedAt.Equal(obs) {
		t.Fatalf("ObservedAt = %v, want preserved %v", got.ObservedAt, obs)
	}
	if got.Ready {
		t.Fatal("Ready should update to false")
	}
}
