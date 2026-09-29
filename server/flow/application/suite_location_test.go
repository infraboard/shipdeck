package application

import "testing"

func TestNormalizeSuiteLocations(t *testing.T) {
	t.Parallel()
	got, err := NormalizeSuiteLocations([]SuiteLocation{
		{Kind: "E2E", Path: "/tests/e2e/", AgentEnvName: "local"},
		{Kind: "loadtest", Path: ".", RepoURL: "https://git.example.com/qa/load.git", AgentEnvName: "perf"},
		{Kind: "security"},
	}, "application")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].Kind != SUITE_E2E || got[0].Path != "tests/e2e" || got[0].AgentEnvName != "local" || got[1].AgentEnvName != "perf" || got[1].Path != "." {
		t.Fatalf("%#v", got)
	}
	if _, err := NormalizeSuiteLocations([]SuiteLocation{{Kind: "api", Path: "tests"}}, "application"); err == nil {
		t.Fatal("api is a service suite")
	}
	if _, err := NormalizeSuiteLocations([]SuiteLocation{{Kind: "e2e", Path: "../secret"}}, "application"); err == nil {
		t.Fatal("path escape")
	}
	if _, err := NormalizeSuiteLocations([]SuiteLocation{{Kind: "functional", AgentEnvName: "build"}}, "service"); err == nil {
		t.Fatal("agent without location")
	}
	locs, err := NormalizeSuiteLocations([]SuiteLocation{{Kind: "api", Path: "api-tests", GitRef: "v1", AgentEnvName: "local"}}, "service")
	if err != nil || len(locs) != 1 || locs[0].AgentEnvName != "local" {
		t.Fatalf("%v %#v", err, locs)
	}
}

func TestMergeLocatedKindsSkipsUnitTest(t *testing.T) {
	t.Parallel()
	app := &Application{}
	app.SuiteLocations = []SuiteLocation{{Kind: SUITE_E2E, Path: "e2e"}}
	svc := &AppService{}
	svc.SuiteLocations = []SuiteLocation{
		{Kind: SUITE_UNIT_TEST, Path: "."},
		{Kind: SUITE_API, RepoURL: "git@git.example.com:qa/api.git"},
	}
	got := MergeLocatedKinds([]*Application{app}, []*AppService{svc})
	if !got[SUITE_E2E] || !got[SUITE_API] || got[SUITE_UNIT_TEST] {
		t.Fatalf("%#v", got)
	}
}
