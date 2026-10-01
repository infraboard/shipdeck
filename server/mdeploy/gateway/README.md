# 网关管理（gateway）

产品入口：**资产中心 → 网关管理**。身份复用环境公共设施 `kind=gateway`，`{id}` = `facility_id`。
网关按环境登记，不跟项目空间走；运维部署侧只保留空间隔离的部署/发布业务。

切流 / 调权仍在发布会话。业务白名单见 [DESIGN.md](./DESIGN.md) §9：网关启用一种模式并登记 key，会话和全链路把这次的值写入规则清单，命中只盖 `x-release-tag`。本模块同时负责登记、探测和路由总览。路由表不改权重。

## API

前缀：`/api/devops-server/v1/gateway`

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/catalog` | 引擎 / 共享模式 |
| GET | `/` | 列表（`environment_id` 可选，默认当前空间可见的全部环境） |
| GET | `/{id}` | 详情 + 探测 + 摘要 |
| POST | `/` | 创建 Facility(kind=gateway) |
| PUT | `/{id}` | 更新 |
| DELETE | `/{id}` | 删除（有显式或隐式绑定时拒绝；请先停用或改绑） |
| POST | `/probe` | 创建前探测 |
| POST | `/{id}/probe` | 已登记探测（回写 `version` + `gateway.last_probe_*` labels） |
| GET | `/{id}/routes` | Admin 路由 + 泳道左连；孤儿 = 纳管但本环境无对应存活 DeployUnit；`dns_status` 来自 `cmdb/domain.CheckGatewayHosts`（前端路由 Tab 摘要展示，完整 Zone/RR 跳转「域名管理」） |
| GET | `/{id}/upstreams` | 上游 |
| GET | `/{id}/bindings` | 绑定的部署单元 |
| GET | `/{id}/metrics` | Prometheus 或 APISIX scrape；QPS / 4xx / 5xx / route Top |

按 ID 的读写（详情 / 更新 / 删除 / 探测 / routes / upstreams / bindings / metrics）均带当前工作空间可见性校验：公共网关全可见；空间独占仅登记空间可见，否则 `404`。

## 登记

| Facility | 含义 |
|----------|------|
| `address` | Admin API |
| `credential_secret_id` | Secret，明文 = `X-API-KEY` |
| `share_mode` | `shared`（环境公共）/ `namespace`（空间独占） |
| `dataplane_url` / `metrics_url` | 数据面 / Prometheus 或 APISIX `/apisix/prometheus/metrics` |

解析：`facility.PickGateway`（唯一公共网关自动选；空间独占必须钉 `gateway_facility_ref`，且校验当前工作空间）。
列表：SQL 侧过滤可见性后再分页（`shared` 全可见 + 当前空间的 `namespace`/`dedicated`）。
历史 `dedicated` 读写时归一为 `namespace`。应用白名单 `allowed_app_ids` 已从网关产品面移除（Facility 列保留兼容）。

## 本地联调（APISIX）

```bash
./server/scripts/apisix-dev-up.sh
# Admin :9180  Dataplane :9080  Metrics :9091
# 凭证：server/etc/apisix.dev.env（gitignore）
# 默认 X-API-KEY：edd1c9f034335f136f87ad84b625c8f1
```

脚本种子：独立 upstream `devops-demo-httpbin-up`、未纳管路由 `devops-demo-httpbin`（prometheus）、纳管孤儿路由 `devops-orphan-lane`。
在「网关管理」登记 `http://127.0.0.1:9180` + Token Secret（明文=Admin Key）即可探测 / 路由 / 指标。

```bash
# 后端已启动后一键冒烟
./server/scripts/apisix-gateway-smoke.sh
./server/scripts/apisix-traffic-smoke.sh        # 直调切流
./server/scripts/apisix-session-gray-smoke.sh     # 发布会话灰度白名单+切流+办结
./server/scripts/apisix-session-canary-smoke.sh   # 发布会话金丝雀调权 20%→0%
```
