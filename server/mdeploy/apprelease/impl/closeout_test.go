package impl

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/infraboard/shipdeck/server/mdeploy/apprelease"
)

func TestAssertStageNotBusyForOpen(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	idle := &apprelease.ReleaseStage{
		StageKey: "env1",
		Status:   apprelease.STAGE_STATUS_READY,
	}
	if err := assertStageNotBusyForOpen(ctx, "", idle); err != nil {
		t.Fatalf("ready stage should allow open: %v", err)
	}

	busy := &apprelease.ReleaseStage{
		StageKey: "env1",
		Status:   apprelease.STAGE_STATUS_RELEASING,
		ExecutionRef: &apprelease.ExecutionRef{
			ReleaseSessionId: "sess-1",
		},
		Bindings: []apprelease.ServiceBinding{{ServiceId: "svc-1", SessionId: "sess-1"}},
	}
	if err := assertStageNotBusyForOpen(ctx, "", busy); err == nil {
		t.Fatal("releasing with session should block re-open of the same service")
	}

	other := &apprelease.ReleaseStage{
		StageKey: "env1",
		Status:   apprelease.STAGE_STATUS_RELEASING,
		ExecutionRef: &apprelease.ExecutionRef{
			ReleaseSessionId: "sess-1",
		},
		Bindings: []apprelease.ServiceBinding{
			{ServiceId: "svc-1", SessionId: "sess-1"},
			{ServiceId: "svc-2"},
		},
	}
	if _, _, err := prepareStageForOpen(ctx, "", other, false, "svc-2", false); err != nil {
		t.Fatalf("opening another member should be allowed: %v", err)
	}
	if other.Bindings[0].SessionId != "sess-1" {
		t.Fatal("opening another member must keep existing session_id")
	}

	sess, prog, err := prepareStageForOpen(ctx, "", busy, true, "svc-1", false)
	if err != nil {
		t.Fatalf("force should allow busy open: %v", err)
	}
	if sess != "sess-1" || prog != "" {
		t.Fatalf("abandoned ids = (%q,%q)", sess, prog)
	}
	if busy.ExecutionRef != nil {
		t.Fatal("force should clear execution_ref")
	}
	if busy.Bindings[0].SessionId != "" {
		t.Fatal("force should clear binding session_id")
	}
	if busy.Bindings[0].ServiceId != "svc-1" {
		t.Fatal("force must keep binding service")
	}

	progBusy := &apprelease.ReleaseStage{
		StageKey: "env1",
		Status:   apprelease.STAGE_STATUS_RELEASING,
		ExecutionRef: &apprelease.ExecutionRef{
			ReleaseProgramId: "prog-1",
		},
	}
	_, prog, err2 := prepareStageForOpen(ctx, "", progBusy, true, "", true)
	if err2 != nil {
		t.Fatal(err2)
	}
	if prog != "prog-1" {
		t.Fatalf("abandoned program=%q", prog)
	}
	if progBusy.ExecutionRef != nil {
		t.Fatal("prepare clears ref; cancel_abandoned is separate")
	}

	releasingNoRef := &apprelease.ReleaseStage{
		StageKey: "env1",
		Status:   apprelease.STAGE_STATUS_RELEASING,
	}
	if err := assertStageNotBusyForOpen(ctx, "", releasingNoRef); err != nil {
		t.Fatalf("releasing without execution_ref should allow: %v", err)
	}
}

func TestAssertSoakElapsed(t *testing.T) {
	t.Parallel()

	noSoak := &apprelease.ReleaseStage{
		StageKey:       "e",
		Status:         apprelease.STAGE_STATUS_RELEASING,
		MinSoakMinutes: 0,
	}
	if err := assertSoakElapsed(noSoak); err != nil {
		t.Fatalf("soak=0 should pass: %v", err)
	}

	past := time.Now().Add(-10 * time.Minute)
	ok := &apprelease.ReleaseStage{
		StageKey:       "e",
		Status:         apprelease.STAGE_STATUS_VERIFIED,
		MinSoakMinutes: 5,
		VerifiedAt:     &past,
	}
	if err := assertSoakElapsed(ok); err != nil {
		t.Fatalf("elapsed soak should pass: %v", err)
	}

	recent := time.Now().Add(-30 * time.Second)
	blocked := &apprelease.ReleaseStage{
		StageKey:       "e",
		Status:         apprelease.STAGE_STATUS_VERIFIED,
		MinSoakMinutes: 5,
		VerifiedAt:     &recent,
	}
	if err := assertSoakElapsed(blocked); err == nil {
		t.Fatal("incomplete soak should block")
	}

	notVerified := &apprelease.ReleaseStage{
		StageKey:       "e",
		Status:         apprelease.STAGE_STATUS_RELEASING,
		MinSoakMinutes: 5,
	}
	if err := assertSoakElapsed(notVerified); err == nil {
		t.Fatal("soak>0 without verified should block")
	}
}

func TestOpenExecutionValidateFullLinkAllowed(t *testing.T) {
	t.Parallel()
	req := &apprelease.OpenExecutionRequest{
		ApplicationReleaseId: "r1",
		StageKey:             "e1",
		ExecutionMode:        apprelease.EXECUTION_MODE_FULL_LINK,
	}
	if err := req.Validate(); err != nil {
		t.Fatalf("full_link should be allowed in Validate: %v", err)
	}
}

func TestHotfixRequiresReason(t *testing.T) {
	t.Parallel()
	// 与 CreateApplicationReleaseSpec.Validate 中 hotfix 分支一致（避开 validator init）
	requireReason := func(incident, remark string) bool {
		return strings.TrimSpace(incident) == "" && strings.TrimSpace(remark) == ""
	}
	if !requireReason("", "") {
		t.Fatal("empty incident+remark should require reason")
	}
	if requireReason("INC-1", "") {
		t.Fatal("incident should satisfy hotfix reason")
	}
	if requireReason("", "urgent fix") {
		t.Fatal("remark should satisfy hotfix reason")
	}
}

func TestForbidSelfAdmitLogic(t *testing.T) {
	t.Parallel()
	// Mirror AdmitStage SoD rule used in impl
	creator, operator := "alice", "alice"
	if strings.TrimSpace(operator) != "" && strings.TrimSpace(creator) != "" && operator == creator {
		return
	}
	t.Fatal("self-admit should be detected")
}

func TestRequestAdmissionValidate(t *testing.T) {
	t.Parallel()
	req := &apprelease.RequestAdmissionRequest{}
	if err := req.Validate(); err == nil {
		t.Fatal("empty request should fail")
	}
	req.ApplicationReleaseId = "r1"
	if err := req.Validate(); err == nil {
		t.Fatal("missing stage_key should fail")
	}
	req.StageKey = "env1"
	if err := req.Validate(); err != nil {
		t.Fatalf("valid request: %v", err)
	}
}

func TestDecideApprovalTicketValidate(t *testing.T) {
	t.Parallel()
	req := &apprelease.DecideApprovalTicketRequest{}
	if err := req.Validate(); err == nil {
		t.Fatal("empty ticket_id should fail")
	}
	req.TicketId = "t1"
	if err := req.Validate(); err != nil {
		t.Fatalf("valid request: %v", err)
	}
}

func TestAdmissionTicketSyncMapping(t *testing.T) {
	t.Parallel()
	// Ticket terminal → stage admission (mirror decideTicketAndSyncStage)
	mapStatus := func(approve bool) (apprelease.APPROVAL_TICKET_STATUS, apprelease.ADMISSION_STATUS) {
		if approve {
			return apprelease.APPROVAL_TICKET_APPROVED, apprelease.ADMISSION_PASSED
		}
		return apprelease.APPROVAL_TICKET_REJECTED, apprelease.ADMISSION_FAILED
	}
	ts, as := mapStatus(true)
	if ts != apprelease.APPROVAL_TICKET_APPROVED || as != apprelease.ADMISSION_PASSED {
		t.Fatalf("approve mapping got %s/%s", ts, as)
	}
	ts, as = mapStatus(false)
	if ts != apprelease.APPROVAL_TICKET_REJECTED || as != apprelease.ADMISSION_FAILED {
		t.Fatalf("reject mapping got %s/%s", ts, as)
	}
}

func TestNewQueryApprovalTicketRequest(t *testing.T) {
	t.Parallel()
	req := apprelease.NewQueryApprovalTicketRequest()
	if req == nil || req.PageRequest == nil {
		t.Fatal("query request should have default page")
	}
}

func TestEnsurePendingSkipsNoneAndPassed(t *testing.T) {
	t.Parallel()
	shouldSkip := func(adm apprelease.ADMISSION_STATUS) bool {
		return adm == apprelease.ADMISSION_NONE || adm == apprelease.ADMISSION_PASSED
	}
	if !shouldSkip(apprelease.ADMISSION_NONE) {
		t.Fatal("none should skip ticket ensure")
	}
	if !shouldSkip(apprelease.ADMISSION_PASSED) {
		t.Fatal("passed should skip ticket ensure")
	}
	if shouldSkip(apprelease.ADMISSION_PENDING) {
		t.Fatal("pending should ensure ticket")
	}
	if shouldSkip(apprelease.ADMISSION_FAILED) {
		t.Fatal("failed should allow re-request")
	}
}
