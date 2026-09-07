package main

import (
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/infraboard/shipdeck/plugins/git/common"
)

func main() {
	cfg, err := loadConfig()
	if err != nil {
		common.Fatal(err)
	}
	cleanup, err := cfg.setupAuth()
	if err != nil {
		common.Fatal(err)
	}
	defer cleanup()

	if err := cfg.cloneOrUpdate(); err != nil {
		_ = common.WriteOutputEnv(map[string]string{
			"status":  "failed",
			"git_url": cfg.URL,
			"error":   err.Error(),
		})
		common.Fatal(err)
	}

	commit, branch, remoteURL := cfg.inspect()
	out := map[string]string{
		"status":       "succeeded",
		"git_url":      cfg.URL,
		"git_ref":      cfg.Ref,
		"repo_name":    cfg.RepoName,
		"checkout_path": cfg.TargetDir,
		"commit_sha":   commit,
		"branch":       branch,
		"remote_url":   remoteURL,
	}
	if err := common.WriteOutputEnv(out); err != nil {
		common.Fatal(err)
	}
	fmt.Printf("[git_clone] ok path=%s commit=%s ref=%s\n", cfg.TargetDir, commit, cfg.Ref)
}

type config struct {
	URL          string
	Ref          string
	RepoName     string
	TargetDir    string
	Depth        int
	Submodules   bool
	Clean        bool
	Username     string
	Password     string
	SSHKey       string
	SSHKnownHosts string
	InsecureHost bool

	authURL    string // URL with embedded credentials (HTTPS)
	sshKeyFile string
	env        []string
}

func loadConfig() (*config, error) {
	shared := common.Env("SHARED_MOUNT", "/workspace/shared")
	rawURL := common.Env("git_url", common.Env("repo_url", ""))
	if rawURL == "" {
		return nil, fmt.Errorf("git_url is required")
	}

	ref := firstNonEmpty(
		common.Env("git_ref", ""),
		common.Env("git_branch", ""),
		common.Env("git_tag", ""),
		common.Env("git_commit", ""),
		"main",
	)

	repoName := common.Env("repo_name", common.Env("git_repo_name", ""))
	if repoName == "" {
		repoName = deriveRepoName(rawURL)
	}
	if err := validateRepoName(repoName); err != nil {
		return nil, fmt.Errorf("repo_name: %w", err)
	}

	target := common.Env("target_path", "")
	if target == "" {
		target = filepath.Join(shared, repoName)
	} else if !filepath.IsAbs(target) {
		target = filepath.Join(shared, target)
	}

	return &config{
		URL:           rawURL,
		Ref:           ref,
		RepoName:      repoName,
		TargetDir:     target,
		Depth:         common.EnvInt("depth", 1),
		Submodules:    common.EnvBool("submodules", false),
		Clean:         common.EnvBool("clean", false),
		Username:      common.Env("git_username", common.Env("username", "")),
		Password:      common.Env("git_password", common.Env("git_token", common.Env("password", ""))),
		SSHKey:        common.Env("ssh_private_key", ""),
		SSHKnownHosts: common.Env("ssh_known_hosts", ""),
		InsecureHost:  common.EnvBool("ssh_insecure_host", false),
		env:           os.Environ(),
	}, nil
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	return ""
}

func deriveRepoName(raw string) string {
	u := strings.TrimSpace(strings.TrimSuffix(raw, "/"))
	if i := strings.IndexAny(u, "?#"); i >= 0 {
		u = u[:i]
	}
	u = strings.TrimSuffix(u, ".git")
	if i := strings.LastIndex(u, ":"); i >= 0 && !strings.Contains(u[i:], "/") {
		// git@host:org/repo
		u = u[i+1:]
	}
	if i := strings.LastIndex(u, "/"); i >= 0 && i < len(u)-1 {
		return u[i+1:]
	}
	return u
}

func validateRepoName(name string) error {
	s := strings.TrimSpace(name)
	if s == "" || s == "." || s == ".." {
		return fmt.Errorf("invalid name %q", name)
	}
	if strings.ContainsAny(s, `/\:`) {
		return fmt.Errorf("must not contain path separators")
	}
	if filepath.Clean(s) != s {
		return fmt.Errorf("invalid name %q", name)
	}
	return nil
}

func (c *config) setupAuth() (func(), error) {
	noop := func() {}
	if c.SSHKey != "" {
		dir, err := os.MkdirTemp("", "git-ssh-*")
		if err != nil {
			return noop, err
		}
		keyPath := filepath.Join(dir, "id_rsa")
		key := c.SSHKey
		if !strings.HasSuffix(key, "\n") {
			key += "\n"
		}
		if err := os.WriteFile(keyPath, []byte(key), 0o600); err != nil {
			_ = os.RemoveAll(dir)
			return noop, err
		}
		c.sshKeyFile = keyPath

		sshCmd := fmt.Sprintf("ssh -i %s -o IdentitiesOnly=yes", keyPath)
		if c.InsecureHost {
			sshCmd += " -o StrictHostKeyChecking=no -o UserKnownHostsFile=/dev/null"
		} else if c.SSHKnownHosts != "" {
			kh := filepath.Join(dir, "known_hosts")
			if err := os.WriteFile(kh, []byte(c.SSHKnownHosts+"\n"), 0o600); err != nil {
				_ = os.RemoveAll(dir)
				return noop, err
			}
			sshCmd += " -o UserKnownHostsFile=" + kh
		}
		c.env = append(c.env, "GIT_SSH_COMMAND="+sshCmd)
		return func() { _ = os.RemoveAll(dir) }, nil
	}

	if c.Username != "" || c.Password != "" {
		authURL, err := embedHTTPSAuth(c.URL, c.Username, c.Password)
		if err != nil {
			return noop, err
		}
		c.authURL = authURL
	}
	return noop, nil
}

func embedHTTPSAuth(raw, user, pass string) (string, error) {
	if strings.HasPrefix(raw, "git@") || strings.HasPrefix(raw, "ssh://") {
		return "", fmt.Errorf("username/password auth is for HTTPS URLs only")
	}
	u, err := url.Parse(raw)
	if err != nil {
		return "", err
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return "", fmt.Errorf("unsupported URL scheme %q for token auth", u.Scheme)
	}
	if user == "" {
		user = "oauth2"
	}
	u.User = url.UserPassword(user, pass)
	return u.String(), nil
}

func (c *config) cloneURL() string {
	if c.authURL != "" {
		return c.authURL
	}
	return c.URL
}

func (c *config) cloneOrUpdate() error {
	if c.Clean {
		if err := os.RemoveAll(c.TargetDir); err != nil {
			return fmt.Errorf("clean target: %w", err)
		}
	}

	if _, err := os.Stat(filepath.Join(c.TargetDir, ".git")); err == nil {
		return c.updateExisting()
	}

	if entries, err := os.ReadDir(c.TargetDir); err == nil && len(entries) > 0 {
		return fmt.Errorf("checkout_path is not empty and not a git repo: %s (set clean=true to wipe)", c.TargetDir)
	}

	if err := os.MkdirAll(filepath.Dir(c.TargetDir), 0o755); err != nil {
		return err
	}

	// Commit SHA：先 clone 默认分支再 checkout；分支/Tag：--branch
	if looksLikeCommit(c.Ref) {
		args := []string{"clone"}
		if c.Depth > 0 {
			args = append(args, "--depth", fmt.Sprintf("%d", c.Depth))
		}
		args = append(args, c.cloneURL(), c.TargetDir)
		if err := c.run("git", args...); err != nil {
			return err
		}
		// shallow 仓库可能需要加深才能拿到目标 commit
		_ = c.run("git", "-C", c.TargetDir, "fetch", "--depth", "2147483647", "origin", c.Ref)
		if err := c.run("git", "-C", c.TargetDir, "checkout", "--force", c.Ref); err != nil {
			return err
		}
	} else {
		args := []string{"clone"}
		if c.Depth > 0 {
			args = append(args, "--depth", fmt.Sprintf("%d", c.Depth))
		}
		if c.Ref != "" {
			args = append(args, "--branch", c.Ref)
		}
		if c.Submodules {
			args = append(args, "--recurse-submodules")
			if c.Depth > 0 {
				args = append(args, "--shallow-submodules")
			}
		}
		args = append(args, c.cloneURL(), c.TargetDir)
		if err := c.run("git", args...); err != nil {
			return err
		}
	}

	if c.Submodules && looksLikeCommit(c.Ref) {
		sm := []string{"-C", c.TargetDir, "submodule", "update", "--init", "--recursive"}
		if c.Depth > 0 {
			sm = append(sm, "--depth", fmt.Sprintf("%d", c.Depth))
		}
		_ = c.run("git", sm...)
	}
	return nil
}

func looksLikeCommit(ref string) bool {
	if len(ref) < 7 || len(ref) > 40 {
		return false
	}
	for _, r := range ref {
		if !((r >= '0' && r <= '9') || (r >= 'a' && r <= 'f') || (r >= 'A' && r <= 'F')) {
			return false
		}
	}
	return true
}

func (c *config) updateExisting() error {
	fmt.Printf("[git_clone] repo exists, updating %s (ref=%s)\n", c.TargetDir, c.Ref)
	if err := c.run("git", "-C", c.TargetDir, "remote", "set-url", "origin", c.cloneURL()); err != nil {
		return err
	}
	fetchArgs := []string{"-C", c.TargetDir, "fetch", "origin"}
	if c.Depth > 0 {
		fetchArgs = append(fetchArgs, "--depth", fmt.Sprintf("%d", c.Depth))
	}
	fetchArgs = append(fetchArgs, c.Ref)
	if err := c.run("git", fetchArgs...); err != nil {
		// fallback: fetch without explicit ref
		if err2 := c.run("git", "-C", c.TargetDir, "fetch", "origin"); err2 != nil {
			return err
		}
	}
	// Prefer detached checkout of FETCH_HEAD / origin/ref / tag / commit
	candidates := [][]string{
		{"-C", c.TargetDir, "checkout", "--force", "FETCH_HEAD"},
		{"-C", c.TargetDir, "checkout", "--force", c.Ref},
		{"-C", c.TargetDir, "checkout", "--force", "origin/" + c.Ref},
	}
	var last error
	for _, args := range candidates {
		if err := c.run("git", args...); err == nil {
			last = nil
			break
		} else {
			last = err
		}
	}
	if last != nil {
		return last
	}
	if c.Submodules {
		sm := []string{"-C", c.TargetDir, "submodule", "update", "--init", "--recursive"}
		if c.Depth > 0 {
			sm = append(sm, "--depth", fmt.Sprintf("%d", c.Depth))
		}
		_ = c.run("git", sm...)
	}
	return nil
}

func (c *config) inspect() (commit, branch, remote string) {
	commit = strings.TrimSpace(c.output("git", "-C", c.TargetDir, "rev-parse", "HEAD"))
	branch = strings.TrimSpace(c.output("git", "-C", c.TargetDir, "rev-parse", "--abbrev-ref", "HEAD"))
	if branch == "HEAD" {
		branch = c.Ref
	}
	remote = strings.TrimSpace(c.output("git", "-C", c.TargetDir, "remote", "get-url", "origin"))
	// strip embedded credentials from output
	if u, err := url.Parse(remote); err == nil && u.User != nil {
		u.User = nil
		remote = u.String()
	}
	return commit, branch, remote
}

func (c *config) run(bin string, args ...string) error {
	// redact auth URL in logs
	logArgs := make([]string, len(args))
	copy(logArgs, args)
	for i, a := range logArgs {
		if a == c.authURL && c.authURL != "" {
			logArgs[i] = c.URL
		}
	}
	fmt.Printf("[git_clone] %s %s\n", bin, strings.Join(logArgs, " "))
	cmd := exec.Command(bin, args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Env = c.env
	return cmd.Run()
}

func (c *config) output(bin string, args ...string) string {
	cmd := exec.Command(bin, args...)
	cmd.Env = c.env
	out, err := cmd.CombinedOutput()
	if err != nil {
		return ""
	}
	return string(out)
}
