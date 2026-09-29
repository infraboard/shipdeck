# 域名管理（domain）

平台级 DNS Zone / HostBinding / 网关对账。设计见 [DESIGN.md](./DESIGN.md)。

## 边界（硬规则）

| 层 | 职责 |
|----|------|
| **同步** | 仅 [`plugins/tencent_sync/domain`](../../../plugins/tencent_sync/domain/)（官方 SDK → Resource Upsert + Zone Apply） |
| **本模块** | Zone 纳管、Binding、`CheckGatewayHosts`、提交同步 Job、接收插件 Apply |
| **禁止** | 主仓内嵌腾讯云 SDK / 手写 TC3 拉云 |

## HTTP

前缀：`/api/devops-server/v1/domain`

| 路径 | 说明 |
|------|------|
| `POST /zones/apply` | 插件入站（2A 镜像） |
| `POST /zones/{id}/sync` | 提交 Job（需 `agent_env_name`） |
| `POST /check_gateway_hosts` | 消费侧对账 |

权限：`cmdb.domain:read` / `cmdb.domain:manage`。

## 前端

| 入口 | 路径 |
|------|------|
| 主入口（资产中心） | `/resource/domains` |
| Zone 详情 | `/resource/domains/:id?tab=overview\|records\|bindings` |
| 周期同步 | Zone 概览 → 定时任务（Job=`tencent_domain_sync`） |
| 网关摘要 | 网关详情 → 路由 Tab `dns_status` + 跳转域名管理 |

详见 [DESIGN.md §10](./DESIGN.md)。
