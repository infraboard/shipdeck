package common

import "testing"

func TestParseRepoWebBase(t *testing.T) {
	base, kind, ok := ParseRepoWebBase("https://github.com/acme/demo.git")
	if !ok || base != "https://github.com/acme/demo" || kind != RepoBrowseGitHub {
		t.Fatalf("github got %q %q %v", base, kind, ok)
	}
	base, kind, ok = ParseRepoWebBase("git@gitlab.com:group/proj.git")
	if !ok || base != "https://gitlab.com/group/proj" || kind != RepoBrowseGitLab {
		t.Fatalf("gitlab got %q %q %v", base, kind, ok)
	}
}

func TestToRepoRelativePath(t *testing.T) {
	cases := []struct{ in, ws, want string }{
		{"/workspace/main.go", "/workspace", "main.go"},
		{"/workspace/shared/demo-gateway/pkg/a.go", "", "pkg/a.go"},
		{"pkg/a.go", "/workspace", "pkg/a.go"},
		{"/tmp/x/main.go", "", "tmp/x/main.go"},
	}
	for _, c := range cases {
		if got := ToRepoRelativePath(c.in, c.ws); got != c.want {
			t.Fatalf("ToRepoRelativePath(%q,%q)=%q want %q", c.in, c.ws, got, c.want)
		}
	}
}

func TestBuildSourceBrowseURL(t *testing.T) {
	u := BuildSourceBrowseURL("https://github.com/acme/demo.git", "abc123", "/workspace/main.go", 52)
	want := "https://github.com/acme/demo/blob/abc123/main.go#L52"
	if u != want {
		t.Fatalf("got %q want %q", u, want)
	}
	u = BuildSourceBrowseURL("https://gitlab.com/g/p.git", "main", "cmd/root.go", 10)
	want = "https://gitlab.com/g/p/-/blob/main/cmd/root.go#L10"
	if u != want {
		t.Fatalf("gitlab got %q want %q", u, want)
	}
	u = BuildSourceBrowseURLWithSub("https://github.com/infraboard/examples.git", "deadbeef", "main.go", "demo-gateway", 52)
	want = "https://github.com/infraboard/examples/blob/deadbeef/demo-gateway/main.go#L52"
	if u != want {
		t.Fatalf("subpath got %q want %q", u, want)
	}
}
