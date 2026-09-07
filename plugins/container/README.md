# 容器镜像插件（container）

| 插件 | 说明 |
|------|------|
| [image_build](./image_build/) | BuildKit（`buildctl-daemonless`）构建 Dockerfile |
| [image_push](./image_push/) | 本地 push / 远程 copy / OCI 推送 |

## 构建

```bash
cd plugins/container
docker build --pull=false -f image_build/Dockerfile -t image_build:latest .
docker build --pull=false -f image_push/Dockerfile -t image_push:latest .
```

## 流水线建议

```text
git_clone（plugins/git）
  → image_build（push=true 或 载入本地 / 导出 OCI）
  → image_push（可选：local / oci / 跨仓 copy）
  → register_artifact（plugins/artifact_evidence/register）
  → image_scan / sbom / signature …
```

语言完整 CI 模板见 [`docs/templates`](../../docs/templates/)。

## 约定

1. 只吃环境变量；Secret 由平台展开  
2. 写 `/tmp/output.env`  
3. BuildKit 任务需 `privileged=true`  
4. 本地 Docker 交互需 `mount_docker_sock=true`（Agent 已支持）  
5. **依赖缓存**：`mount_build_cache=true` 挂载 Agent `cache/buildkit`；业务 Dockerfile 用 `RUN --mount=type=cache`（见 [image_build/BUILD_CACHE_DESIGN.md](./image_build/BUILD_CACHE_DESIGN.md)）  
6. Job `extension.uses_workspace=true`：流水线物化后参与 **Workspace 亲和**（同 Agent sticky），见 `server/flow/pipeline/WORKSPACE_AFFINITY_DESIGN.md`  
7. `image_push` 若仅用 `mode=copy`（纯远程），可在步骤上设 `workspace_affinity=none` 并关掉 `uses_workspace` 以解除粘滞
