package dockerrunner

import "testing"

func TestParseDockerRunnerSpec(t *testing.T) {
	spec, err := ParseDockerRunnerSpec(map[string]string{
		"docker_runner_spec": `{"image":"alpine:3.20","container_workdir":"/work"}`,
	})
	if err != nil {
		t.Fatal(err)
	}
	if spec.Image != "alpine:3.20" || spec.ContainerWorkdir != "/work" {
		t.Fatalf("spec: %+v", spec)
	}
	if !spec.removeContainer() {
		t.Fatal("expected remove default true")
	}
}

func TestParseDockerRunnerSpecMissingImage(t *testing.T) {
	_, err := ParseDockerRunnerSpec(map[string]string{
		"docker_runner_spec": `{"container_workdir":"/x"}`,
	})
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestParseDockerRunnerSpec_gitRepoNameDerived(t *testing.T) {
	spec, err := ParseDockerRunnerSpec(map[string]string{
		"docker_runner_spec": `{"image":"alpine","git_url":"https://github.com/org/hello-world.git"}`,
	})
	if err != nil {
		t.Fatal(err)
	}
	if spec.GitRepoName != "hello-world" {
		t.Fatalf("GitRepoName=%q", spec.GitRepoName)
	}
}

func TestParseDockerRunnerSpec_gitRepoNameExplicit(t *testing.T) {
	spec, err := ParseDockerRunnerSpec(map[string]string{
		"docker_runner_spec": `{"image":"alpine","git_url":"https://example.com/a.git","git_repo_name":"my_fork"}`,
	})
	if err != nil {
		t.Fatal(err)
	}
	if spec.GitRepoName != "my_fork" {
		t.Fatalf("GitRepoName=%q", spec.GitRepoName)
	}
}

func TestParseDockerRunnerSpec_buildCache(t *testing.T) {
	spec, err := ParseDockerRunnerSpec(map[string]string{
		"docker_runner_spec": `{"image":"image_build:latest","mount_build_cache":true,"cache_langs":"go,maven"}`,
	})
	if err != nil {
		t.Fatal(err)
	}
	if !spec.MountBuildCache {
		t.Fatal("expected MountBuildCache")
	}
	if spec.CacheLangs != "go,maven" {
		t.Fatalf("CacheLangs=%q", spec.CacheLangs)
	}
}

