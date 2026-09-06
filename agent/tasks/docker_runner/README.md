# Docker runner

用户自己定义的Job(告诉你镜像)， Docker Runner负责来执行这个镜像

Job 定义参数：`runner_spec`（`map[string]string`）中 **`docker_runner_spec`** 键存放 Runner JSON；`input_params` 通过 `SetEnv` 进入 `envVars`，由 script 在 `InjectEnv` 同步写入 workspace `intput.env`。主要包括：

+ `image`：容器镜像
+ `container_workdir`：容器内工作目录（默认 `/workspace`）
+ `git_url` / `git_branch`：可选；若配置了 `git_url`，会在 **共享目录** 下按仓库名单独目录 clone：`shared_dir/<git_repo_name>`
+ `git_repo_name`：有 `git_url` 时用于区分不同仓库的目录名；**建议显式填写**；若省略则从 URL 最后一段推导（去掉 `.git`）
+ `container_command`（可选）：**单行**要在容器里执行的 shell 命令，例如 `"ls"`、`"ls -la /workspace/shared"`；非空时等价于 `docker run ... <image> sh -c "<container_command>"`。留空则使用镜像默认 `ENTRYPOINT`/`CMD`。

规范Job的输入与输出
+ 输入: runner 对 `input_params` 调用 `SetEnv`，与 `DOCKER_RUNNER_*` 同属注入环境变量；`script` 在 `InjectEnv` 写入 workspace `intput.env` 并设置 `SCRIPT_WORKSPACE_ENV_FILE`（供 `docker run --env-file`）。Runner JSON 在 `runner_spec["docker_runner_spec"]`，经 `SetEnv` 注入的是 `DOCKER_RUNNER_*` 等，不混在 `input_params` 里。
+ 输出: script 模块定义的 out.env


```sh
# -e 输入参数
# -v 共享卷
# -w worksapce
docker run -e env=value -e env=value -v dir:dir 镜像地址 

# 运行时 执行你的自定义逻辑
➜  go20 git:(main) ✗ docker run ghcr.io/ghcr-library/busybox ls
WARNING: The requested image's platform (linux/amd64) does not match the detected host platform (linux/arm64/v8) and no specific platform was requested
bin
dev
etc
home
proc
root
sys
tmp
usr
var
```



```sh
docker run --rm -w /workspace -v /Users/yumaojun/Projects/go-course/go20/devops/agent/workspace/task-07/output.env:/tmp/output.env -v /Users/yumaojun/Projects/go-course/go20/devops/agent/shared/pipeline_task_01:/workspace/shared --env-file /Users/yumaojun/Projects/go-course/go20/devops/agent/workspace/task-07/intput.env ghcr.io/ghcr-library/busybox:latest sh -c ls /
```