package common

import (
	"net/url"
	"strings"
)

// RepoBrowseKind SCM 风格，决定 blob URL 模板。
type RepoBrowseKind string

const (
	RepoBrowseGitHub    RepoBrowseKind = "github"
	RepoBrowseGitLab    RepoBrowseKind = "gitlab"
	RepoBrowseGitee     RepoBrowseKind = "gitee"
	RepoBrowseBitbucket RepoBrowseKind = "bitbucket"
)

// ParseRepoWebBase 将 clone URL 转为 https 浏览根（无尾斜杠）。
func ParseRepoWebBase(repoURL string) (webBase string, kind RepoBrowseKind, ok bool) {
	repoURL = strings.TrimSpace(repoURL)
	if repoURL == "" {
		return "", "", false
	}
	var host, path string
	if strings.HasPrefix(repoURL, "git@") {
		_, rest, cutOK := strings.Cut(repoURL, ":")
		if !cutOK {
			return "", "", false
		}
		host = strings.TrimPrefix(repoURL[:strings.Index(repoURL, ":")], "git@")
		path = rest
	} else {
		raw := repoURL
		if !strings.Contains(raw, "://") {
			raw = "https://" + raw
		}
		u, err := url.Parse(raw)
		if err != nil || u == nil {
			return "", "", false
		}
		host = u.Hostname()
		path = strings.Trim(u.Path, "/")
	}
	path = strings.TrimSuffix(path, ".git")
	path = strings.TrimSuffix(path, ".GIT")
	path = strings.Trim(path, "/")
	if host == "" || path == "" {
		return "", "", false
	}
	return "https://" + host + "/" + path, DetectScmKind(host), true
}

// DetectScmKind 按 hostname 推断。
func DetectScmKind(host string) RepoBrowseKind {
	h := strings.ToLower(strings.TrimSpace(host))
	switch {
	case h == "github.com" || strings.HasSuffix(h, ".github.com"):
		return RepoBrowseGitHub
	case h == "gitee.com" || strings.HasSuffix(h, ".gitee.com"):
		return RepoBrowseGitee
	case strings.Contains(h, "bitbucket"):
		return RepoBrowseBitbucket
	case h == "gitlab.com" || strings.Contains(h, "gitlab"):
		return RepoBrowseGitLab
	default:
		return RepoBrowseGitLab
	}
}

// ToRepoRelativePath 去掉 /workspace、/workspace/shared/<repo>/ 等前缀。
func ToRepoRelativePath(filePath, workspace string) string {
	p := strings.ReplaceAll(strings.TrimSpace(filePath), "\\", "/")
	p = strings.TrimPrefix(p, "file://")
	if p == "" {
		return ""
	}
	if m := strings.TrimPrefix(p, "/workspace/shared/"); m != p {
		if i := strings.Index(m, "/"); i >= 0 {
			return strings.TrimPrefix(m[i+1:], "./")
		}
		return ""
	}
	ws := strings.TrimRight(strings.ReplaceAll(strings.TrimSpace(workspace), "\\", "/"), "/")
	for _, pref := range []string{ws, "/workspace"} {
		if pref == "" {
			continue
		}
		if p == pref {
			return ""
		}
		if strings.HasPrefix(p, pref+"/") {
			return strings.TrimPrefix(p[len(pref)+1:], "./")
		}
	}
	if strings.HasPrefix(p, "/") {
		parts := strings.Split(strings.Trim(p, "/"), "/")
		for i, part := range parts {
			if strings.EqualFold(part, "workspace") {
				rest := parts[i+1:]
				if len(rest) >= 2 && rest[0] == "shared" {
					rest = rest[2:]
				}
				return strings.Join(rest, "/")
			}
		}
		return strings.Trim(p, "/")
	}
	return strings.TrimPrefix(p, "./")
}

// JoinRepoSubPath 将相对路径拼到 monorepo 服务子目录下（已包含则不重复）。
func JoinRepoSubPath(rel, servicePath string) string {
	sp := strings.Trim(strings.ReplaceAll(strings.TrimSpace(servicePath), "\\", "/"), "/")
	p := strings.Trim(strings.ReplaceAll(strings.TrimSpace(rel), "\\", "/"), "/")
	if sp == "" || sp == "." {
		return p
	}
	if p == "" {
		return sp
	}
	if p == sp || strings.HasPrefix(p, sp+"/") {
		return p
	}
	return sp + "/" + p
}

// BuildSourceBrowseURL 生成指向 blob 的外链；path 为空时打开 tree。
func BuildSourceBrowseURL(repoURL, ref, filePath string, line int) string {
	return BuildSourceBrowseURLWithSub(repoURL, ref, filePath, "", line)
}

// BuildSourceBrowseURLWithSub 同 BuildSourceBrowseURL，并拼 monorepo 子路径。
func BuildSourceBrowseURLWithSub(repoURL, ref, filePath, servicePath string, line int) string {
	webBase, kind, ok := ParseRepoWebBase(repoURL)
	if !ok {
		return ""
	}
	ref = strings.TrimSpace(ref)
	if ref == "" {
		return ""
	}
	rel := JoinRepoSubPath(ToRepoRelativePath(filePath, ""), servicePath)
	encRef := strings.ReplaceAll(url.PathEscape(ref), "%2F", "/")
	if rel == "" {
		switch kind {
		case RepoBrowseGitLab:
			return webBase + "/-/tree/" + encRef
		case RepoBrowseBitbucket:
			return webBase + "/src/" + encRef + "/"
		default:
			return webBase + "/tree/" + encRef
		}
	}
	encPath := encodePathSegments(rel)
	var out string
	switch kind {
	case RepoBrowseGitLab:
		out = webBase + "/-/blob/" + encRef + "/" + encPath
		if line > 0 {
			out += "#L" + itoa(line)
		}
	case RepoBrowseBitbucket:
		out = webBase + "/src/" + encRef + "/" + encPath
		if line > 0 {
			out += "#lines-" + itoa(line)
		}
	default:
		out = webBase + "/blob/" + encRef + "/" + encPath
		if line > 0 {
			out += "#L" + itoa(line)
		}
	}
	return out
}

func encodePathSegments(p string) string {
	parts := strings.Split(p, "/")
	for i, s := range parts {
		parts[i] = url.PathEscape(s)
	}
	return strings.Join(parts, "/")
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b [16]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	return string(b[i:])
}

// PickBrowseRef SHA 优先，其次分支。
func PickBrowseRef(gitSHA, gitRef string) string {
	if s := strings.TrimSpace(gitSHA); s != "" {
		return s
	}
	return strings.TrimSpace(gitRef)
}
