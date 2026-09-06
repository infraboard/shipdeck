# Blueprint 详细设计归档

> **权威入口**：[`../README.md`](../README.md)
>
> 本目录文档为 Phase 2/3 能力设计归档。统一约定：
>
> - 隔离维度：**仅 `Namespace`**
> - 表前缀：`devops_pipeline_*` / `devops_blueprint_*`
> - API 前缀：`/v1/blueprints`
> - Stage 角色：`NamespaceRoles` / `OwnerCandidateRoles`（见 stage-owner）
> - Plan 身份：本包 `stage.go` / `plan_key.go`；MVP 同步 `ExpandScenarioPlans`

| 文档 | 对应能力 | 实现阶段 |
|------|----------|----------|
| [stage-completion-admission-design.md](./stage-completion-admission-design.md) | 确认完成、准入、关单 outcome | Phase 2 |
| [stage-rollback-design.md](./stage-rollback-design.md) | 阶段打回、generation、双态 | Phase 3 |
| [stage-owner-auth-design.md](./stage-owner-auth-design.md) | Stage 负责人鉴权、plan-key 不变性 | Phase 2–3 |

**以代码类型与主 README 为准。**
