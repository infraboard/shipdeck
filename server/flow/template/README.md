# 流水线模板（pipeline_template）

定义可复用的流水线 DAG（`Tasks`）与运行参数声明，供 `RunPipeline`、Trigger、Crontab 展开后异步编排执行。

产品化 DAG 编排 UI 见 [DESIGN.md](./DESIGN.md)（Vue Flow + 插件市场）。

## 隔离

- 主字段：`Namespace`（API 默认 Token 当前空间）
- 无跨空间共享；查询/写入均按 Namespace 过滤

## 展开

[`ExpandToRunPipelineRequest`](./expand.go)：

1. 深拷贝模板步骤，再按 `RefJobName` 调用 `job.BuildTaskFromJob` 物化
2. `NodeName`=模板步骤名（DAG）；`Name`=`runner_type`（Agent）
3. 合并 Params / Labels；步骤须能解析出 `agent_lable.env_name`
4. 写入 `TemplateId` / `Strict` / `Namespace`

`pipeline.RunPipeline` 在仅传 `TemplateId`、无内联 Tasks 时会自动 Expand。

## API

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/catalog-options` | 技术栈目录 |
| GET/POST | `/` | 列表 / 创建 |
| GET/PUT/DELETE | `/{id}` | 详情 / 更新 / 删除 |

## 与 Trigger / Crontab / Blueprint

- Trigger Policy 关联 `pipeline_template_id`，匹配后 Expand → `RunPipeline`
- Crontab `target_type=pipeline_template` 同样 Expand 后运行
- Blueprint：模板须在 `blueprint_scenarios` 声明支持场景（如 `multi_app`）；创建蓝图 dry-run 校验；计划执行仍走同一 Expand 路径
