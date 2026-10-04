package application

import (
	"net/url"
	"regexp"
	"strings"

	"github.com/infraboard/mcube/v2/exception"
)

const (
	SUITE_UNIT_TEST   = "unit_test"
	SUITE_FUNCTIONAL  = "functional"
	SUITE_API         = "api"
	SUITE_E2E         = "e2e"
	SUITE_INTEGRATION = "integration"
	SUITE_LOADTEST    = "loadtest"
	SUITE_SECURITY    = "security"
)

// SuiteLocation 套件在仓库里的位置。命令留在该目录的 .shipdeck/verify.yaml，这里不存命令。
type SuiteLocation struct {
	Kind         string `json:"kind" description:"unit_test|functional|api|e2e|integration|loadtest|security"`
	RepoURL      string `json:"repo_url,omitempty" description:"空则用所属应用的仓库地址"`
	Path         string `json:"path,omitempty" description:"仓库内目录；空表示仓库根"`
	GitRef       string `json:"git_ref,omitempty" description:"钉住的 ref；空则运行时再解析"`
	AgentEnvName string `json:"agent_env_name,omitempty" description:"压测、安全扫描与构建 Agent 分开时填写"`
}

var (
	applicationSuiteKinds = map[string]struct{}{
		SUITE_E2E:         {},
		SUITE_INTEGRATION: {},
		SUITE_LOADTEST:    {},
		SUITE_SECURITY:    {},
	}
	serviceSuiteKinds = map[string]struct{}{
		SUITE_UNIT_TEST:  {},
		SUITE_FUNCTIONAL: {},
		SUITE_API:        {},
	}
	suitePathPattern = regexp.MustCompile(`^[A-Za-z0-9._/@+-]+$`)
	suiteRefPattern  = regexp.MustCompile(`^[A-Za-z0-9._/@+-]+$`)
	agentEnvPattern  = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_.-]{0,63}$`)
)

// Configured 这一条已经写了去哪克隆。只有 Agent 环境、没有目录也没有仓库，不算配好。
func (s SuiteLocation) Configured() bool {
	return strings.TrimSpace(s.Path) != "" || strings.TrimSpace(s.RepoURL) != "" || strings.TrimSpace(s.GitRef) != ""
}

// NormalizeSuiteLocations 去掉空行、整理字段。owner 为 application 或 service。nil 原样返回，表示调用方没提交这个字段。
func NormalizeSuiteLocations(in []SuiteLocation, owner string) ([]SuiteLocation, error) {
	if in == nil {
		return nil, nil
	}
	allowed := suiteKindsFor(owner)
	if allowed == nil {
		return nil, exception.NewBadRequest("invalid suite location owner %q", owner)
	}
	seen := map[string]struct{}{}
	out := make([]SuiteLocation, 0, len(in))
	for _, raw := range in {
		item := SuiteLocation{
			Kind:         strings.ToLower(strings.TrimSpace(raw.Kind)),
			RepoURL:      strings.TrimSpace(raw.RepoURL),
			Path:         normalizeSuitePath(raw.Path),
			GitRef:       strings.TrimSpace(raw.GitRef),
			AgentEnvName: strings.TrimSpace(raw.AgentEnvName),
		}
		if item.Kind == "" && item.RepoURL == "" && item.Path == "" && item.GitRef == "" && item.AgentEnvName == "" {
			continue
		}
		if _, ok := allowed[item.Kind]; !ok {
			return nil, exception.NewBadRequest("suite kind %q is not allowed on %s", item.Kind, owner)
		}
		if _, dup := seen[item.Kind]; dup {
			return nil, exception.NewBadRequest("duplicate suite kind %q", item.Kind)
		}
		seen[item.Kind] = struct{}{}
		if !item.Configured() {
			if item.AgentEnvName != "" {
				return nil, exception.NewBadRequest("suite %s needs a path or repo_url", item.Kind)
			}
			continue
		}
		if err := validateSuiteLocation(item); err != nil {
			return nil, err
		}
		// 单测不进验证轨，不在这里选 Agent。其余种类跑套件时可以指定 Agent 环境。
		if item.Kind == SUITE_UNIT_TEST {
			item.AgentEnvName = ""
		}
		out = append(out, item)
	}
	return out, nil
}

func suiteKindsFor(owner string) map[string]struct{} {
	switch owner {
	case "application":
		return applicationSuiteKinds
	case "service":
		return serviceSuiteKinds
	default:
		return nil
	}
}

func normalizeSuitePath(path string) string {
	path = strings.TrimSpace(path)
	if path == "." || path == "/" {
		return "."
	}
	return strings.Trim(path, "/")
}

func validateSuiteLocation(item SuiteLocation) error {
	if item.Path != "" {
		if strings.Contains(item.Path, "..") || !suitePathPattern.MatchString(item.Path) {
			return exception.NewBadRequest("invalid suite path for %s", item.Kind)
		}
	}
	if item.RepoURL != "" && !validSuiteRepoURL(item.RepoURL) {
		return exception.NewBadRequest("invalid suite repo_url for %s", item.Kind)
	}
	if item.GitRef != "" && !suiteRefPattern.MatchString(item.GitRef) {
		return exception.NewBadRequest("invalid suite git_ref for %s", item.Kind)
	}
	if item.AgentEnvName != "" && !agentEnvPattern.MatchString(item.AgentEnvName) {
		return exception.NewBadRequest("invalid suite agent_env_name for %s", item.Kind)
	}
	return nil
}

func validSuiteRepoURL(raw string) bool {
	if strings.HasPrefix(raw, "git@") {
		rest := strings.TrimPrefix(raw, "git@")
		host, path, ok := strings.Cut(rest, ":")
		return ok && host != "" && path != "" && !strings.ContainsAny(path, " ;|&$`")
	}
	u, err := url.Parse(raw)
	if err != nil {
		return false
	}
	// 本地联调可用 file:///path/to/repo，避免外网 clone 失败拖垮验证轨 demo。
	if u.Scheme == "file" {
		path := u.Path
		if path == "" {
			path = u.Opaque
		}
		return path != "" && !strings.ContainsAny(path, " ;|&$`")
	}
	if u.Host == "" {
		return false
	}
	return u.Scheme == "https" || u.Scheme == "http" || u.Scheme == "ssh"
}

// MergeLocatedKinds 把应用和服务上已配置的套件种类合成一张表。unit_test 不进入发版验证轨。
func MergeLocatedKinds(apps []*Application, services []*AppService) map[string]bool {
	out := map[string]bool{}
	mark := func(locs []SuiteLocation) {
		for _, loc := range locs {
			if !loc.Configured() || loc.Kind == SUITE_UNIT_TEST {
				continue
			}
			out[loc.Kind] = true
		}
	}
	for _, app := range apps {
		if app != nil {
			mark(app.SuiteLocations)
		}
	}
	for _, svc := range services {
		if svc != nil {
			mark(svc.SuiteLocations)
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}
