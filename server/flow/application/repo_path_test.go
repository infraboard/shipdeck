package application

import "testing"

func TestRepoPathFromURL(t *testing.T) {
	cases := []struct {
		in, want string
	}{
		{"https://gitlab.com/group/proj.git", "group/proj"},
		{"https://gitlab.com/group/sub/proj", "group/sub/proj"},
		{"git@gitlab.com:group/proj.git", "group/proj"},
		{"ssh://git@gitlab.com/group/proj.git", "group/proj"},
		{"http://git.example.com/a/b.git", "a/b"},
		{"", ""},
	}
	for _, c := range cases {
		if got := RepoPathFromURL(c.in); got != c.want {
			t.Fatalf("RepoPathFromURL(%q)=%q want %q", c.in, got, c.want)
		}
	}
}

func TestNormalizeRepoPath(t *testing.T) {
	if got := NormalizeRepoPath("group/proj.git"); got != "group/proj" {
		t.Fatalf("got %q", got)
	}
	if got := NormalizeRepoPath("/group/proj/"); got != "group/proj" {
		t.Fatalf("got %q", got)
	}
}

func TestMatchRepoURLPath(t *testing.T) {
	if !MatchRepoURLPath("https://gitlab.com/Acme/App.git", "acme/app") {
		t.Fatal("expected case-insensitive match")
	}
	if MatchRepoURLPath("https://gitlab.com/a/b.git", "a/c") {
		t.Fatal("expected no match")
	}
}
