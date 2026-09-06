# mdeploy 流水线示例

## 前置

1. 构建并导入 Job：
   - `release_session_open`（`../release_session_open/release_session_open.json`）
   - `release_program_open`（`../release_program_open/release_program_open.json`）
   - `service_deploy_roll`（`../service_deploy_roll/service_deploy_roll.json`）
2. 在目标环境已创建对应 DeployUnit / 泳道。

## `release_blue_green_pipeline.template.json`

三阶段宏观编排（对齐 DESIGN §6.4）：

```text
[可选] pre_deploy     → service_deploy_roll（预发直发）
prod_blue_green_session → release_session_open（人工扩→验→切→缩 → complete）
```

### 导入方式

在「流水线模板」编辑器中按 JSON 结构手工创建，或通过模板 API `POST /pipeline_template` 写入 `tasks` / `params` 字段。

### 运行参数

| 参数 | 说明 |
|------|------|
| `service_id` | 服务 Id |
| `environment_id` | 环境 Id |
| `lane_id` | 蓝绿泳道 |
| `artifact_tag` | 制品标签 |
| `pre_deploy_unit_id` | 非空时执行预发直发步骤 |

`release_session_open` 步骤会自动注入 `${pipeline_task_id}` / `${task_id}`，创建会话后任务详情可跳转发布会话工作台。

## `release_full_link_pipeline.template.json`

全链路发布编排（对齐 [RELEASE_PROGRAM.md](../../../server/mdeploy/discovery/RELEASE_PROGRAM.md) P3）：

```text
full_link_program → release_program_open（人工在各 Session / Program 工作台推进 → Program complete）
```

### 运行参数

| 参数 | 说明 |
|------|------|
| `environment_id` | 环境 Id |
| `session_type` | `canary` / `gray` / `blue_green` |
| `members_json` | 至少 2 个 `{service_id,lane_id,order?,phase?}` |
| `program_name` | 编排名称（可选） |
| `entry_service_id` / `entry_lane_id` | 入口成员（可选） |
| `artifact_tag` | 默认制品 tag |

`release_program_open` 写回 `release_program_id` / `release_tag` 到任务 output。
