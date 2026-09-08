# CI 模板导入清单

目标链路：

```text
clone →（语言源码证据并行）→ image_build → image_push
  → register_artifact →（镜像证据并行：scan / sbom / sign）
```

## 1. Secret（空间级）

| Secret 名 | 用途 | 字段 |
|-----------|------|------|
| `devops_api_token` | 制品登记 + 证据上报 | `value`=API Token；`metadata.server_url`=平台根地址 |
| `registry` | `image_push` 登录 | `value`=密码；`metadata.username`=用户名 |

> 「制品凭据」不是独立 Job，靠 Secret 展开进 Job 环境变量。

**推荐（业务空间）：** 凭证管理 → **开通平台 CI** → 后端幂等创建托管 **reference**（`managed`+`platform_ci`，本地无密文、禁止改绑；已有同名则跳过）。  
前提：平台管理员已在 **系统空间** 创建上述 Secret，并在「跨空间共享」中授权当前业务空间。权限：`flow.secret:provision_platform_ci`。

**系统空间：** 凭证管理 → **CI 凭据** 预填创建密文值，再配置 Share。业务空间勿占用约定名手工新建。  
Docker Desktop 下 `server_url` 常用 `http://host.docker.internal:8080`。

## 2. 通用 Job（所有完整模板）

| Job JSON | 镜像 tag（示例） |
|----------|------------------|
| `plugins/git/git_clone/git_clone.json` | `git_clone:latest` |
| `plugins/container/image_build/image_build.json` | `image_build:latest` |
| `plugins/container/image_push/image_push.json` | `image_push:latest` |
| `plugins/artifact_evidence/register/register_artifact.json` | `register_artifact:latest` |
| `plugins/artifact_evidence/image_scan/…` | `image_scan:latest` |
| `plugins/artifact_evidence/sbom/…` | `sbom:latest` |
| `plugins/artifact_evidence/signature/…` | `signature:latest` |

**控制台一键导入（推荐）：** 插件市场 → **从内置导入** →「镜像 CI 通用」；语言证据选 Go/Java/Node/Python 包。  
同名已发布会跳过；**新建或仍为草案的会自动发布**（流水线只能引用 `published` Job）。

构建证据类镜像：

```bash
cd plugins/artifact_evidence
make build-common   # register + image_scan + sbom + signature
# 或 make build-all / make build-go / build-java / build-node / build-python
```

## 3. 按语言额外 Job

| 语言 | 模板 | 额外 Job |
|------|------|----------|
| Web / SPA | [`web/ci-image.pipeline.json`](./web/ci-image.pipeline.json) | （无；Dockerfile 用 Nginx 示例） |
| Go | [`go/ci-image.pipeline.json`](./go/ci-image.pipeline.json) | `go_unit_test` `go_coverage` `go_code_quality` `go_sast` `go_sca` |
| Java | [`java/ci-image.pipeline.json`](./java/ci-image.pipeline.json) | `java_unit_test` … `java_sca` |
| Node | [`node/ci-image.pipeline.json`](./node/ci-image.pipeline.json) | `node_unit_test` … `node_sca` |
| Python | [`python/ci-image.pipeline.json`](./python/ci-image.pipeline.json) | `python_unit_test` … `python_sca` |
| 仅镜像 | [`_shared/ci-image.pipeline.json`](./_shared/ci-image.pipeline.json) | （无语言证据） |

## 4. 导入后必改

1. 各步骤 `agent_lable.env_name`（模板默认 `dev`）——编辑器 Hero / 画布工具栏有 **「统一 Agent 环境」**，可一次改全部步骤
2. 运行参数：`git_url` / `repo_name` / `image` / `namespace` / `service_id` / `environment_id`
3. 生产：`dry_run=false`
4. Java：`java_sast` / `java_code_quality` 需工程已产出 SpotBugs / Checkstyle 报告（或填 `report_path`）；缺报告时步骤 `continue`，不挡构建
5. Node：`node_sast` 同理（Semgrep 报告）

从内置模板进入编辑器时会显示检查清单（Job 已发布、Secret、镜像、Agent 环境）。

**Web / SPA demo：** 本仓已含 [`web/Dockerfile`](../../web/Dockerfile)。导入「Web / SPA（Nginx→Registry）」模板后，默认 `context_path=shipdeck/web`；详见 [`web/README.md`](./web/README.md)。

控制台亦可：

1. **凭证管理** → **开通平台 CI**（业务空间托管引用系统空间已 Share 的 `devops_api_token` / `registry`）
2. **插件市场** → **从内置导入**（Job 包：批量 Create + 自动发布）
3. **流水线模板** → **从内置创建**（模板草稿）

## 5. 输出串联（模板已写好）

| 下游 | 引用 |
|------|------|
| 源码证据 `git_sha` | `${clone.commit_sha}` |
| register `digest` | `${push.image_digest}` |
| 镜像证据 `artifact_id` | `${register.artifact_id}` |
