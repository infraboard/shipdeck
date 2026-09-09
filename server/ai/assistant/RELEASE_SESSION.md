# 发布会话助手（P1 surface）

设计：[AI_INTEGRATION_DESIGN.md](../../../docs/AI_INTEGRATION_DESIGN.md) §5.2 `release_session`

## 能力

| 项 | 说明 |
|----|------|
| Pack | session 状态/类型/阶段/可执行动作 + 制品 SCM + quality-eval + Deploy/Traffic 摘要 |
| 规则 | `ExplainReleaseSession`：阶段风险解释；**只建议深链，不代执行流量** |
| 前端 | `/ops/release-sessions/:id` Hero「问助手」 |
| Catalog | `release_session` 已启用 |

## 用法

```json
{
  "surface": "release_session",
  "resource_id": "sess-…",
  "preset_prompt": "解释当前阶段与下一步"
}
```

MCP：`get_context_pack` 同上 surface。

## 不做

- 不调用 `ExecuteSessionAction` / 切流量  
- 发布窗口细读（deploy_control）可选后续；本片以会话 Progress + 门禁为主  
