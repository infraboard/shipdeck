package trigger

import "testing"

func TestMatchHitServices_LongestPath(t *testing.T) {
	services := []ServicePathInfo{
		{ID: "root", Name: "root", Path: "/"},
		{ID: "api", Name: "api", Path: "/server"},
		{ID: "svc", Name: "svc", Path: "/server/service"},
		{ID: "web", Name: "web", Path: "/web"},
	}
	hit := MatchHitServices(services, []string{
		"server/service/main.go",
		"web/src/App.vue",
		"README.md",
	})
	if len(hit) != 3 {
		t.Fatalf("expected 3 hits (svc, web, root), got %d %#v", len(hit), hit)
	}
	ids := map[string]bool{}
	for _, h := range hit {
		ids[h.ID] = true
	}
	if !ids["svc"] || !ids["web"] || !ids["root"] {
		t.Fatalf("unexpected hits: %#v", hit)
	}
	if ids["api"] {
		t.Fatal("api should lose to longer /server/service")
	}
}

func TestMatchHitServices_EmptyChanged(t *testing.T) {
	services := []ServicePathInfo{{ID: "api", Path: "/server"}}
	if got := MatchHitServices(services, nil); got != nil {
		t.Fatalf("expected nil, got %#v", got)
	}
}

func TestServicePathIncludeGlob(t *testing.T) {
	if ServicePathIncludeGlob("/server") != "server/**" {
		t.Fatal(ServicePathIncludeGlob("/server"))
	}
	if ServicePathIncludeGlob("/") != "**" {
		t.Fatal(ServicePathIncludeGlob("/"))
	}
}
