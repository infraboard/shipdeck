# image_build — BuildKit 镜像构建

封装 `buildctl-daemonless.sh`（官方 BuildKit），在 Agent `docker_runner` 中构建 Dockerfile。

## 能力

| 模式 | 条件 | 行为 |
|------|------|------|
| 推送 Registry | `push=true` | `type=image,push=true` |
| 导出 OCI | `oci_output_path` | 写到 shared，供 `image_push` |
| 载入本地 Docker | 默认（未 push） | `type=docker`（需 `mount_docker_sock=true`） |

## 依赖缓存（必读）

拉包慢的根因是 **daemonless + `--rm` 默认丢掉 BuildKit 存储**。本插件默认：

1. Runner `mount_build_cache=true` → Agent `cache/ns/<namespace>/buildkit` 挂到 `/var/lib/buildkit`（跨 Job 持久，**不**走 SharedDir GC；按命名空间隔离）
2. 业务 Dockerfile 使用 `RUN --mount=type=cache,...`（Go / Maven / pip / npm / Gradle 示例见 `examples/`）
3. 运维清理：`POST /agents/{id}/cache/prune`（`namespace` + `scope=all|buildkit|lang`）

详细设计见 [BUILD_CACHE_DESIGN.md](./BUILD_CACHE_DESIGN.md)。

| 生态 | cache mount |
|------|-------------|
| Go | `/go/pkg/mod` + `/root/.cache/go-build` |
| Maven | `/root/.m2` |
| Gradle | `/home/gradle/.gradle/caches`（见 examples） |
| pip | `/root/.cache/pip` |
| npm | `/root/.npm` |
| **Web / SPA → nginx** | 见 `examples/Dockerfile.nginx`（多阶段构建，Registry 镜像即前端制品） |

可选 `cache_ref`：Registry 层缓存（跨 Agent）。重新导入 Job 后表单可见。

## 构建插件镜像

```bash
cd plugins/container
docker build --pull=false -f image_build/Dockerfile -t image_build:latest .
```

## 导入 Job

控制台导入 `image_build.json`。默认 `privileged=true`、`mount_build_cache=true`。

## 典型入参

```text
context_path=examples/demo-order          # 相对 /workspace/shared
dockerfile_path=Dockerfile
image=registry.example.com/demo-order:v1
push=true
build_args=VERSION=v1
enable_build_cache=true
registry_username=...
registry_password=...
```

流水线中通常由前序步骤 clone 代码到 shared；`git_url` 也可配在本 Job 的 runner 上。

## 输出

`/tmp/output.env`：`status` / `image` / `image_digest` / `pushed` / `oci_path`
