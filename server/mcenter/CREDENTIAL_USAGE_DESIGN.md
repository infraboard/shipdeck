# API Key 用量统计设计

> 与 [AUTHZ_DESIGN.md](./AUTHZ_DESIGN.md) §7.4、凭证中心联动。热路径写 Redis，定时刷库；鉴权不因统计失败而阻塞。

## 1. 结论

| 项 | 约定 |
|----|------|
| 范围 | 仅长期 `api_token`（不含 Runtime / 会话 / PAT） |
| 热存储 | Redis Hash + List + dirty Set |
| 冷存储 | `token_usage_stats` 一行/凭证 |
| 采集 | 中间件鉴权通过后异步 Observe；deny 单独计数并写入 recent |
| 读 | Redis 优先，与 DB merge（计数取 max，last_* 取更新，first_* 取更早） |
| 卫生 | `never_used` / `active` / `stale`（闲置 ≥ **90 天**，对齐 AWS Access Key 实践） |

## 2. Redis

前缀 `mcenter:cred_usage:`

- `h:{id}`：`req`/`ok`/`err`/`deny` + `first_at`/`last_at`/`last_ip`/`last_method`/`last_path`/`last_ua`/`ns`/`kind`
- `r:{id}`：近 20 条 JSON（`LPUSH` + `LTRIM 0 19`；含成功与 **deny**）
- `dirty`：待刷库 `token_id`

写入：异步 channel（4096）→ worker Pipeline；`HSETNX first_at`；满则丢弃。`status=0` 按 200 计。

## 3. 刷库

Controller `credential_usage`，`mcron @every 1m`：`SSCAN dirty` → UPSERT（计数 max；first 取更早）→ `SREM`；单次上限 500。吊销时 `ClearHot`，DB 行保留。

## 4. API / UI

| 项 | 说明 |
|----|------|
| `GET .../api_keys/{key_id}` | 详情（`last_used_at` / `first_used_at` / `usage_status`） |
| `GET .../api_keys/{key_id}/usage` | 汇总 + recent[] + source/synced_at |
| 列表 | 名称进详情；最近使用（Redis∪DB）；从未使用 / 闲置徽章与汇总 |
| 详情页 | 概览（scopes→OpenAPI 覆盖 + 卫生标签）/ 使用统计（刷新+15s 轮询）/ 操作 |

## 5. 行业对齐（一期）

已覆盖：Last used、IP/path、计数、deny、近 N 条、Never used、Stale、First used、Scope 覆盖面、异步热路径。  
**明确不做**：全量访问日志检索、时序柱状图、Runtime/PAT 用量详情、统计写 `tokens.extras`、统计失败影响鉴权、邮件闲置告警。

## 6. 实现入口

- `server/mcenter/token/usage/`（recorder / flush / read）
- `token/middleware/auth.go` 埋点
- `serviceaccount` Describe/Usage；前端 `ServiceAccountApiKeyDetailPage.vue` / List
