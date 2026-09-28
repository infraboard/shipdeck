package dockerrunner

import (
	"encoding/json"
	"fmt"
	"strings"
)

const inputSpecKey = "docker_runner_spec"

// DockerRunnerSpec holds docker run options (image, workdir, mounts, git clone, etc.).
// Job 参数在 RunTaskRequest.InputParams；Runner 配置在 RunTaskRequest.RunnerSpec（本结构体来自其中 docker_runner_spec 键的 JSON）。
type DockerRunnerSpec struct {
	Image            string `json:"image"`
	ContainerWorkdir string `json:"container_workdir"`
	Platform         string `json:"platform,omitempty"`
	Network          string `json:"network,omitempty"`
	Privileged       bool   `json:"privileged,omitempty"`
	// Remove adds --rm when true or unset; set to false to keep the container after exit.
	Remove *bool `json:"remove,omitempty"`

	// git clone 参数
	GitURL    string `json:"git_url,omitempty"`
	GitBranch string `json:"git_branch,omitempty"`
	// GitRepoName is the directory name under the shared dir for this clone (required when git_url is set).
	// Multiple tasks/repos are separated as shared_dir/<repo_name>. If omitted, derived from git_url.
	GitRepoName string `json:"git_repo_name,omitempty"`

	// SharedMountPath is the mount point inside the container for the agent shared directory.
	SharedMountPath string `json:"shared_mount_path,omitempty"`
	// OutputMountPath is where output.env is mounted inside the container (writable).
	OutputMountPath string `json:"output_mount_path,omitempty"`
	// MountShared controls bind-mounting the shared directory; default true when shared dir exists.
	MountShared *bool `json:"mount_shared,omitempty"`
	// MountDockerSock bind-mounts host /var/run/docker.sock into the container (for docker push / load).
	MountDockerSock bool `json:"mount_docker_sock,omitempty"`
	// MountBuildCache bind-mounts agent cache/buildkit → /var/lib/buildkit so daemonless BuildKit
	// keeps layer + RUN --mount=type=cache across jobs. See plugins/container/image_build/BUILD_CACHE_DESIGN.md.
	MountBuildCache bool `json:"mount_build_cache,omitempty"`
	// CacheLangs is a comma list: go,maven,pip,npm,gradle,cargo,composer — mounts durable lang dirs for shell Jobs
	// (not required for Dockerfile builds that use BuildKit cache mounts).
	CacheLangs string `json:"cache_langs,omitempty"`
	// ContainerCommand is one shell line run in the container after the image (e.g. "ls", "ls -la /work").
	// When non-empty, the host runs: docker run ... <image> sh -c "<ContainerCommand>".
	ContainerCommand string `json:"container_command,omitempty"`
}

func defaultSpec() DockerRunnerSpec {
	return DockerRunnerSpec{
		ContainerWorkdir: "/workspace",
		GitBranch:        "main",
		SharedMountPath:  "/workspace/shared",
		OutputMountPath:  "/tmp/output.env",
	}
}

// ParseDockerRunnerSpec parses docker_runner_spec JSON from runner_spec map.
func ParseDockerRunnerSpec(runnerSpec map[string]string) (DockerRunnerSpec, error) {
	base := defaultSpec()
	var specJSON string
	for k, v := range runnerSpec {
		if strings.EqualFold(k, inputSpecKey) {
			specJSON = v
		}
	}
	if strings.TrimSpace(specJSON) == "" {
		return base, fmt.Errorf("%s is required (JSON object with at least \"image\")", inputSpecKey)
	}
	if err := json.Unmarshal([]byte(specJSON), &base); err != nil {
		return base, fmt.Errorf("invalid %s JSON: %w", inputSpecKey, err)
	}
	if strings.TrimSpace(base.Image) == "" {
		return base, fmt.Errorf("docker_runner_spec.image is required")
	}
	if base.ContainerWorkdir == "" {
		base.ContainerWorkdir = defaultSpec().ContainerWorkdir
	}
	if base.GitBranch == "" {
		base.GitBranch = "main"
	}
	if base.SharedMountPath == "" {
		base.SharedMountPath = defaultSpec().SharedMountPath
	}
	if base.OutputMountPath == "" {
		base.OutputMountPath = defaultSpec().OutputMountPath
	}
	if err := finalizeGitClonePaths(&base); err != nil {
		return base, err
	}
	return base, nil
}

func finalizeGitClonePaths(base *DockerRunnerSpec) error {
	if strings.TrimSpace(base.GitURL) == "" {
		return nil
	}
	name := strings.TrimSpace(base.GitRepoName)
	if name == "" {
		name = deriveGitRepoNameFromURL(base.GitURL)
	}
	if err := validateGitRepoName(name); err != nil {
		return fmt.Errorf("when git_url is set, %w", err)
	}
	base.GitRepoName = name
	return nil
}

func (s DockerRunnerSpec) mountSharedDefault() bool {
	if s.MountShared != nil {
		return *s.MountShared
	}
	return true
}

func (s DockerRunnerSpec) removeContainer() bool {
	if s.Remove == nil {
		return true
	}
	return *s.Remove
}
