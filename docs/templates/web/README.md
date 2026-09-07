# Web / SPA CI 流水线模板

| 文件 | 说明 |
|------|------|
| [ci-image.pipeline.json](./ci-image.pipeline.json) | 前端静态站 → **Nginx 镜像** → **Registry 当制品仓** |

## 制品策略

```text
npm build（多阶段 Dockerfile 内）
  → nginx:alpine 镜像（内含 dist/）
  → push 到容器 Registry   ← 不可变前端制品
  → register_artifact
```

不强制 MinIO zip。测试 / 私有化直接部署该镜像；公网 CDN 以后可从同一 gitsha 再 sync。

## 拓扑

```text
clone → build(Nginx) → push(Registry) → register
                                         ├─ image_scan / sbom / sign
```

源码证据（`node_*`）未默认挂上，方便 demo 先跑通；需要时从 [Node 完整 CI](../node/ci-image.pipeline.json) 拷贝并行步骤。

## Dockerfile（本仓已就绪）

| 文件 | 用途 |
|------|------|
| [`web/Dockerfile`](../../../web/Dockerfile) | ShipDeck 控制台正式构建（含可选 `/api` 反代） |
| [`web/docker/nginx-entrypoint.sh`](../../../web/docker/nginx-entrypoint.sh) | 按 `API_UPSTREAM` 生成 nginx 配置 |
| [`examples/Dockerfile.nginx`](../../../plugins/container/image_build/examples/Dockerfile.nginx) | 独立前端仓可复制的精简版 |

模板默认参数（本仓 monorepo）：

| 参数 | 默认 / 示例 |
|------|-------------|
| `repo_name` | `shipdeck` |
| `context_path` | `shipdeck/web` |
| `dockerfile_path` | `Dockerfile` |
| `build_args` | `BUILD_CMD=npm run build-only,DIST_DIR=dist` |
| `image` | `registry.example.com/shipdeck/web:v1` |

可选：`API_UPSTREAM=http://host.docker.internal:8080`（Docker Desktop 反代本机 server）。

## Demo 最短清单

1. **Secret**：`devops_api_token`、`registry`（凭证 → CI 凭据）
2. **Job**：插件市场 → 从内置导入「镜像 CI 通用」；Agent 上已有对应镜像
3. **模板**：流水线模板 → 从内置创建「Web / SPA（Nginx→Registry）」
4. **统一 Agent 环境** + 填写 `git_url` / `image` / `service_id` / `environment_id`
5. 运行；成功后 Registry 中该 tag 即为前端制品

本地先验证镜像（可选）：

```bash
cd web
docker build --pull=false \
  --build-arg BUILD_CMD="npm run build-only" \
  --build-arg API_UPSTREAM=http://host.docker.internal:8080 \
  -t shipdeck-web:local .
docker run --rm -p 8088:80 --add-host=host.docker.internal:host-gateway shipdeck-web:local
# 浏览器打开 http://localhost:8088
```

## 导入前准备

Job：`git_clone`、`image_build`、`image_push`、`register_artifact`、`image_scan` / `sbom` / `signature`；Secret 同上。
