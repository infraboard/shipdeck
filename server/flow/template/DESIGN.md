# 流水线模板 UI / DAG 编排设计

> 后端仍是 `pipeline_template`（见 [README.md](./README.md)）。  
> 产品面：从**插件市场**挑选步骤，用 [Vue Flow](https://vue-flow.nodejs.cn/) 拖拽连线编排 DAG。

## 1. 产品形态

```text
列表（流水线模板）
  → 新建 / 编排
    → 三栏编辑器
         左：已发布插件货架（分类 + 搜索，点击/拖入）
         中：Vue Flow 画布（自定义插件节点 + 连线 = DependsTasks）
         右：步骤配置（env_name、入参、when、忽略错误）
```

对齐行业常见「插件货架 + 画布编排」心智（类似 CI 可视化编排），而非纯 JSON 编辑。

## 2. 数据映射

| 画布 | 模板字段 |
|------|----------|
| 节点 id / `node_name` | `TaskSpec.NodeName` |
| 节点引用插件 | `TaskSpec.RefJobName` |
| 入边来源 | `TaskSpec.DependsTasks` |
| Agent 环境 | `TaskSpec.AgentLable.env_name` |
| 入参覆盖 | `TaskSpec.InputParams` |
| 布局坐标 | `TaskSpec.Extras.ui_x` / `ui_y` |
| 分类展示 | `TaskSpec.Label.category` 等（仅 UI） |

展开运行仍走既有 `ExpandToRunPipelineRequest`（`RefJobName` → Job）。

## 3. 前端文件

| 路径 | 说明 |
|------|------|
| `web/.../PipelineManage.vue` | 模板列表 |
| `web/.../PipelineTemplateEditorPage.vue` | DAG 编辑器页 |
| `web/.../pipeline/PluginPickerPanel.vue` | 左侧货架 |
| `web/.../pipeline/PluginFlowNode.vue` | 自定义节点 |
| `web/.../pipeline/NodeConfigPanel.vue` | 右侧配置 |
| `web/src/utils/pipelineTemplate.js` | tasks ↔ flow |

依赖：`@vue-flow/core` / `background` / `controls` / `minimap`。

## 4. 校验（保存前）

- 模板 `name` 必填
- 至少一个步骤
- 每步有 `ref_job_name`
- 每步有 `agent_lable.env_name`（与后端 Validate 对齐）

## 5. 非本轮（原）

- ~~运行态可视化（PipelineTask 回放）~~ → 见 **[流水线运行产品方案](../pipeline/PRODUCT_DESIGN.md)**（Phase 4）
- 模板版本历史
- 蓝图场景字段完整 UI

## 6. 关联文档

- [流水线运行（PipelineTask）产品设计方案](../pipeline/PRODUCT_DESIGN.md) — 手动运行、运行记录、模板市场、trigger_source、分阶段实施
