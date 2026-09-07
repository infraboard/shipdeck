package job

import (
	"github.com/infraboard/shipdeck/server/flow/task"
	"strings"
)

// RunnerCatalog 某类 Runner 的 runspec 参数目录（代码静态定义，不入库）
type RunnerCatalog struct {
	// 执行器类型
	RunnerType task.RUNNER_TYPE `json:"runner_type" description:"执行器类型"`
	// 展示名称
	Name string `json:"name" description:"展示名称"`
	// 说明
	Description string `json:"description" description:"说明"`
	// 该 Runner 需要的 runspec 参数模板
	Params []*RunnerParam `json:"params" description:"该 Runner 需要的 runspec 参数模板"`
}

type RunnerCatalogSet struct {
	Total int64            `json:"total" description:"总数"`
	Items []*RunnerCatalog `json:"items" description:"列表项"`
}

// ListRunnerCatalogs 返回全部 Runner 的参数目录
func ListRunnerCatalogs() []*RunnerCatalog {
	items := []*RunnerCatalog{
		dockerRunnerCatalog(),
		k8sRunnerCatalog(),
	}
	out := make([]*RunnerCatalog, 0, len(items))
	for _, item := range items {
		out = append(out, cloneRunnerCatalog(item))
	}
	return out
}

// GetRunnerCatalog 按 runner_type 返回参数目录；空则返回全部
func GetRunnerCatalog(runnerType string) []*RunnerCatalog {
	rt := strings.TrimSpace(runnerType)
	all := ListRunnerCatalogs()
	if rt == "" {
		return all
	}
	for _, item := range all {
		if string(item.RunnerType) == rt {
			return []*RunnerCatalog{item}
		}
	}
	return []*RunnerCatalog{}
}

func cloneRunnerCatalog(in *RunnerCatalog) *RunnerCatalog {
	if in == nil {
		return nil
	}
	return &RunnerCatalog{
		RunnerType:  in.RunnerType,
		Name:        in.Name,
		Description: in.Description,
		Params:      CloneRunnerParams(in.Params),
	}
}

func dockerRunnerCatalog() *RunnerCatalog {
	return &RunnerCatalog{
		RunnerType:  task.RUNNER_TYPE_DOCKER_RUNNER,
		Name:        "Docker Runner",
		Description: "基于 Docker 容器执行任务，需配置镜像与容器内命令",
		Params: []*RunnerParam{
			{
				Number:    1,
				Name:      "image",
				NameDesc:  "容器镜像",
				ValueType: PARAM_VALUE_TYPE_TEXT,
				Required:  true,
				Example:   "ghcr.io/ghcr-library/busybox:latest",
				ValueDesc: "用于运行任务的 Docker 镜像地址",
			},
			{
				Number:    2,
				Name:      "container_command",
				NameDesc:  "容器命令",
				ValueType: PARAM_VALUE_TYPE_TEXT,
				Required:  false,
				IsHidden:  true,
				Example:   "ls -la /",
				ValueDesc: "可选；为空则使用镜像默认 CMD/ENTRYPOINT。填写后执行：docker run ... image sh -c \"<command>\"",
			},
			{
				Number:    3,
				Name:      "container_workdir",
				NameDesc:  "工作目录",
				ValueType: PARAM_VALUE_TYPE_TEXT,
				Required:  false,
				IsHidden:  true,
				Value:     "/workspace",
				Example:   "/workspace",
				ValueDesc: "容器内工作目录",
			},
			{
				Number:    4,
				Name:      "platform",
				NameDesc:  "CPU 平台",
				ValueType: PARAM_VALUE_TYPE_TEXT,
				Required:  false,
				IsHidden:  true,
				Example:   "linux/amd64",
				ValueDesc: "docker --platform，例如 linux/amd64",
			},
			{
				Number:    5,
				Name:      "network",
				NameDesc:  "网络模式",
				ValueType: PARAM_VALUE_TYPE_TEXT,
				Required:  false,
				IsHidden:  true,
				Example:   "host",
				ValueDesc: "docker --network",
			},
			{
				Number:    6,
				Name:      "privileged",
				NameDesc:  "特权模式",
				ValueType: PARAM_VALUE_TYPE_BOOLEAN,
				Required:  false,
				IsHidden:  true,
				Value:     "false",
				Example:   "false",
				ValueDesc: "是否以 privileged 模式运行容器",
			},
			{
				Number:    7,
				Name:      "remove",
				NameDesc:  "结束后删除容器",
				ValueType: PARAM_VALUE_TYPE_BOOLEAN,
				Required:  false,
				IsHidden:  true,
				Value:     "true",
				Example:   "true",
				ValueDesc: "对应 docker --rm，默认 true",
			},
			{
				Number:    8,
				Name:      "mount_docker_sock",
				NameDesc:  "挂载 Docker Socket",
				ValueType: PARAM_VALUE_TYPE_BOOLEAN,
				Required:  false,
				IsHidden:  true,
				Value:     "false",
				Example:   "false",
				ValueDesc: "挂载宿主机 /var/run/docker.sock（本地 docker push/tag 需要）",
			},
			{
				Number:    9,
				Name:      "mount_build_cache",
				NameDesc:  "挂载 BuildKit 构建缓存",
				ValueType: PARAM_VALUE_TYPE_BOOLEAN,
				Required:  false,
				IsHidden:  false,
				Value:     "false",
				Example:   "true",
				ValueDesc: "挂载 Agent cache/buildkit → /var/lib/buildkit，跨 Job 复用层与依赖 cache mount",
			},
			{
				Number:    10,
				Name:      "cache_langs",
				NameDesc:  "语言包缓存",
				ValueType: PARAM_VALUE_TYPE_TEXT,
				Required:  false,
				IsHidden:  true,
				Value:     "",
				Example:   "go,maven,pip",
				ValueDesc: "逗号分隔 go,maven,gradle,pip,npm；挂载 Agent cache/lang/*（shell Job 用）",
			},
		},
	}
}

func k8sRunnerCatalog() *RunnerCatalog {
	return &RunnerCatalog{
		RunnerType:  task.RUNNER_TYPE_K8S_RUNNER,
		Name:        "Kubernetes Runner",
		Description: "基于 Kubernetes Job/Pod 执行任务（参数目录预留，可按需扩展）",
		Params: []*RunnerParam{
			{
				Number:    1,
				Name:      "image",
				NameDesc:  "容器镜像",
				ValueType: PARAM_VALUE_TYPE_TEXT,
				Required:  true,
				Example:   "busybox:latest",
				ValueDesc: "K8s 任务使用的容器镜像",
			},
			{
				Number:    2,
				Name:      "container_command",
				NameDesc:  "容器命令",
				ValueType: PARAM_VALUE_TYPE_TEXT,
				Required:  false,
				Example:   "echo hello",
				ValueDesc: "可选；为空则使用镜像默认命令",
			},
			{
				Number:    3,
				Name:      "namespace",
				NameDesc:  "K8s Namespace",
				ValueType: PARAM_VALUE_TYPE_TEXT,
				Required:  false,
				Value:     "default",
				Example:   "default",
				IsHidden:  true,
				ValueDesc: "任务运行所在的 Kubernetes 命名空间",
			},
		},
	}
}
