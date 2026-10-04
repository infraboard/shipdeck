# 部署单元（deploy_unit）

多态部署载体：`AppService × Environment × Platform/Kind`。

- 包名：`deployunit`
- 表：`mdeploy_deploy_units`
- 详见上级 [READMD.md](../READMD.md) 第 4 节
- **发布档案（标准/验证、蓝绿槽位、泳道）**：[DESIGN.md](../DESIGN.md) §3
- **设计完整性 Review**：[REVIEW.md](./REVIEW.md)

## 状态模型（正交双维）

| 字段 | 含义 | 取值 |
|------|------|------|
| `status` | **管理态**：是否允许运维/发布 | `active` / `disabled` / `deleting` |
| `phase` | **运行态**：对齐 K8s Deployment 统一抽象 | 见下表 |

创建默认：`status=active`，`phase=pending`（仅配置，未真正部署）。

### 运行态 `phase`

| 值 | 说明 | 行业对齐 |
|----|------|----------|
| `pending` | 待部署 | Missing / 未发布 |
| `deploying` | 部署中（升级/首次） | Progressing |
| `running` | 正常运行 | Available / Healthy |
| `rolling_back` | 回滚中 | Progressing (rollback) |
| `paused` | 发布暂停（门禁） | Paused |
| `degraded` | 降级运行（仍可服务未达期望） | Degraded |
| `failed` | 部署失败（基本不可用） | ReplicaFailure / Failed |
| `stopped` | 已停止：副本为 0，**Deployment 仍在** | Scaled to 0 |
| `released` | 已释放：**Deployment 已删除**；单元与部署记录保留 | Missing after delete |
| `suspended` | 已挂起（管理停用） | Suspended |
| `unknown` | 未知 | Unknown |

字典：`GET /deploy_unit/catalog`（`statuses` / `phases` / tooltips）。

标记已释放：`POST /deploy_unit/{id}/mark-released`（不删单元、不删部署记录）。历史别名 `scaled_down` 归一为 `stopped`。

## 操作记录（审计）

部署单元详情「操作记录」Tab：按 `label.deploy_unit_id` 聚合本单元相关变更（`GET /pipeline_events?deploy_unit_id=`）。

| 资源 | 主要事件类型 | 写入时机 |
|------|-------------|---------|
| 部署单元 | `deploy_unit.created/updated/deleted/phase_changed/released` | 创建/更新/删除/运行态回写/标记释放 |
| 应用配置 | `deploy_config.*` / `config_attachment.*` / `config_release.published` | 配置块关联、发布与回滚 |
| 部署记录 | `service_deploy.created/succeeded/failed/cancelled/rollback` | 发起/终态同步/取消/回滚 |
| 运行实例 | `service_instance.synced/updated/deleted` | 同步实例、状态更新、删除 |

事件落在业务 `namespace`（与 Job 等一致），查询时带 `deploy_unit_id` 即可，无需写 `namespace=system`。

## 访问入口与探测

给人打开的地址和给网关/探针打的路径是两件事，都挂在部署单元 `access` 上（不落库）。

| | 访问地址 `access.url` | 探测 `access.probe_path` |
|---|---|---|
| 谁用 | 人在浏览器打开 | K8s 就绪/存活探针、APISIX 主动检查打到**节点** |
| 怎么来 | `external_url`，否则数据面 + `path_prefix` | 本单元已开启的探针路径 > 服务 `health_check` > `/healthz` |
| 没配时 | 「去添加网关」或「无公网入口」 | 展示默认 `/healthz`，**不**下发网关检查 |

服务健康检查留空即默认 `/healthz`。填了路径，或在部署配置里打开就绪/存活（虚拟机选 HTTP 并填写路径），下次切流才会把主动检查写到 APISIX。默认路径不下发，避免服务没有该接口时被摘出流量。

业务路由带前缀（如 `/routes`）时，不把 `数据面 + /healthz` 当成可点链接：那条路径可能落到别的路由。探测打在节点上，不经过路由前缀。

主入口在部署单元「流量绑定」卡片的「访问」一栏：地址、测试连通和报文跟网关、路由、节点放在一起。运行面概览只在没有南北向入口时写一句「无公网入口」。服务详情只摘要各环境那条地址，不再做第二份表单。

### 部署后的「测试连通」

按钮在「流量绑定」卡片的访问栏，`POST /deploy_unit/{id}/gateway_check`（`deploy:read`）。平台从**数据面**发一次请求，确认边缘网关**对外入口路由**可达。默认打 **`GET /<service>/version`**（`access.gateway_check_url`），不用业务 POST；响应里看 `version` 与 `instance` 判断打到哪一个实例。

> **多槽（金丝雀 / 蓝绿等）**：多个单元共用同一入口地址。连通测的是「泳道路由是否通」，再按网关权重分流；**不是**钉死打到当前单元。
>
> | 本单元接流 | UI 行为 |
> |---|---|
> | `0%` | 禁用正式槽入口测试（开发测试 / 测试入口 / 生产测试），原因：网关不会把请求分到本单元 |
> | `1%～99%` | 可测，文案标明共享入口、约 X% 可能到本单元 |
> | `100%` | 可测，文案标明本单元承接全量 |

单槽 / 未传权重时，仍按「经本服务路由测入口」理解。

| 情况 | 请求打到哪 |
|------|------------|
| 本单元路由能覆盖 `GET /<service>/version`（如 `/payments*` → `/payments/version`，`/*` → `/version`） | 数据面 + 版本路径（连通测试默认） |
| 本单元路由能覆盖探测路径（如 `/*` 覆盖 `/healthz`，`/stock*` 覆盖 `/stock/healthz`） | 数据面 + 探测路径（版本路径不可用时回落） |
| 路由是精确路径或前缀盖不住版本/探测路径（如路由 `/routes`，探测 `/healthz`） | 业务访问地址。否则 `/healthz` 会落到同网关上的别的服务 |
| 没有南北向入口 / 没有访问地址 | 按钮禁用并说明原因 |
| 多槽且本单元权重为 0 | 按钮禁用并说明原因（测不到本单元） |

判定：2xx 为通过；502/503/504 或连不上为「网关没到达节点」；其它状态码表示请求已进这条路由，但服务没有返回成功。

同一次结果带上 HTTP 报文。报文不铺在卡片上，点「测试连通」后在弹窗里看：先显示正在发出的请求，返回后补上响应。关掉弹窗后，卡片只留一句结论，可再打开「查看报文」。不再另发第二次请求：

- **请求报文**：方法、路径、协议、Host，以及这次探测自己带的头。
- **响应报文**：状态行、响应头、正文。网关 502 时看 `X-APISIX-Upstream-Status` 和错误页，能区分「门打不开」和「门开了但节点没接住」。
- 不跟随 3xx，重定向本身就是这次的响应。正文只保留前 4KB；`Cookie` / `Authorization` 只留头名。连不上时响应区写明超时、连接被拒绝或连接失败，不把内部拨号错误原文贴出来。

全链路里每个成员各自有一条边缘路由（入口 `/routes`、库存 `/stock*`）。按钮只测当前单元这一条，不顺着东西向把整条链路打一遍。同泳道时结果里会写明这一点。节点上的 `/healthz` 仍留给就绪探针和 APISIX 主动检查，和这次「从门口走进来」不是同一次请求。
