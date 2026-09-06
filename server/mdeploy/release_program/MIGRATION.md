# ReleaseProgram 迁移说明（P6 / P7）

## P6：链路模板租户库（2026-08）

内置 catalog 3 条模板已改为 **租户（namespace）级 DB 模板库**：

| 旧 | 新 |
|---|---|
| `GET /release_program/catalog` 内嵌 `link_templates` | catalog 仍返回 `link_templates`，但数据来自 `mdeploy_release_program_link_templates` |
| 无法增删改 | `CRUD /release_program/link_templates` |

**首次进入 namespace** 会自动种子 3 条内置模板（短键 `parallel-canary` / `staged-3tier` / `blue-green-dual`），
主键为 **`{namespace}:{seedKey}`**（例如 `demo:parallel-canary`），避免多空间共用同一 PRIMARY 导致 Error 1062。
之后可在全链路发布页 **「管理模板」** 中编辑或删除。

### API

| 方法 | 路径 |
|------|------|
| GET | `/release_program/link_templates` |
| POST | `/release_program/link_templates` |
| GET | `/release_program/link_templates/{id}` |
| PUT | `/release_program/link_templates/{id}` |
| DELETE | `/release_program/link_templates/{id}` |

---

## P7：移除 deprecated 别名（Breaking Change）

**迁移窗口**：P1–P5 起已标记 deprecated；自 P7 起正式移除。

### 已移除

| 项 | 替代 |
|---|---|
| `POST /discovery/dye_groups` | `POST /release_program` |
| `GET /discovery/dye_groups/{id}` | `GET /release_program/{id}` |
| Session `progress.dye_group_id`（API 响应） | `progress.release_program_id` |
| 创建 Session 请求体 `dye_group_id` | `release_program_id` |
| 前端 `/dye-groups/*` 重定向 | `/release-programs/*` |

### 存量数据

- 数据库 `progress` JSON 若仍含 `dye_group_id`，读时自动映射为 `release_program_id` 返回；**不再写回** `dye_group_id`。
- Pipeline / 插件请使用 output/label 字段 `release_program_id`。

### 客户端升级清单

1. 将 `dye_groups` API 调用改为 `release_program`。
2. 将 `dye_group_id` 字段改为 `release_program_id`。
3. 删除对 `/dye-groups/` 前端路由的依赖。
