# service_deploy（部署动作）

部署动作与审计记录：策略抽象 + 绑定 Flow Pipeline。

- 策略：`rolling` / `sequential` / `blue_green` / `canary` / …
- 默认需人工门禁：蓝绿切流、金丝雀逐步放量、顺序批次暂停
- Advance：`continue_batch` / `switch_traffic` / `promote_canary` / `resume`
- Sync：从 PipelineTask 回写终态

**设计正文**：[DESIGN.md](../DESIGN.md) **§4 部署动作**
