# 本地开发依赖

控制面、Agent、控制台在宿主机跑（`make run-server` / `run-agent` / `run-web`），便于 IDE 断点。  
**本栈只跑它们依赖的基础设施**，一份 compose、一个入口。

## 启动 / 重建

```bash
make deps-up          # 已运行则重建容器，等到 healthy（数据卷保留）
make deps-ps          # 看状态
make deps-down        # 停止（不删卷）
```

等价：

```bash
./docs/dev-up.sh
docker compose -p shipdeck-deps -f docs/docker-compose.yml ps
```

`dev-up.sh` 会把本机数据卷名记在 `docs/.deps-volumes.env`（已 gitignore），避免容器被删后下次 up 建出空库。

Vault **dev** 是内存 KV（token `devops-root`）。**不要轻易重建**：设施 Secret（如 MinIO `e2e_minio`、kubeconfig）存在 Vault 时，KV 一空，取密会 **404**（制品报告 / 集群部署都会断），但 MinIO 里的对象还在。`make deps-up` 若发现 Vault 已健康会跳过重建。首次起来或确需重建后：

```bash
./server/scripts/vault-reseed-demo.sh   # kubeconfig + APISIX admin + MinIO
# 或到「密钥」里把 vault 引擎密钥重新保存一次（不要把脱敏 ****** 写回去）
```

L2+ Secret 必须有访问白名单。新建环境的 Kubernetes 设施 / 部署单元要写进 kubeconfig Secret 的 allowlist，否则探测是 403、部署会取不到凭证。

### Docker Desktop 系统代理

本机若开了 HTTP/HTTPS 代理（Docker Desktop *System proxy*），**必须把 `localhost,127.0.0.1,::1` 加进 Bypass**。否则 kubelet/`docker pull` 拉 `127.0.0.1:5001` 本地仓库会一直 `Waiting`，最终 `ErrImagePull: context canceled`。改 Bypass 后需重启 Docker Desktop 才生效。

## 服务与端口

与 `server/etc/application.toml` 对齐：

| 服务 | 容器名 | 宿主机 | 说明 |
|------|--------|--------|------|
| MySQL 8.0 | `mysql` | `3306` | 库 `go20`，`root` / `123456`，`utf8mb4` |
| Redis 7.4 | `redis` | `6379` | 无密码；锁 / 缓存 / Presence |
| NATS | `devops-nats` | `4222` / 监控 `8222` | 默认 `nats://127.0.0.1:4222`（mcube bus） |
| Vault -dev | `devops-vault` | `8200` | token `devops-root`；KV 挂载 `secret/` |
| MinIO | `dev-minio-1` | API `9000` / 控制台 `9001` | `minioadmin` / `minioadmin`；桶 `shipdeck-reports` |
| Registry | `local-registry` | `5001` | 本地推插件 / 演示镜像 |

不在本栈：

| 组件 | 入口 | 原因 |
|------|------|------|
| 控制面 / Agent / Web | `make run-*` | 要可调试，不进容器 |
| APISIX + etcd | `make apisix-up` | 流量联调夹具，`server/pkg/apisix/testdata`。etcd 用本机已有 `bitnamilegacy/etcd:3.5.11`；APISIX 默认 DaoCloud。Docker Desktop 系统代理下 **不要** `docker pull` Hub（会卡死），缺镜像：`./server/scripts/docker-pull-daocloud.sh apache/apisix:3.18.0-debian`。数据面占 `9080` |
| 完整 Vault 策略 / AppRole | `./server/scripts/vault-dev-up.sh` | 仅测 Vault 引擎时需要；会重建 `devops-vault` |

## 旧入口

| 旧文件 | 现状 |
|-------|------|
| `deploy/local-ci-infra/docker-compose.yml` | 已被本栈覆盖（NATS / Vault / MinIO / Registry）；不要并行 `up` |
| `server/cmdb/facility/dev/minio-compose.yml` | 同上，MinIO 以本栈为准 |

## 健康判定

`make deps-up` 使用 compose `healthcheck` + `--wait`，再对宿主机端口做一次探测。失败时看：

```bash
docker compose -p shipdeck-deps -f docs/docker-compose.yml logs
```
