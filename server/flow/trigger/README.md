# 流水线触发（trigger）

Webhook / 手动触发 → 匹配 Policy → 展开 Template → `pipeline.RunPipeline`。

## 范围（MVP）

- Policy CRUD（Namespace 隔离）
- ManualTrigger
- Webhook：`custom`（body=规范化事件 JSON）、`gitlab`（push / MR）
- TriggerRecord 落库、幂等（`IdempotencyKey`）
- **不支持 Bitbucket**；隔离仅 Namespace

## 流程

```text
POST /webhook/{provider}?namespace=&app_id=
  → Extract → 幂等短路
  → 落库 received
  → MatchPolicy（provider/event/sub/app/branch/tag）
  → Expand template + 合并 params/labels
  → RunPipeline → 回写 pipeline_task_id / dispatched
```

## API

| 方法 | 路径 | 说明 |
|------|------|------|
| GET/POST | `/` | 策略列表 / 创建 |
| GET/PUT/DELETE | `/{id}` | 策略详情 / 更新 / 删除 |
| POST | `/manual` | 手动触发 |
| POST | `/webhook/{provider}` | Webhook（auth=false） |
| GET | `/records` `/records/{id}` | 触发记录 |

## 匹配字段

- `event_provider` / `event_type` / `sub_event_types`
- `app_ids`（本系统 application Id）
- `branch_patterns` / `tag_patterns`（`path.Match` glob）
