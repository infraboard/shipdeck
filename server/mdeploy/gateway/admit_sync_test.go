package gateway

import (
	"strings"
	"testing"
	"time"
)

func TestApplyAdmitSnapshotIgnoresStaleGeneration(t *testing.T) {
	mem := map[string]string{"a": "h1"}
	next, gen, applied := ApplyAdmitSnapshot(3, mem, AdmitSnapshot{Generation: 3, Entries: []AdmitSnapshotEntry{{
		Id: "a", Op: AdmitOpUpsert, Hash: "h2",
	}}})
	if applied || gen != 3 || next["a"] != "h1" {
		t.Fatalf("stale applied=%v gen=%d mem=%v", applied, gen, next)
	}
}

func TestApplyAdmitSnapshotReplacesAndTombstones(t *testing.T) {
	mem := map[string]string{"keep": "h", "old": "h", "gone": "h", "stale": "h"}
	next, gen, applied := ApplyAdmitSnapshot(1, mem, AdmitSnapshot{
		Generation: 2,
		Entries: []AdmitSnapshotEntry{
			{Id: "keep", Op: AdmitOpUpsert, Hash: "h"},
			{Id: "old", Op: AdmitOpUpsert, Hash: "h2"},
			{Id: "gone", Op: AdmitOpDelete},
			{Id: "new", Op: AdmitOpUpsert, Hash: "hn"},
		},
	})
	if !applied || gen != 2 {
		t.Fatalf("applied=%v gen=%d", applied, gen)
	}
	if next["keep"] != "h" || next["old"] != "h2" || next["new"] != "hn" {
		t.Fatalf("%v", next)
	}
	if _, ok := next["gone"]; ok {
		t.Fatal("tombstone should drop memory")
	}
	if _, ok := next["stale"]; ok {
		t.Fatal("id missing from the new snapshot should leave memory")
	}
}

func TestFoldAdmitStatusRequiresEveryInstance(t *testing.T) {
	now := time.Now()
	rules := []AdmitRule{{
		Id: "r", Desired: AdmitDesiredActive, Hash: "h",
	}}
	folded, missing := FoldAdmitStatus(2, rules, nil, now)
	if folded[0].Status != AdmitStatusPending || len(missing) != 0 {
		t.Fatalf("no instance: %+v %v", folded[0], missing)
	}
	instances := []AdmitInstanceView{
		{InstanceId: "a", Generation: 2, Hashes: map[string]string{"r": "h"}, SeenAt: now},
		{InstanceId: "b", Generation: 1, Hashes: map[string]string{"r": "h"}, SeenAt: now},
	}
	folded, missing = FoldAdmitStatus(2, rules, instances, now)
	if folded[0].Status != AdmitStatusUpdatePending || len(missing) != 1 || missing[0] != "b" {
		t.Fatalf("partial %+v missing=%v", folded[0], missing)
	}
	instances[1].Generation = 2
	folded, missing = FoldAdmitStatus(2, rules, instances, now)
	if folded[0].Status != AdmitStatusEffective || len(missing) != 0 {
		t.Fatalf("all ack %+v %v", folded[0], missing)
	}
}

func TestFoldDeleteBecomesDeletedOnlyAfterAbsence(t *testing.T) {
	now := time.Now()
	rule := AdmitRule{Id: "r", Desired: AdmitDesiredDelete, Hash: "h"}
	folded, _ := FoldAdmitStatus(4, []AdmitRule{rule}, []AdmitInstanceView{
		{InstanceId: "a", Generation: 4, Hashes: map[string]string{"r": "h"}, SeenAt: now},
	}, now)
	if folded[0].Status != AdmitStatusDeletePending {
		t.Fatalf("still present %s", folded[0].Status)
	}
	folded, _ = FoldAdmitStatus(4, []AdmitRule{rule}, []AdmitInstanceView{
		{InstanceId: "a", Generation: 4, Hashes: map[string]string{}, SeenAt: now},
	}, now)
	if folded[0].Status != AdmitStatusDeleted {
		t.Fatalf("gone %s", folded[0].Status)
	}
}

func TestBuildSnapshotSkipsDeletedAndPurgeWaitsSevenDays(t *testing.T) {
	gone := time.Now().Add(-8 * 24 * time.Hour)
	recent := time.Now().Add(-time.Hour)
	rules := []AdmitRule{
		{Id: "live", Desired: AdmitDesiredActive, Hash: "h", RouteId: "lane", Mode: AdmitModeHeader, Key: "X", Values: []string{"u"}, ReleaseTag: "t", Priority: 1},
		{Id: "tomb", Desired: AdmitDesiredDelete, Hash: "h"},
		{Id: "old", Desired: AdmitDesiredDelete, DeletedAt: &gone, Status: AdmitStatusDeleted},
		{Id: "fresh", Desired: AdmitDesiredDelete, DeletedAt: &recent},
	}
	snap := BuildAdmitSnapshot(3, "https://issuer.example/jwks", "", "", rules)
	if len(snap.Entries) != 2 {
		t.Fatalf("entries %+v", snap.Entries)
	}
	ids := AdmitPurgeIDs(rules, time.Now())
	if len(ids) != 1 || ids[0] != "old" {
		t.Fatalf("purge %v", ids)
	}
}

func TestMatchHeaderStampPicksHigherPriority(t *testing.T) {
	rules := []AdmitRule{
		{RouteId: "lane", Mode: AdmitModeHeader, Key: "X-Shop", Values: []string{"u1"}, ReleaseTag: "sess", Priority: AdmitPrioritySession, Desired: AdmitDesiredActive},
		{RouteId: "lane", Mode: AdmitModeHeader, Key: "X-Shop", Values: []string{"u1"}, ReleaseTag: "prog", Priority: AdmitPriorityProgram, Desired: AdmitDesiredActive},
		{RouteId: "lane", Mode: AdmitModeJWT, Key: "X-Shop", Values: []string{"u1"}, ReleaseTag: "jwt", Priority: 9, Desired: AdmitDesiredActive},
	}
	tag, ok := MatchHeaderStamp("lane", "X-Shop", "u1", rules)
	if !ok || tag != "prog" {
		t.Fatalf("tag %s ok %v", tag, ok)
	}
	if _, ok := MatchHeaderStamp("lane", "X-Shop", "other", rules); ok {
		t.Fatal("miss should not stamp")
	}
}

func TestMatchJwtStampUsesClaimAndIgnoresOtherModes(t *testing.T) {
	rules := []AdmitRule{
		{RouteId: "lane", Mode: AdmitModeJWT, Key: "sub", Values: []string{"u1"}, ReleaseTag: "sess", Priority: AdmitPrioritySession, Desired: AdmitDesiredActive},
		{RouteId: "lane", Mode: AdmitModeJWT, Key: "sub", Values: []string{"u1"}, ReleaseTag: "prog", Priority: AdmitPriorityProgram, Desired: AdmitDesiredActive},
		{RouteId: "lane", Mode: AdmitModeHeader, Key: "sub", Values: []string{"u1"}, ReleaseTag: "hdr", Priority: 9, Desired: AdmitDesiredActive},
		{RouteId: "lane", Mode: AdmitModeUserCenter, Key: "sub", Values: []string{"u1"}, ReleaseTag: "uc", Priority: 9, Desired: AdmitDesiredActive},
	}
	tag, ok := MatchJwtStamp("lane", "sub", "u1", rules)
	if !ok || tag != "prog" {
		t.Fatalf("tag %s ok %v", tag, ok)
	}
	if _, ok := MatchJwtStamp("lane", "tenant", "u1", rules); ok {
		t.Fatal("other claim should not stamp")
	}
}

func TestValidateAdmitJwks(t *testing.T) {
	if err := ValidateAdmitJwks(AdmitModeHeader, ""); err != nil {
		t.Fatal(err)
	}
	if err := ValidateAdmitJwks(AdmitModeJWT, "https://issuer.example/jwks.json"); err != nil {
		t.Fatal(err)
	}
	if err := ValidateAdmitJwks(AdmitModeJWT, "not-a-url"); err == nil {
		t.Fatal("jwt mode requires a JWKS url")
	}
}

func TestAdmitSyncBusy(t *testing.T) {
	now := time.Now()
	if !AdmitSyncBusy(true, now.Add(-time.Second), now) {
		t.Fatal("lease should hold")
	}
	if AdmitSyncBusy(true, now.Add(-AdmitSyncLease), now) {
		t.Fatal("expired lease should allow another sync")
	}
}

func TestBuildAdmitSyncReadout(t *testing.T) {
	mount := BuildAdmitSyncReadout(AdmitModeHeader, 1, true, "已发起同步，但还没有配置数据面回调地址，插件无法拉取快照。状态会停在未生效", nil, 0, 1)
	if mount.Phase != "mount_failed" || mount.Steps[1].State != "failed" || mount.Steps[1].Text == "" {
		t.Fatalf("%+v", mount)
	}
	lease := BuildAdmitSyncReadout(AdmitModeHeader, 1, false, "上一轮同步未在租约内收到全部实例确认", []string{"worker-1"}, 0, 1)
	if lease.Phase != "ack_failed" || lease.Steps[2].State != "failed" || !strings.Contains(lease.Steps[2].Text, "worker-1") {
		t.Fatalf("%+v", lease)
	}
	ok := BuildAdmitSyncReadout(AdmitModeHeader, 2, false, "", nil, 1, 0)
	if ok.Phase != "confirmed" || ok.Steps[3].State != "done" {
		t.Fatalf("%+v", ok)
	}
	waiting := BuildAdmitSyncReadout(AdmitModeHeader, 2, true, "", []string{"worker-2"}, 0, 1)
	if waiting.Phase != "syncing" || waiting.Steps[2].State != "current" {
		t.Fatalf("%+v", waiting)
	}
}

func TestAdmitUnsyncedCount(t *testing.T) {
	n := AdmitUnsyncedCount([]AdmitRule{
		{Status: AdmitStatusEffective},
		{Status: AdmitStatusDeleted},
		{Status: AdmitStatusPending},
		{Status: AdmitStatusDeletePending},
	})
	if n != 2 {
		t.Fatalf("unsynced=%d", n)
	}
}

func TestShouldRetryAdmitSync(t *testing.T) {
	now := time.Now()
	if ShouldRetryAdmitSync(true, now, "err", 1, now) {
		t.Fatal("busy lock should wait")
	}
	if ShouldRetryAdmitSync(false, time.Time{}, "", 0, now) {
		t.Fatal("idle and clean should skip")
	}
	if !ShouldRetryAdmitSync(false, time.Time{}, "网关还连不上平台", 0, now) {
		t.Fatal("last error should retry")
	}
	if !ShouldRetryAdmitSync(false, time.Time{}, "", 2, now) {
		t.Fatal("unsynced should retry")
	}
	if !ShouldRetryAdmitSync(true, now.Add(-AdmitSyncLease-time.Second), "err", 0, now) {
		t.Fatal("expired lock should retry")
	}
	if AdmitMountFailed("") || !AdmitMountFailed("还没有配置数据面回调地址") {
		t.Fatal("callback missing is mount failed")
	}
	if AdmitMountFailed("上一轮同步未在租约内收到全部实例确认") {
		t.Fatal("ack timeout is not mount failed")
	}
}

func TestSummarizeAdmitNodesDropsStale(t *testing.T) {
	now := time.Now()
	nodes := SummarizeAdmitNodes(2, []AdmitInstanceView{
		{InstanceId: "old", Generation: 2, SeenAt: now.Add(-3 * time.Minute)},
		{InstanceId: "live", Generation: 1, SeenAt: now.Add(-time.Minute)},
	}, now)
	if len(nodes) != 2 || nodes[0].Id != "live" || !nodes[0].Live || nodes[0].Current {
		t.Fatalf("live behind: %+v", nodes)
	}
	if nodes[1].Id != "old" || nodes[1].Live {
		t.Fatalf("stale: %+v", nodes[1])
	}
}
