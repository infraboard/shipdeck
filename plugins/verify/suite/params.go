package main

import (
	"os"
	"strings"
)

type runParams struct {
	RepoURL         string
	GitRef          string
	Path            string
	Kind            string
	Digest          string
	ArtifactID      string
	ServiceID       string
	Namespace       string
	EnvironmentID   string
	EnvironmentType string
	Phase           string
	TargetURL       string
	TargetMode      string
	GitSHA          string
	Peers           string
	PipelineTaskID  string
	ServerURL       string
	APIToken        string
	Workspace       string
	CallerCommand   string
}

func firstEnv(keys ...string) string {
	for _, key := range keys {
		if v := env(key); v != "" {
			return v
		}
	}
	return ""
}

func env(k string) string {
	v := strings.TrimSpace(os.Getenv(k))
	if v == "" {
		v = strings.TrimSpace(os.Getenv(strings.ToUpper(k)))
	}
	return v
}

func loadParams() runParams {
	return runParams{
		RepoURL:         env("repo_url"),
		GitRef:          env("git_ref"),
		Path:            env("suite_path"),
		Kind:            env("kind"),
		Digest:          env("digest"),
		ArtifactID:      env("artifact_id"),
		ServiceID:       env("service_id"),
		Namespace:       env("namespace"),
		EnvironmentID:   env("environment_id"),
		EnvironmentType: env("environment_type"),
		Phase:           env("phase"),
		TargetURL:       env("target_url"),
		TargetMode:      env("target_mode"),
		GitSHA:          env("git_sha"),
		Peers:           firstEnv("service_endpoints", "peers"),
		PipelineTaskID:  firstEnv("pipeline_task_id", "devops_task_id"),
		ServerURL:       env("server_url"),
		APIToken:        env("api_token"),
		Workspace:       env("workspace"),
		CallerCommand:   env("command"),
	}
}
