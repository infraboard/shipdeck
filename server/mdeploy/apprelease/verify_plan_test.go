package apprelease

import "testing"

func TestResolveSuiteCheckout(t *testing.T) {
	t.Parallel()
	own := ResolveSuiteCheckout("e2e", "", "tests/e2e", "", "https://git.example/app.git", "abc", "main", "main")
	if own.External || own.RepoURL != "https://git.example/app.git" || own.GitRef != "abc" {
		t.Fatalf("%#v", own)
	}
	ext := ResolveSuiteCheckout("integration", "https://git.example/qa.git", ".", "", "https://git.example/app.git", "abc", "", "main")
	if !ext.External || ext.GitRef != "" {
		t.Fatalf("%#v", ext)
	}
	pinned := ResolveSuiteCheckout("api", "", "api", "v1", "https://git.example/app.git", "abc", "", "main")
	if pinned.GitRef != "v1" {
		t.Fatalf("%#v", pinned)
	}
}

func TestSettleRunningRun(t *testing.T) {
	t.Parallel()
	run := TrackRun{Status: "running", PipelineTaskId: "t1"}
	if next, ok := SettleRunningRun(run, false, false, "", ""); ok || next.Status != "running" {
		t.Fatal("unfinished task stays running")
	}
	if next, ok := SettleRunningRun(run, false, false, "已有符合本阶段的证据", ""); !ok || next.Status != "passed" {
		t.Fatal("evidence passes before the task ends")
	}
	if next, ok := SettleRunningRun(run, true, false, "", "还没有这一阶段的入口地址\nlog"); !ok || next.Note != "还没有这一阶段的入口地址" {
		t.Fatalf("%#v", next)
	}
	if next, ok := SettleRunningRun(run, true, true, "", ""); !ok || next.Note != "跑完了，但没有本阶段的成功证据" {
		t.Fatalf("%#v", next)
	}
	done := TrackRun{Status: "passed", Note: "keep"}
	if next, ok := SettleRunningRun(done, true, false, "", "x"); ok || next.Note != "keep" {
		t.Fatal("settled run stays")
	}
}

func TestVerifyAccountEnvType(t *testing.T) {
	t.Parallel()
	if VerifyAccountEnvType("prod") != "prod" || VerifyAccountEnvType("pre") != "pre" {
		t.Fatal("prod and pre keep their binding")
	}
	if VerifyAccountEnvType("dev") != "test" || VerifyAccountEnvType("staging") != "test" {
		t.Fatal("other environments use the test account")
	}
	if TrackSuiteOwner("api") != "service" || TrackSuiteOwner("e2e") != "application" {
		t.Fatal("owner")
	}
}

func TestExternalSuiteGrouping(t *testing.T) {
	t.Parallel()
	if SuiteRepoExternal("", "https://git.example/app.git") {
		t.Fatal("empty location stays in the application repo")
	}
	if SuiteRepoExternal("https://git.example/app.git", "https://git.example/app") {
		t.Fatal(".git suffix is the same repository")
	}
	if !SuiteRepoExternal("https://git.example/qa.git", "https://git.example/app.git") {
		t.Fatal("another repository is external")
	}
	a := ExternalSuiteGroupKey("https://git.example/qa.git", "scan/", "")
	b := ExternalSuiteGroupKey("https://git.example/qa", "/scan", "")
	if a != b {
		t.Fatalf("same address must group together: %q %q", a, b)
	}
	pinned := ExternalSuiteGroupKey("https://git.example/qa.git", "scan", "v1")
	if pinned == a {
		t.Fatal("pinned ref is a different suite")
	}
	if ExternalSuiteSubjectKey("https://git.example/qa.git", "scan", "") != ExternalSuiteSubjectKey("https://git.example/qa", "scan", "") {
		t.Fatal("subject key follows the address")
	}
}

func TestEvidenceMatchesPhase(t *testing.T) {
	t.Parallel()
	payload := map[string]any{"environment_id": "env-1", "phase": "formal"}
	if !EvidenceMatchesTrack("e2e", "", "", payload, "e2e", "env-1", "stage", true) {
		t.Fatal("stage reads as formal")
	}
	if EvidenceMatchesTrack("e2e", "", "", map[string]any{"environment_id": "env-1", "phase": "pre"}, "e2e", "env-1", "formal", true) {
		t.Fatal("pre must not satisfy formal")
	}
	if !EvidenceMatchesTrack("dast", "", "", map[string]any{}, "security", "env-1", "formal", false) {
		t.Fatal("build-time evidence without url")
	}
	if EvidenceMatchesTrack("dast", "", "", map[string]any{}, "security", "env-1", "formal", true) {
		t.Fatal("needs url requires environment")
	}
	if TrackNeedsDeployedURL("functional") {
		t.Fatal("functional uses build evidence")
	}
	if !TrackNeedsDeployedURL("api") || !TrackNeedsDeployedURL("e2e") || !TrackNeedsDeployedURL("security") {
		t.Fatal("deployed tracks need an entry")
	}
	if !EvidenceMatchesTrack("functional", "", "", map[string]any{}, "functional", "env-1", "formal", TrackNeedsDeployedURL("functional")) {
		t.Fatal("functional build evidence counts")
	}
	if AcceptedEvidenceNote(map[string]any{}) != NoteBuildEvidence {
		t.Fatal("empty environment is build evidence")
	}
	if AcceptedEvidenceNote(map[string]any{"environment_id": "env-1"}) != NotePhaseEvidence {
		t.Fatal("environment evidence is this phase")
	}
	if EvidenceMatchesTrack("e2e", "", "", map[string]any{"environment_id": "other", "phase": "formal"}, "e2e", "env-1", "formal", true) {
		t.Fatal("other environment does not match")
	}
}

func TestMemberSuiteGap(t *testing.T) {
	t.Parallel()
	if MemberSuiteGap("functional", "critical", false) != NoteNoSuiteLocation {
		t.Fatal("functional without a location is not a failure")
	}
	if MemberSuiteGap("api", "high", false) != NoteNoSuiteLocation {
		t.Fatal("non-critical api member is 无入口")
	}
	if MemberSuiteGap("api", "critical", false) != "" || !MemberRequiresSuite("api", "critical", false) {
		t.Fatal("critical api member keeps the row pending")
	}
	if MemberSuiteGap("api", "critical", true) != "" || MemberRequiresSuite("e2e", "critical", true) {
		t.Fatal("located suite is not a gap")
	}
}

func TestMissingPhaseEntries(t *testing.T) {
	t.Parallel()
	port := 8080
	zero := 0
	missing := MissingPhaseEntries([]PhaseEntryMember{
		{Name: "shop-api", Port: &port, URL: ""},
		{Name: "worker", Port: nil, URL: ""},
		{Name: "batch", Port: &zero, URL: ""},
		{Name: "web", Port: &port, URL: "http://web"},
	})
	if len(missing) != 1 || missing[0] != "shop-api" {
		t.Fatalf("%#v", missing)
	}
}

func TestPublicEntryRequired(t *testing.T) {
	t.Parallel()
	port := 8080
	if !PublicEntryRequired(&port, true) {
		t.Fatal("serving member with a port needs an entry")
	}
	if PublicEntryRequired(&port, false) || PublicEntryRequired(nil, true) {
		t.Fatal("a member without north-south traffic does not need a public entry")
	}
}

func TestMissingCommandDoesNotFail(t *testing.T) {
	t.Parallel()
	run := TrackRun{Status: "running", PipelineTaskId: "t1"}
	next, ok := SettleRunningRun(run, true, false, "", "verify.yaml has no command for e2e")
	if !ok || next.Status != "not_run" || next.Note != NoteMissingCommand {
		t.Fatalf("%#v", next)
	}
	if MissingVerifyCommand("别的失败") {
		t.Fatal("ordinary failure still fails")
	}
}
