# Docker runner

用户自己定义的 Job（镜像），Docker Runner 负责执行。

Job 定义参数：`runner_spec`（`map[string]string`）中 **`docker_runner_spec`** 键存放 Runner JSON；`input_params` 通过 `SetEnv` 进入 `envVars`，由 script 在 `InjectEnv` 同步写入 workspace `intput.env`。主要包括：

+ `image`：容器镜像
+ `container_workdir`：容器内工作目录（默认 `/workspace`）
+ `git_url` / `git_branch`：可选；若配置了 `git_url`，会在 **共享目录** 下按仓库名单独目录 clone：`shared_dir/<git_repo_name>`
+ `git_repo_name`：有 `git_url` 时用于区分不同仓库的目录名；**建议显式填写**；若省略则从 URL 最后一段推导（去掉 `.git`）
+ `mount_docker_sock`：挂载宿主机 docker.sock（本地 load/push）
+ `mount_build_cache`：挂载 Agent `cache/ns/<namespace>/buildkit` → `/var/lib/buildkit`
+ `cache_langs`：逗号列表 `go,maven,pip,npm,gradle,cargo,composer`，挂载 `cache/ns/<namespace>/lang/*`
+ `container_command`（可选）：**单行**要在容器里执行的 shell 命令；非空时等价于 `docker run ... <image> sh -c "<container_command>"`

规范 Job 的输入与输出：

+ 输入: runner 对 `input_params` 调用 `SetEnv`，与 `DOCKER_RUNNER_*` 同属注入环境变量；`script` 在 `InjectEnv` 写入 workspace `intput.env` 并设置 `SCRIPT_WORKSPACE_ENV_FILE`（供 `docker run --env-file`）。
+ 输出: script 模块定义的 output.env
+ 目录: SharedDir=`shared/<run>`（可 GC）；CacheDir=`cache/ns/<namespace>/`（持久，可 `POST …/cache/prune`）
