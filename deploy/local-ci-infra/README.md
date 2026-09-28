# 本地 CI 基础设施

> **已收口**：NATS / Vault / MinIO / Registry 与 MySQL、Redis 一并纳入 [`docs/docker-compose.yml`](../../docs/docker-compose.yml)。日常请用 **`make deps-up`**（说明见 [`docs/DEV_DEPS.md`](../../docs/DEV_DEPS.md)）。  
> 本目录 compose 不要再并行 `up`，会抢同一批端口与容器名。

用于本地构建/推送 `artifact_evidence` 插件镜像，以及联调 MinIO、NATS、Vault。

## 启动

```bash
make deps-up
```

- **Registry**：`127.0.0.1:5001`（容器 `local-registry`）
- **MinIO**：API `9000`，控制台 `9001`（`minioadmin` / `minioadmin`，容器 `dev-minio-1`）
- **NATS**：客户端 `4222`，监控 `8222`（容器 `devops-nats`）
- **Vault dev**：`8200`，root token `devops-root`（容器 `devops-vault`）

若需初始化 devops-mflow 策略与 AppRole（与线上一致），在 Vault 就绪后执行：

```bash
./server/scripts/vault-dev-up.sh
```

（脚本默认连接 `127.0.0.1:8200`；若 compose 已启动 `devops-vault`，可先 `docker rm -f devops-vault` 再跑脚本，或仅用手动 `curl` 做最小验证。）

## 构建并推送插件基座

默认推到阿里云 ACR **`godev`**（`registry.cn-hangzhou.aliyuncs.com/godev/...`）。网络不稳时先把工具落到本地 `_tools/`（Dockerfile 只 COPY）：

```bash
make -C plugins/artifact_evidence ensure-tools   # artifact_evidence/_tools
./plugins/container/scripts/ensure-tools.sh      # container/_tools（crane / buildkit）
make -C plugins/artifact_evidence build-base push-base
make -C plugins/artifact_evidence build-all push-all   # 可选：全部插件
```

仅推本地 registry 时覆盖：

```bash
make -C plugins/artifact_evidence push-all \
  REGISTRY=127.0.0.1:5001/base PLUGIN_REGISTRY=127.0.0.1:5001/base
```
