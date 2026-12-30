package impl

import (
	"context"
	"testing"

	"github.com/infraboard/shipdeck/server/mcenter/serviceaccount"

	"github.com/glebarez/sqlite"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func TestWorkloadIdentityBindingCRUD(t *testing.T) {
	db, err := gorm.Open(sqlite.Open("file:"+t.Name()+"?mode=memory&cache=shared"), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&serviceaccount.WorkloadIdentityBinding{}); err != nil {
		t.Fatal(err)
	}
	ctx := datasource.WithTransactionCtx(context.Background(), db)
	svc := &ServiceAccountServiceImpl{}
	b, err := svc.CreateWorkloadIdentityBinding(ctx, &serviceaccount.CreateWorkloadIdentityBindingRequest{Namespace: "default", ServiceAccountId: 9, OIDCSubject: "system:serviceaccount:shipdeck-system:shipdeck-agent"})
	if err != nil || b == nil || !b.Enabled {
		t.Fatalf("create: %+v err=%v", b, err)
	}
	set, err := svc.QueryWorkloadIdentityBindings(ctx, &serviceaccount.QueryWorkloadIdentityBindingsRequest{Namespace: "default", ServiceAccountId: 9})
	if err != nil || set.Total != 1 {
		t.Fatalf("query: %+v err=%v", set, err)
	}
	if !svc.hasWorkloadBinding(ctx, "system:serviceaccount:shipdeck-system:shipdeck-agent", "default", 9) {
		t.Fatal("binding lookup failed")
	}
	if err := svc.DeleteWorkloadIdentityBinding(ctx, &serviceaccount.DeleteWorkloadIdentityBindingRequest{Id: b.Id, Namespace: "default", ServiceAccountId: 9}); err != nil {
		t.Fatal(err)
	}
	if svc.hasWorkloadBinding(ctx, "system:serviceaccount:shipdeck-system:shipdeck-agent", "default", 9) {
		t.Fatal("deleted binding still usable")
	}
}
