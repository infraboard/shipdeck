package impl

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	systemcomponent "github.com/infraboard/shipdeck/server/mdeploy/system_component"
)

// HostRunner 在"主机落点"上落地期望状态。
//
// 抽取成接口的目的：**目标机的接入方式是可替换的** ——
// 本地 docker（验证链路）、远端 agent（生产）、SSH（过渡）都实现同一套动作，
// 上层的部署流程与渲染逻辑不需要知道差别。
type HostRunner interface {
	// Apply 把计划落地（写文件 + 拉起服务），幂等：重复执行结果一致。
	Apply(ctx context.Context, plan systemcomponent.HostDeployPlan) error
	// Status 返回已落地容器的数量（0 表示没跑起来）。
	Status(ctx context.Context, project string) (int, error)
	// Remove 拆除（含数据卷），用于回滚与清理。
	Remove(ctx context.Context, project string) error
}

// LocalDockerHostRunner 把本机 Docker 当作目标主机（service_manager=docker_compose）。
//
// BaseDir 是工作目录根（目标机上通常 /var/lib/shipdeck；本地验证可指到临时目录）。
type LocalDockerHostRunner struct {
	BaseDir string
	// ComposeBinary 便于测试替换；默认 docker
	ComposeBinary string
}

func (r *LocalDockerHostRunner) baseDir() string {
	if strings.TrimSpace(r.BaseDir) == "" {
		return "/var/lib/shipdeck"
	}
	return r.BaseDir
}

func (r *LocalDockerHostRunner) binary() string {
	if strings.TrimSpace(r.ComposeBinary) == "" {
		return "docker"
	}
	return r.ComposeBinary
}

// Apply 写文件并 `docker compose up -d`（幂等）。
func (r *LocalDockerHostRunner) Apply(ctx context.Context, plan systemcomponent.HostDeployPlan) error {
	if strings.TrimSpace(plan.Project) == "" {
		return fmt.Errorf("部署计划缺少项目名")
	}
	workDir := filepath.Join(r.baseDir(), plan.Project)
	if err := os.MkdirAll(workDir, 0o755); err != nil {
		return fmt.Errorf("创建工作目录 %s: %w", workDir, err)
	}
	// 配置文件（含密钥内容）只允许属主可读
	for rel, content := range plan.Files {
		full := filepath.Join(workDir, rel)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(full, []byte(content), 0o600); err != nil {
			return fmt.Errorf("写入 %s: %w", full, err)
		}
	}
	if err := os.WriteFile(filepath.Join(workDir, "compose.yml"), []byte(plan.Compose), 0o600); err != nil {
		return fmt.Errorf("写入 compose 文件: %w", err)
	}
	if _, err := r.compose(ctx, workDir, "up", "-d", "--remove-orphans"); err != nil {
		return err
	}
	return nil
}

// Status 返回该项目的容器数量。
func (r *LocalDockerHostRunner) Status(ctx context.Context, project string) (int, error) {
	workDir := filepath.Join(r.baseDir(), project)
	out, err := r.compose(ctx, workDir, "ps", "-q")
	if err != nil {
		return 0, err
	}
	lines := 0
	for _, l := range strings.Split(strings.TrimSpace(out), "\n") {
		if strings.TrimSpace(l) != "" {
			lines++
		}
	}
	return lines, nil
}

// Remove 拆除项目（含卷），用于回滚与清理。
func (r *LocalDockerHostRunner) Remove(ctx context.Context, project string) error {
	workDir := filepath.Join(r.baseDir(), project)
	if _, err := r.compose(ctx, workDir, "down", "-v", "--remove-orphans"); err != nil {
		return err
	}
	return os.RemoveAll(workDir)
}

func (r *LocalDockerHostRunner) compose(ctx context.Context, workDir string, args ...string) (string, error) {
	full := append([]string{"compose", "-p", filepath.Base(workDir), "-f", "compose.yml"}, args...)
	cmd := exec.CommandContext(ctx, r.binary(), full...)
	cmd.Dir = workDir
	out, err := cmd.CombinedOutput()
	if err != nil {
		return string(out), fmt.Errorf("%s %s 失败: %w（输出: %s）", r.binary(),
			strings.Join(full, " "), err, shortOutput(string(out)))
	}
	return string(out), nil
}

func shortOutput(s string) string {
	s = strings.TrimSpace(s)
	if len(s) > 400 {
		return s[:400] + "…"
	}
	return s
}

// HostExecer 在**主机落点**上执行命令（初始化步骤用）。
//
// 为什么单列一个接口：初始化步骤在 k8s 上走 `ExecPod`，主机上没有 Pod 概念，
// 换成"进容器执行"（docker exec）。两者语义相同、机制不同 ——
// 抽出接口后，`RunInitSteps` 的执行方式才是可替换的。
type HostExecer interface {
	// Exec 在指定 compose 服务的容器里执行命令，返回 stdout。
	Exec(ctx context.Context, project, service string, command []string) (string, error)
}

// Exec 在项目对应的容器里执行命令（docker compose exec -T）。
func (r *LocalDockerHostRunner) Exec(ctx context.Context, project, service string, command []string) (string, error) {
	if len(command) == 0 {
		return "", fmt.Errorf("主机执行需要命令")
	}
	args := append([]string{"exec", "-T", strings.TrimSpace(service)}, command...)
	out, err := r.compose(ctx, filepath.Join(r.baseDir(), project), args...)
	if err != nil {
		return out, err
	}
	return out, nil
}
