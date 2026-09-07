# image_build 依赖缓存设计

> **目标**：Maven / Go Module / PyPI（及 npm/Gradle）构建时**不要每次全量走公网拉包**。  
> **状态**：P0–P2 已落地（2026-09-07）；按 namespace 隔离 + CachePrune API。

---

## 1. 问题

`image_build` 用 **BuildKit daemonless**（容器 `--rm`）。若不持久化 BuildKit 存储：

1. **层缓存丢失**：每次 `go mod download` / `mvn package` / `pip install` 都可能重新拉网。
2. **`RUN --mount=type=cache` 无效**：cache mount 数据存在 BuildKit root 下；容器销毁 = 缓存销毁。

另外：**Pipeline SharedDir 不适合存依赖缓存**——按 run 维度、终态可能 WorkspaceGC，且与亲和绑死；依赖缓存应跨多次流水线复用。

---

## 2. 分层（定稿）

| 层 | 路径 / 机制 | 生命周期 | 用途 |
|----|-------------|----------|------|
| **A. Pipeline SharedDir** | `shared/<runId>/` | run 内 + 可选 GC | 源码、OCI、制品 |
| **B. Agent BuildKit 根** | `{cache_dir_prefix}/buildkit` → 容器 `/var/lib/buildkit` | Agent 本机持久 | 层缓存 + Dockerfile `type=cache` |
| **C. Agent 语言目录** | `{cache_dir_prefix}/lang/{go,maven,pip,...}` | Agent 本机持久 | **非 Dockerfile** 的 shell/Job 直接跑包管理器 |
| **D. Registry 缓存（P1）** | `cache_ref` → `--import/export-cache type=registry` | 跨 Agent | Agent 无本地盘 / 弹性节点 |

**image_build 主路径 = B + 业务 Dockerfile 写 cache mount**。  
C 给 `mvn test` / `go test` 类 Job；不要把 `~/.m2` 塞进 SharedDir。

---

## 3. 为何 Dockerfile 必须写 `--mount=type=cache`

即使 BuildKit 根持久，若 Dockerfile 是：

```dockerfile
RUN go mod download
RUN go build -o /app .
```

只要 `go.mod` 变了，整层失效，**已下过的无关模块也会重拉**。  
正确写法把包缓存挂在 **不进镜像层** 的 cache mount 上：

```dockerfile
# syntax=docker/dockerfile:1
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    go mod download && go build -o /app .
```

ShipDeck **不能改用户 Dockerfile**；插件负责 **持久化 BuildKit 根**，文档/示例负责 **cache mount 约定**。

---

## 4. 主流语言约定（P0）

| 生态 | cache mount target | 说明 |
|------|-------------------|------|
| **Go** | `/go/pkg/mod` + `/root/.cache/go-build` | module + 编译缓存 |
| **Maven** | `/root/.m2` | 或 `/root/.m2/repository` |
| **Gradle** | `/home/gradle/.gradle/caches`（官方镜像）或 `/root/.gradle/caches` | 可加 wrapper |
| **Python/pip** | `/root/.cache/pip` | Poetry 另挂 `/root/.cache/pypoetry` |
| **npm** | `/root/.npm` | pnpm: `/root/.local/share/pnpm/store` |
| **apt**（可选） | `/var/cache/apt` + `/var/lib/apt` | 需关掉 docker-clean |

完整片段见同目录 `examples/Dockerfile.*` 与 README。

---

## 5. Agent / Runner 行为（P0）

### 5.1 配置

- `script_excutor.cache_dir_prefix`（默认 `cache`），与 `shared_dir_prefix` 并列。
- **不**参与 WorkspaceGC。
- **布局（P2）**：`cache/ns/<namespace>/buildkit`、`cache/ns/<namespace>/lang/…`（空 ns → `_default`）。

### 5.2 docker_runner

| 字段 | 默认 | 行为 |
|------|------|------|
| `mount_build_cache` | image_build=true | 挂载 `{CACHE_DIR_ABS}/ns/<ns>/buildkit` → `/var/lib/buildkit` |
| `cache_langs` | 空 | 逗号列表 `go,maven,pip,npm,gradle`，挂载 `ns/<ns>/lang/*` |

注入环境：`CACHE_DIR_ABS`、`DEVOPS_NAMESPACE`、`BUILDKIT_CACHE_MOUNTED=1`（挂载成功时）。

### 5.3 image_build 插件

| 入参 | 默认 | 行为 |
|------|------|------|
| `enable_build_cache` | true | false 时仍可构建，但日志警告「无跨次缓存」；true 且未挂载则警告 |
| `cache_ref` | 空 | Registry 缓存引用（跨 Agent） |

### 5.4 CachePrune（P2）

- 协议：`MSG_TYPE_CACHE_PRUNE (0x37)`
- HTTP：`POST /flow/agents/{id}/cache/prune`，body `{ "namespace", "scope": "all|buildkit|lang" }`
- `namespace=*` 清空全部 `cache/ns`（及兼容旧扁平 `cache/buildkit|lang`）
- 权限：`PermFlowAgentManage`；尽力而为（离线 ACK 容忍同 WorkspaceGC）

---

## 6. 与 Workspace 亲和的关系

- **SharedDir 正确性**仍靠 workspace affinity（clone → build 同机）。
- **依赖缓存**挂在 Agent 本机 `cache/`：同 Agent 多次构建自然复用；换 Agent 冷启动（可用 P1 Registry 缓存弥补）。
- Soft affinity（object_storage）换机时：源码可同步，**语言缓存不会跟着走**——预期行为。

---

## 7. 容量与安全

- BuildKit 根会胀：运维可调用 `POST /agents/{id}/cache/prune` 或清对应 `cache/ns/<ns>/`（仅影响加速）。
- 多租户同 Agent：P2 起按 `namespace` 隔离目录，降低依赖串扰。
- 私有 Registry / 私有 Maven：仍走用户 Dockerfile 与 Secret；缓存只加速重复下载。

---

## 8. 阶段

| 阶段 | 内容 | 状态 |
|------|------|------|
| **P0** | `cache_dir_prefix` + `mount_build_cache`；image_build 默认开启；语言 Dockerfile 示例 | ✅ |
| **P1** | `cache_ref` Registry import/export；编排/调试 UI 提示 Dockerfile cache mount | ✅ |
| **P2** | 按 namespace 隔离 `cache/ns/<ns>/`；`POST …/cache/prune` | ✅ |

---

## 9. 反模式

1. 把 `~/.m2` / `GOMODCACHE` 放到 `shared/<runId>/` 当「持久缓存」。
2. 只挂 BuildKit 根、业务 Dockerfile 仍用无 cache mount 的 `RUN pip install`（`requirements.txt` 一变仍全量拉）。
3. 假设 daemonless + `--rm` 会自动记住上次构建（必须挂 root）。
4. 用 `COPY` 整个本地 `.m2` 进镜像（镜像膨胀且不安全）。
