# job 模块

Job 定义（流水线可复用的任务模板）。产品面称 **插件市场**，设计见 [DESIGN.md](./DESIGN.md)。

路径前缀：`/api/devops-server/v1/job`

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/` | 列表（本空间 + 公开 Job）；支持 `category` / `subcategory` / `purpose` 等 |
| GET | `/catalog` | Runner 参数目录（代码静态定义） |
| GET | `/enum-catalog` | 状态 / 适用场景 / **能力分类树** 等字典 |
| GET | `/subcategories` | 本空间某一级下已出现的二级分类（`?category=` 必填） |
| GET | `/{id}` | 详情（支持 id 或 name） |
| POST | `/` | 创建（默认 `draft`；须有合法 `category`） |
| PUT | `/{id}` | 更新定义（**仅草案**） |
| POST | `/{id}/status` | 变更生命周期状态 |
| DELETE | `/` | 删除（**仅草案或已废弃**；body: `{"id_or_name":"..."}`） |

> 前端支持 Job JSON 导入/导出：列表页导入会预填创建表单；导出不含 id/状态等运行时字段。示例见 `server/plugins/debug_task/debug_task.json`。

## 分类字段

| 字段 | 必填 | 说明 |
|------|------|------|
| `category` | 是 | 一级能力分类（平台固定枚举） |
| `subcategory` | 否 | 二级细分：catalog 预置或自定义 |
| `purpose` | 否（默认 general） | 适用场景，与分类正交 |

空 `category` 在 Normalize / 启动回填时变为 `utility`。

## 生命周期（三态）

```text
draft ──发布──► published ──废弃──► deprecated
  ▲                 │                    │
  └── 撤回编辑 ◄────┘                    │
                    ◄──── 恢复发布 ───────┘
```

| 状态 | 编辑定义 | 流水线引用 | 删除 |
|------|----------|------------|------|
| `draft` | ✅ | ❌ | ✅ |
| `published` | ❌（先撤回） | ✅ | ❌ |
| `deprecated` | ❌ | ❌ | ✅ |

`POST /{id}/status` body：

```json
{
  "status": "published",
  "version": "v1.0.0",
  "change_describe": "首次发布"
}
```

进入 `published` 时 `version` 必填；会写入 `change_at` / `change_by` / `change_describe`。

## 公开（`is_public`）

与生命周期正交：

- `is_public=false`：仅本空间可见
- `is_public=true`：所有空间可见；仅归属空间可改删与变更状态

## 物化约束

`BuildTaskFromJob` 默认要求 Job 为 `published`；已废弃不可用。调试场景可设 `AllowDraft=true`。
