package dockerrunner

import (
	"fmt"
	"path/filepath"
	"strings"
)

// deriveGitRepoNameFromURL returns the last path segment of the URL, without .git (best-effort).
func deriveGitRepoNameFromURL(raw string) string {
	u := strings.TrimSpace(strings.TrimSuffix(raw, "/"))
	if i := strings.IndexAny(u, "?#"); i >= 0 {
		u = u[:i]
	}
	u = strings.TrimSuffix(u, ".git")
	u = strings.TrimSpace(u)
	if u == "" {
		return ""
	}
	idx := strings.LastIndex(u, "/")
	if idx >= 0 && idx < len(u)-1 {
		return strings.TrimSpace(u[idx+1:])
	}
	return u
}

func validateGitRepoName(name string) error {
	s := strings.TrimSpace(name)
	if s == "" {
		return fmt.Errorf("empty (set git_repo_name or use a git_url with a recognizable repository name)")
	}
	if s == "." || s == ".." {
		return fmt.Errorf("invalid name %q", s)
	}
	if strings.ContainsAny(s, `/\:`) {
		return fmt.Errorf("must not contain path separators or %q", `:\/`)
	}
	if filepath.Clean(s) != s {
		return fmt.Errorf("invalid name %q", name)
	}
	return nil
}
