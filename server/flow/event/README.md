# pipeline_events

流水线 / 资源变更审计事件模块。业务侧写入事件（含字段 Diff），前端通过 HTTP 按 Namespace 隔离查询。

## 职责

| 能力 | 说明 |
|------|------|
| 普通事件 | `event.Record(ctx, spec)` 同步落库 |
| Diff 审计 | `RecordResourceChange` / `RecordResourceDiffs`：一次保存合并为**单条**事件 |
| 查询 | `QueryEvent`：按 namespace / type / resource_kind / label 过滤 |

表名：`devops_pipeline_events`（IOC 名：`pipeline_events`）。

## 数据模型（要点）

- `namespace`：空间隔离（写入时带上，查询默认取当前登录空间）
  - **平台级全局资源**（`environment` / `facility` / `namespace`）审计**统一写入系统空间** `system`（`event.GlobalAuditNamespace()`），不按环境归属业务空间落库
  - 查询带 `environment_id` / `facility_id` / `namespace_id` 或 `resource_kind` 为环境/设施/项目空间时，自动按 `system` 过滤
  - **`space_code`**：空间治理聚合——`(system + namespace_id 的空间/成员) OR (该 code 下 secret/api_key/service_account/构建·发版策略)`；与单独的 `namespace_id` 全局过滤互斥增强，不强制整页 system
- `type` / `resource_kind` / `resource_name`：事件分类与资源定位
- `label`：关联 ID 原文。详情页会拿来筛选的键同时落成同名列（见下）；其余键只留在 JSON
- 独立列（写入时从 `label` 同步，列表按列过滤）：`application_id`、`service_id`、`secret_id`、`token_id`、`job_id`、`agent_id`、`namespace_id`、`environment_id`、`facility_id`、`cron_schedule_id`、`trigger_policy_id`、`deploy_unit_id`
  - `namespace` 仍是空间 code；`namespace_id` 才是项目空间资源 Id
  - 不拆列：`resource_id`（取密审计里的消费方，行数很多但没有详情列表）、`operator`（已有 `source`）、`blueprint_id` / `task_id` / `template_id` / `pipeline_task_id`（没有详情页操作记录，或几乎没有数据）
- Diff 字段：`is_diff`、`diff_field_name`、`before`、`after`、`detail`
- `storage_priority`：`Low(0) / Medium(1) / High(2) / Permanent(3)`；有字段变更时强制 Permanent

Level 复用 `mcube/tools/diff.DiffLevel`（Info / Warn / Error）。

## 写入示例

```go
import (
    "devops/server/flow/event"
    "github.com/infraboard/mcube/v2/tools/diff"
)

// 1) 普通事件
event.Record(ctx, event.NewEventSpec().
    SetNamespace(ns).
    SetType(event.TypeJobCreated).
    SetResourceKind(event.ResourceKindJob).
    SetResourceName(job.Name).
    SetMessage("创建 Job").
    SetLabel(event.LabelJobID, job.Id))

// 2) 资源变更 Diff（推荐）：先 CompareNormalized，再合并为单条事件
base := event.NewEventSpec().
    SetNamespace(ns).
    SetType(event.TypeJobUpdated).
    SetResourceKind(event.ResourceKindJob).
    SetResourceName(after.Name).
    SetMessage("更新 Job").
    SetLabel(event.LabelJobID, after.Id)

event.RecordResourceChange(ctx, base, beforeSpec, afterSpec,
    &diff.Options{OnlyTaggedFields: true},
)

// 3) 已有 []diff.DiffRecord 时
event.RecordResourceDiffs(ctx, base, records)
```

规则简述：

- 无变更：仍记一条普通事件（`is_diff=false`，保留 base 的 StoragePriority）
- 1 项变更：`message` 带字段名，`before`/`after` 为该字段值
- 多项变更：`message` 带项数，`detail` 为 `diff.Summary`，`after` 为 unified diff（`@@ 字段 @@` / `-` / `+`），`before` 为空；`storage_priority=Permanent`

## HTTP API

路由前缀由 gorestful 按模块名生成：

`GET /api/devops_server/v1/pipeline_events`

需登录；权限：`ROLE_USER`。

| Query | 说明 |
|-------|------|
| `page_size` / `page_number` | 分页 |
| `skip_page` | 为 true 时不分页 |
| `namespace` | 默认取 Token 当前空间 |
| `order_by` | `DESC`（默认）/ `ASC`（按 `time`） |
| `type` | 如 `application.updated` |
| `resource_kind` | 如 `application` / `job` |
| `operator` | 操作人（匹配 `source` 或 `label.operator`） |
| `start_time` / `end_time` | 时间范围（RFC3339 / `2006-01-02`） |
| `application_id` / `service_id` / `secret_id` / `token_id` / `job_id` / `agent_id` / `namespace_id` / `environment_id` / `facility_id` / `cron_schedule_id` / `trigger_policy_id` / `deploy_unit_id` | 按独立列过滤（与详情页操作记录一致） |
| `template_id` / `task_id` / `pipeline_task_id` / `blueprint_id` / `resource_id` | 仍按 `label` JSON 过滤 |

响应：

```json
{
  "total": 1,
  "items": [
    {
      "id": "...",
      "namespace": "default",
      "type": "job.updated",
      "resource_kind": "job",
      "message": "更新 Job（变更 名称）",
      "is_diff": true,
      "diff_field_name": "名称",
      "before": "old",
      "after": "new",
      "label": { "job_id": "..." }
    }
  ]
}
```

## 包结构

```
event/
├── api/           # HTTP：列表查询
├── impl/          # AddEventSync / QueryEvent + AutoMigrate
├── model.go       # Event / EventSpec
├── interface.go   # Service / QueryEventRequest
├── enum.go        # StoragePriority / ORDER_BY
├── labels.go      # Label* / ResourceKind* / Type*
├── indexed_label.go # 详情页筛选列
├── recorder.go    # Record
├── diff_recorder.go
└── README.md
```

## 常量速查

见 [`labels.go`](labels.go)：`LabelJobID`、`ResourceKindJob`、`TypeJobUpdated` 等。
