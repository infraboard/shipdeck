# 全链路发布（release_program）

编排模块：同一环境、多服务共享 `release_tag` 的 **ReleaseProgram**，各成员对应独立 **ReleaseSession**。

| 文档 | 说明 |
|------|------|
| [RELEASE_PROGRAM.md](../discovery/RELEASE_PROGRAM.md) | 产品模型、分期、API |
| [MIGRATION.md](./MIGRATION.md) | P6 模板库 / P7 breaking 迁移 |
| [DESIGN.md](../discovery/DESIGN.md) | discovery 总设计 §5 |
| [APPLICATION.md](../discovery/APPLICATION.md) | 应用接入 tag 透传 |

## 用户旅程（怎么用）

1. **开链路**：选环境 + 成员（服务/泳道）+ 可选入口服务；系统生成共享 `release_tag`，并为每个成员创建同型 `ReleaseSession`。
2. **按矩阵推进**：在各会话内 deploy / 切流 / 验证；`order > 0` 为**软约束**（详情矩阵可提示阻塞，会话 API 仍可操作）。
3. **入口染色在本页看、在独立页改**：工作台「入口染色」卡展示当前策略、标记（`x-release-tag` = 本次 tag）、入口成员和是否已写入。策略在「染色策略」页选择；还没选时「写入入口」不可用，不会给所有请求盖标。进行中点「写入入口」（`POST .../sync_entry_gateway`）。会话内灰度 Header 白名单是单服务观测，不是这条规则。
4. **办结 / 取消**：`complete`（全员验证即可；入口会话仍进行时自动注入 tag；成员已办结则不再注入，也不再卡住。`force` 跳过未验证）或 `cancel`；成员会话办结时清入口 tag。

详情矩阵提供 `next_hint`（建议下一步）与 `summary.complete_block_reason`（办结阻塞原因）。

## API 前缀

`/api/devops-server/v1/release_program`

### 链路模板（P6）

租户级 CRUD：`/release_program/link_templates`；catalog 的 `link_templates` 来自 DB（首次自动种子 3 条内置模板）。

## Pipeline

Job 插件 [`release_program_open`](../../../plugins/mdeploy/release_program_open/) 对应 `release_program.open`；创建时写 `pipeline_task_id` + `task_id` 可关联任务 output。

## 网关联调

前置：本地 APISIX（`make apisix-up` / `apisix-dev-up.sh`）+ `smoke-apisix-gateway` 注册网关 + devops-server。

```bash
make smoke-apisix-release-program
# 或 ./server/scripts/apisix-release-program-smoke.sh
```

冒烟覆盖：双服务 Program → 入口 promote 建路由 → 办结拦截（未验证 / 未染色）→ `sync_entry_gateway` 写入 `x-release-tag` → complete 清 tag。

## 设计边界（对照行业）

| 已有 | 刻意不做 / 后续 |
|------|----------------|
| Program 壳 + N Session + 共享 tag | 非 Flagger 式自动 promote |
| 入口级网关染色 | 非 Program 级一键全员权重回滚（在各 Session 内操作） |
| 顺序软约束 + next_hint | 硬闸门 / draft→start 可再产品化 |
| Pipeline 挂起打开 Program | 自动观测驱动的跨服务编排 |

更接近 **Spinnaker 编排壳 + Netflix 染色**，而非服务网格自动灰度控制器。

## Breaking（P7）

已移除 `/discovery/dye_groups` 与 API 层 `dye_group_id` 别名，详见 [MIGRATION.md](./MIGRATION.md)。
