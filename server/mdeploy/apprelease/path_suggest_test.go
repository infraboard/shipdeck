package apprelease

import (
	"strings"
	"testing"
)

func TestSuggestTargetPathStandard(t *testing.T) {
	t.Parallel()
	envs := []PathEnvCandidate{
		{Id: "p", Name: "prod", Type: "prod"},
		{Id: "d", Name: "dev", Type: "dev"},
		{Id: "t2", Name: "test-b", Type: "test"},
		{Id: "t1", Name: "test-a", Type: "test"},
	}
	res := SuggestTargetPathFromEnvs(PATH_PROFILE_STANDARD, envs)
	if !res.Soft {
		t.Fatal("suggest must be soft")
	}
	if len(res.Items) != 3 {
		t.Fatalf("want 3 stops (dev,test,prod), got %d %#v", len(res.Items), res.Items)
	}
	if res.Items[0].EnvironmentId != "d" || res.Items[1].EnvironmentId != "t1" || res.Items[2].EnvironmentId != "p" {
		t.Fatalf("unexpected order: %#v", res.Items)
	}
}

func TestSuggestTargetPathHotfix(t *testing.T) {
	t.Parallel()
	envs := []PathEnvCandidate{
		{Id: "d", Name: "dev", Type: "dev"},
		{Id: "t", Name: "test", Type: "test"},
		{Id: "s", Name: "staging", Type: "staging"},
		{Id: "p", Name: "prod", Type: "prod"},
	}
	res := SuggestTargetPathFromEnvs(PATH_PROFILE_HOTFIX, envs)
	if len(res.Items) != 2 {
		t.Fatalf("hotfix want 2 stops, got %d", len(res.Items))
	}
	if res.Items[0].EnvironmentId != "t" || res.Items[1].EnvironmentId != "p" {
		t.Fatalf("hotfix want test→prod, got %#v", res.Items)
	}
	if len(res.Items) > hotfixMaxSuggestedStops {
		t.Fatal("hotfix must not exceed max stops")
	}
}

func TestSuggestTargetPathHotfixProdOnly(t *testing.T) {
	t.Parallel()
	envs := []PathEnvCandidate{
		{Id: "d", Name: "dev", Type: "dev"},
		{Id: "p", Name: "prod", Type: "prod"},
	}
	res := SuggestTargetPathFromEnvs(PATH_PROFILE_HOTFIX, envs)
	if len(res.Items) != 1 || res.Items[0].EnvironmentId != "p" {
		t.Fatalf("want prod-only, got %#v", res.Items)
	}
}

func TestSuggestTargetPathEmpty(t *testing.T) {
	t.Parallel()
	res := SuggestTargetPathFromEnvs(PATH_PROFILE_HOTFIX, nil)
	if len(res.Items) != 0 || res.Hint == "" {
		t.Fatalf("empty envs should hint, got %#v", res)
	}
}

func TestSuggestTargetPathHotfixSkipsPre(t *testing.T) {
	t.Parallel()
	envs := []PathEnvCandidate{
		{Id: "pre", Name: "pre", Type: "pre"},
		{Id: "s", Name: "staging", Type: "staging"},
	}
	res := SuggestTargetPathFromEnvs(PATH_PROFILE_HOTFIX, envs)
	if len(res.Items) != 1 || res.Items[0].Type != "staging" {
		t.Fatalf("hotfix should not land on a pre environment: %#v", res.Items)
	}
}

func TestSuggestTargetPathSkipsPreEnvironment(t *testing.T) {
	t.Parallel()
	envs := []PathEnvCandidate{
		{Id: "d", Name: "dev", Type: "dev"},
		{Id: "pre", Name: "pre", Type: "pre"},
		{Id: "p", Name: "prod", Type: "prod"},
	}
	res := SuggestTargetPathFromEnvs(PATH_PROFILE_STANDARD, envs)
	if len(res.Items) != 2 || res.Items[0].Type != "dev" || res.Items[1].Type != "prod" {
		t.Fatalf("pre is not a path station: %#v", res.Items)
	}
}

func TestSuggestTargetPathCustomOrder(t *testing.T) {
	t.Parallel()
	envs := []PathEnvCandidate{
		{Id: "1", Name: "a-prod", Type: "prod"},
		{Id: "2", Name: "b-test", Type: "test"},
		{Id: "3", Name: "c-dev", Type: "dev"},
	}
	res := SuggestTargetPathFromEnvs(PATH_PROFILE_STANDARD, envs, []string{"prod", "test"})
	if len(res.Items) != 2 || res.Items[0].Type != "prod" || res.Items[1].Type != "test" {
		t.Fatalf("items=%+v hint=%s", res.Items, res.Hint)
	}
	if !strings.Contains(res.Hint, "空间自定义") {
		t.Fatalf("hint=%s", res.Hint)
	}
}
