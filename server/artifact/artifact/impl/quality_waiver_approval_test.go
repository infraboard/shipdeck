package impl

import (
	"context"
	"testing"
	"time"

	"github.com/infraboard/shipdeck/server/artifact/artifact"

	"github.com/glebarez/sqlite"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func TestQualityWaiverRequiresAnotherApprover(t *testing.T) {
	db, err := gorm.Open(sqlite.Open("file:"+t.Name()+"?mode=memory&cache=shared"), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&artifact.ArtifactQualityWaiver{}); err != nil {
		t.Fatal(err)
	}
	ctx := datasource.WithTransactionCtx(context.Background(), db)
	svc := &ArtifactServiceImpl{}
	w, err := svc.CreateQualityWaiver(ctx, &artifact.CreateArtifactQualityWaiverRequest{
		Namespace: "ns", ServiceId: "svc", EnvironmentId: "env", Kind: artifact.EVIDENCE_SAST,
		Owner: "alice", Reason: "temporary", ExpiresAt: time.Now().Add(24 * time.Hour), CreatedBy: "alice",
	})
	if err != nil {
		t.Fatal(err)
	}
	if w.ApprovalStatus != artifact.QUALITY_WAIVER_APPROVAL_PENDING || w.IsActive(time.Now()) {
		t.Fatalf("new waiver must be pending/inactive: %+v", w)
	}
	if _, err := svc.ApproveQualityWaiver(ctx, &artifact.ApproveArtifactQualityWaiverRequest{Id: w.Id, Namespace: "ns", ApprovedBy: "alice"}); err == nil {
		t.Fatal("creator self-approval must be rejected")
	}
	approved, err := svc.ApproveQualityWaiver(ctx, &artifact.ApproveArtifactQualityWaiverRequest{Id: w.Id, Namespace: "ns", ApprovedBy: "bob"})
	if err != nil {
		t.Fatal(err)
	}
	if approved.ApprovalStatus != artifact.QUALITY_WAIVER_APPROVAL_APPROVED || approved.ApprovedBy != "bob" || approved.ApprovedAt == nil || !approved.IsActive(time.Now()) {
		t.Fatalf("approval did not activate waiver: %+v", approved)
	}
	set, err := svc.ListQualityWaivers(ctx, &artifact.QueryArtifactQualityWaiversRequest{Namespace: "ns", ServiceId: "svc", EnvironmentId: "env", ActiveOnly: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(set.Items) != 1 {
		t.Fatalf("approved waiver should be listed active: %+v", set.Items)
	}
}
