package application

import (
	"net/url"
	"strings"
)

// NormalizeRepoPath 将 GitLab path_with_namespace 或仓库 URL 归一化为「group/proj」形式（去 .git、首尾 /）。
func NormalizeRepoPath(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	// 已是 path_with_namespace（无 scheme）
	if !strings.Contains(raw, "://") && !strings.HasPrefix(raw, "git@") && !strings.Contains(raw, "@") {
		return trimGitSuffix(strings.Trim(raw, "/"))
	}
	return RepoPathFromURL(raw)
}

// RepoPathFromURL 从 clone URL 提取 path_with_namespace。
// 支持 https://host/g/p.git、git@host:g/p.git、ssh://git@host/g/p.git。
func RepoPathFromURL(repoURL string) string {
	repoURL = strings.TrimSpace(repoURL)
	if repoURL == "" {
		return ""
	}
	// git@host:group/proj.git
	if strings.HasPrefix(repoURL, "git@") {
		_, rest, ok := strings.Cut(repoURL, ":")
		if !ok {
			return ""
		}
		return trimGitSuffix(strings.Trim(rest, "/"))
	}
	u, err := url.Parse(repoURL)
	if err != nil || u == nil {
		return ""
	}
	p := strings.Trim(u.Path, "/")
	// ssh://git@host/group/proj.git → Path already /group/proj.git
	return trimGitSuffix(p)
}

// MatchRepoURLPath 判断应用的 repo_url 是否对应该 path_with_namespace。
func MatchRepoURLPath(repoURL, pathWithNamespace string) bool {
	want := NormalizeRepoPath(pathWithNamespace)
	if want == "" {
		return false
	}
	got := NormalizeRepoPath(repoURL)
	if got == "" {
		return false
	}
	return strings.EqualFold(got, want)
}

func trimGitSuffix(p string) string {
	p = strings.TrimSpace(p)
	p = strings.TrimSuffix(p, ".git")
	p = strings.TrimSuffix(p, ".GIT")
	return strings.Trim(p, "/")
}
