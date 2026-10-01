package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

func main() {
	if os.Getenv("SUITE_CURL_SHIM") == "1" {
		os.Exit(runCurlShim(os.Args[1:]))
	}
	p := loadParams()
	if err := rejectCallerCommand(p.CallerCommand); err != nil {
		fail(err)
	}
	if strings.TrimSpace(p.RepoURL) == "" || strings.TrimSpace(p.Kind) == "" {
		fail(fmt.Errorf("repo_url and kind are required"))
	}
	if p.Digest == "" && p.ArtifactID == "" {
		fail(fmt.Errorf("digest or artifact_id is required"))
	}
	root, err := cloneSuite(p)
	if err != nil {
		fail(err)
	}
	doc, err := readContractFile(root, p.Path)
	if err != nil {
		fail(err)
	}
	item, ok := LookupTrack(doc, p.Kind)
	if !ok {
		postFailure(p, "契约没有这条命令")
		fail(fmt.Errorf("verify.yaml has no command for %s", p.Kind))
	}
	if item.NeedsURL && strings.TrimSpace(p.TargetURL) == "" {
		postFailure(p, "还没有这一阶段的入口地址")
		fail(fmt.Errorf("track %s needs a target url", p.Kind))
	}
	envMap := environMap()
	if missing := missingSecrets(item.Secrets, envMap); len(missing) > 0 {
		postFailure(p, "missing verify account "+strings.Join(missing, ","))
		fail(fmt.Errorf("missing verify account %s", strings.Join(missing, ",")))
	}
	cmdEnv := os.Environ()
	if item.NeedsURL {
		cmdEnv = append(cmdEnv, "TARGET_URL="+p.TargetURL, "TARGET_MODE="+p.TargetMode)
	}
	cmdEnv = append(cmdEnv, "DIGEST="+p.Digest, "GIT_SHA="+p.GitSHA)
	if p.Peers != "" {
		cmdEnv = append(cmdEnv, "SERVICE_ENDPOINTS="+p.Peers)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Minute)
	defer cancel()
	suitePath := suiteDir(root, p.Path)
	if traced, terr := installCurlTrace(suitePath, p.Kind, cmdEnv); terr != nil {
		fmt.Fprintf(os.Stderr, "curl trace: %v\n", terr)
	} else {
		cmdEnv = traced
	}
	code, output, err := runCommand(ctx, suitePath, item.Command, cmdEnv)
	writeSuiteTranscript(os.Stdout, suitePath)
	if err != nil {
		fail(err)
	}
	sha := strings.TrimSpace(p.GitSHA)
	if sha == "" {
		sha = gitHead(root)
	}
	summary := output
	if len(summary) > 480 {
		summary = summary[:480]
	}
	if summary == "" {
		if code == 0 {
			summary = "passed"
		} else {
			summary = fmt.Sprintf("exit %d", code)
		}
	}
	reportPath := locateSuiteReport(suitePath, item.Report)
	rawRef := ""
	if reportPath == "" {
		fmt.Println("suite left no report file")
	} else {
		ref, upErr := uploadSuiteReport(p, reportPath)
		if upErr != nil {
			fmt.Fprintf(os.Stderr, "upload report: %v\n", upErr)
		} else {
			rawRef = ref
		}
	}
	for _, subject := range subjectsOf(p) {
		one := p
		one.ArtifactID = subject.ArtifactID
		one.Digest = subject.Digest
		one.ServiceID = subject.ServiceID
		body := noteSuiteReport(buildEvidence(one, code, summary, sha), reportPath)
		body.RawRef = rawRef
		if err := postEvidence(p.ServerURL, p.APIToken, body); err != nil {
			fmt.Fprintf(os.Stderr, "post evidence: %v\n", err)
		}
	}
	if code != 0 {
		os.Exit(code)
	}
}

func postFailure(p runParams, summary string) {
	for _, subject := range subjectsOf(p) {
		one := p
		one.ArtifactID = subject.ArtifactID
		one.Digest = subject.Digest
		one.ServiceID = subject.ServiceID
		_ = postEvidence(p.ServerURL, p.APIToken, buildEvidence(one, 1, summary, p.GitSHA))
	}
}

func fail(err error) {
	fmt.Fprintf(os.Stderr, "%v\n", err)
	os.Exit(1)
}

func suiteDir(root, suitePath string) string {
	if suitePath == "" || suitePath == "." {
		return root
	}
	return filepath.Join(root, filepath.FromSlash(suitePath))
}

func cloneSuite(p runParams) (string, error) {
	// 宿主机先克隆进共享目录。私有仓库的凭证在宿主机上，容器里再克隆会没有账号。
	if shared := sharedSuite(); shared != "" {
		fmt.Printf("using host checkout %s\n", shared)
		return shared, nil
	}
	workspace := p.Workspace
	if workspace == "" {
		workspace = "/workspace"
	}
	dest := filepath.Join(workspace, "suite")
	_ = os.RemoveAll(dest)
	args := []string{"clone", "--depth", "1"}
	if ref := strings.TrimSpace(p.GitRef); ref != "" {
		args = append(args, "--branch", ref)
	}
	args = append(args, p.RepoURL, dest)
	cmd := exec.Command("git", args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("git clone: %w", err)
	}
	return dest, nil
}

func sharedSuite() string {
	for _, dir := range []string{"/workspace/shared/suite", "/workspace/shared/examples"} {
		info, err := os.Stat(filepath.Join(dir, ".git"))
		if err == nil && info.IsDir() {
			return dir
		}
	}
	return ""
}

func gitHead(root string) string {
	out, err := exec.Command("git", "-C", root, "rev-parse", "HEAD").Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

func environMap() map[string]string {
	out := map[string]string{}
	for _, item := range os.Environ() {
		k, v, ok := strings.Cut(item, "=")
		if ok {
			out[k] = v
		}
	}
	return out
}
