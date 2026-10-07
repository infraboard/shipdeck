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
| prod 环境 APISIX | `make apisix-prod-up` | 网关设施 `local-apisix-prod` 用的那套（Admin `19180`、数据面 `19080`），定义在 `server/pkg/apisix/testdata/docker-compose-prod.yml`。与 e2e 那套并存 |
| 完整 Vault 策略 / AppRole | `./server/scripts/vault-dev-up.sh` | 仅测 Vault 引擎时需要；会重建 `devops-vault` |

> ⚠️ **两套 APISIX 都必须挂 `shipdeck-dye.lua` + `shipdeck-admit.lua` 两个插件文件。**
> `docker-compose-prod.yml` 曾经只存在于 `/tmp` 且漏挂 `shipdeck-admit`，于是 prod 容器里跑的是很久以前
> `docker cp` 进去的**旧副本**：旧插件没有 `init` 钩子，拉名单只在请求经过入口时发生一次，
> 网关 2 分钟没流量就把所有实例判离线、白名单回到未生效。`make check-env` 第 5 节会比较
> 容器内与仓库的插件 md5，这类「跑的不是当前代码」会被直接报出来。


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

## 环境体检

```bash
make check-env        # 等价 ./server/scripts/dev-env-check.sh
```

只读，不改环境；退出码 0 = 无失败，1 = 有失败。除工具链 / 依赖容器 / 依赖端口 / 应用层外，
第 5、7 节专门针对联调最常卡壳的地方：

- **APISIX 网关**：容器、Admin API、数据面，以及**逐条上游节点的 TCP 存活**；
  `shipdeck-admit` 是否已挂到路由、插件的回调地址（snapshot/ack）从宿主机是否可达。
- **白名单链路**：每个启用白名单模式的网关，最近回报时间与在线实例数（阈值默认 120s）。

上游节点不可达时，脚本按证据分三类，不会把「还没发布」误报成故障：

| 分类 | 判据 | 级别 |
|---|---|---|
| 未部署 | 节点地址命中某个 `phase≠running` 的部署单元的 `backend_ref` | `!` 警告（发布后自然恢复） |
| 集群内地址 | 节点是私网 IP（`10.` / `172.16-31.` / `192.168.`），容器里的 APISIX 够不到 | `!` 警告（应改 NodePort 或 `host.docker.internal`） |
| 真·不可达 | 以上都不是 | `✗` 失败（这才是要修的配置错） |

三个这套环境里真实踩到过的坑，脚本会直接报出来：

1. **上游指着已死的旧端口**。APISIX 上游可能还是早先 `kubectl port-forward` 那套 `181xx`，
   而账本 / k8s 已经换成 `30xxx` → 数据面一律 502。这类会落到「真·不可达」并列出每个节点。
   修法是把上游节点按账本整体替换（注意 APISIX 的 **PATCH 会合并 `nodes` 而不是替换**，
   要带完整可写字段 PUT：`id/name/type/nodes/labels/checks`，不要回传 `create_time/update_time`）。
2. **没配数据面回调**。起控制面时缺 `MDEPLOY_ADMIT_CALLBACK_BASE` / `MDEPLOY_ADMIT_CALLBACK_TOKEN`，
   白名单插件挂不上，规则永远停在未生效。注意地址要是**容器能访问到的**宿主地址
   （`host.docker.internal` 或它解析到的 `192.168.65.254`），写 `127.0.0.1` 不行。
3. **容器里跑的不是当前插件代码**。`shipdeck-admit.lua` 的旧版本把拉取定时器放在 `init_worker`
   （且没有 `init`），实际只有请求打到入口才回报一次 —— 网关 2 分钟没流量就全部判离线、
   名单回到未生效。**这一点在仓库代码里已经修好**（`_M.init` 里起定时器，`rewrite` 里直接
   把命中请求切到临时槽 upstream），但如果某个网关的 compose 漏挂了插件文件、容器沿用当年
   `docker cp` 进去的旧副本，就会复现。脚本第 5 节会比较容器内与仓库的插件 md5 直接报出来，
   修法：`make apisix-prod-up`（或 `make apisix-up`）重建后 `apisix reload`。

> 另外两个已知的 demo 拓扑约定，脚本会如实报告但不一定算错：
> `-pre` 之外的服务槽（如 `demo-order-prod-serving`）如果还没发布，账本 `phase` 是
> `pending/stopped`，上游自然打不通 —— 属上表第一类。
