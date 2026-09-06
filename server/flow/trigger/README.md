# 流水线触发（trigger）

Webhook / 手动触发 → 匹配 Policy → 展开 Template → `pipeline.RunPipeline`。

**模型边界**

| 层 | 职责 |
|----|------|
| Application | 仓库身份：Webhook 用 `repo_url` 解析应用 |
| AppService | 构建单元：`changed_paths` × `Path` 命中服务 |
| Trigger Policy | **只绑 `service_ids`** → 流水线模板 |

## 范围

- Policy CRUD（必填 `service_ids`；`priority` + 可选 path include/ignore）
- ManualTrigger（`service_id`；单服务策略可省略）
- Webhook：`custom` / `gitlab` / `github`；按命中服务 fan-out
- TriggerRecord 落库、幂等与重投
- 模板 `supported_events`、审计、Cron 挂 Policy

## 流程

```text
POST /webhook/{provider}?namespace=&app_id=
  → 校验 Secret / HMAC
  → Extract → RepoPath 解析 Application（解析层，非策略绑定）
  → changed_paths × AppService.Path → 命中服务（最长路径优先）
  → 每个命中服务：MatchPolicy（须 service_ids 包含该服务）
  → Expand + RunPipeline（注入 service_* 参数）
```

无 `changed_paths` 或未命中任何服务 Path → unmatched（无法区分 monorepo 服务）。

## 匹配

| 字段 | 说明 |
|------|------|
| `service_ids` | **必填**，策略唯一绑定对象 |
| `priority` / branch / tag / path_* | 附加过滤 |

## 手动触发

`POST /manual`：`policy_id` 必填；多服务策略须传 `service_id`；可选 `branch` / `tag` / `commit` / `env_name`。

## Cron

`target_type=trigger_policy` → `FirePolicy`；`target.service_id` 在策略绑多个服务时必填（单个可省略）。

## Webhook 鉴权

| 配置 | 说明 |
|------|------|
| `FLOW_TRIGGER_WEBHOOK_SECRET` | 生产必配 |
| `FLOW_TRIGGER_WEBHOOK_ALLOW_INSECURE` | 未配密钥是否放行（默认 true） |

## API

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/catalog` | 字典 |
| GET/POST | `/` | 策略（创建须 `service_ids`；列表/详情可 `with_template` / `with_services`） |
| GET/PUT/DELETE | `/{id}` | 策略 |
| POST | `/manual` | 手动触发 |
| POST | `/webhook/{provider}` | Webhook |
| GET | `/records` `/records/{id}` | 记录 |
| POST | `/records/{id}/retry` | 重投 |
