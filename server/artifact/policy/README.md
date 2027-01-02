# Policy / Gate 业务领域

> 上级：[Artifact Security](../README.md) · 接口：[interface.go](./interface.go) · HTTP：[api/](./api/) · 实现：[impl/](./impl/)
>
> 本文件是 Policy 子域的业务设计基线。新增门禁档位、评估规则、环境策略或 waiver 语义前先更新这里。

## 业务定位

Policy 决定「当前 artifact 的证据是否满足质量门禁」。它把系统质量档位、空间覆盖策略、环境开关、finding baseline 和有限期 waiver 组合成最终评估结果，供发布/选版/就绪检查读取。它不拥有 evidence、finding 或 SBOM 事实；只拥有策略对象和评估结果的计算逻辑。

## 核心概念

- `ArtifactQualityProfile`（`mflow_artifact_quality_profiles`）：按 `criticality`（critical/high/medium/low）定义的全局系统质量档位，含启用状态与 `QualityRule` 列表。规则可按 evidence kind、阈值、plugin_name+schema/metric threshold 定义。
- `ArtifactQualityEnvSettings`（`mflow_artifact_quality_env_settings`）：按 environment 配置 `gate_enabled` 与 `on_fail`（`off|warn|block`）。只控制是否/如何阻断，不定义六项阈值。
- `SpaceQualityPolicy`（`mflow_space_quality_policies`）：按 namespace 的策略覆盖。`inherit` 沿用系统档位；`custom` 可覆盖档位，默认只允许加严，`allow_relax=true` 才能放宽。
- `ArtifactQualityWaiver`（`mflow_artifact_quality_waivers`）：对某质量门禁失败项的**有时限豁免**。作用域 namespace × service × environment × kind，可选 artifact_id；不修改证据、不改变阈值，也不能代替发布审批。
  - owner/reason/expires_at 必填，最长 90 天；创建 pending；另一名有权限的人审批；可撤销；读取时算 active/expired/revoked。
- `ArtifactFindingBaseline`（由 Findings 拥有）：被接受的存量 finding 不算新增；Policy 评估会调用 `ApplyFindingBaselines` 计算 effective counts。
- `ArtifactQualityEval`：一次质量评估结果，包含 `result`（pass/warn/fail/off）、`blocked`、profile/环境/criticality、kind results、reasons、baselines、waived_count 等。

## 评估语义

1. 读取 artifact、环境设置、criticality 对应系统档位；若空间有策略则按 `SpaceQualityPolicy` 解析最终档位。
2. 读取最新 evidence bundle；应用 finding baseline 的存量接受计数，展开 plugin schema 最新成功证据。
3. 按 profile 规则评估 `EvaluateAgainstProfile`；失败项可被 active waiver 免除阻断，但仍保留告警语义。
4. 门禁关闭或 on_fail=off → `off`；profile 全通过 → `pass`；全部失败项有豁免 → `warn`；存在未豁免失败时依 `on_fail` 得出 `fail` 或 `warn`。
5. 评估结论是读取时计算，不缓存到证据；请求级只读缓存只缓存 profile / env settings / space policy，不缓存结论。
6. 原始 finding/verdict 永远保留；Policy 不写 Assessment 的 disposition，也不把 waiver 写成 disposition。

## 数据所有权与 API

自有表：`mflow_artifact_quality_profiles`、`mflow_artifact_quality_env_settings`、`mflow_space_quality_policies`、`mflow_artifact_quality_waivers`。

API（均在 `/artifact` 前缀下）：

- 档位：`GET /quality-profiles`、`GET|PUT /quality-profiles/{criticality}`
- 环境：`GET|PUT /quality-env-settings`
- 空间策略：`GET|PUT /space-quality-policy`
- 评估：`GET|POST /{id}/quality-eval`、`POST /quality-eval/batch`
- 豁免：`GET|POST /quality-waivers`、`POST /quality-waivers/{id}/approve|revoke`

## 依赖与协作

- `ArtifactReader` 端口读 artifact 与 evidence bundle；`finding.Service` 提供 baseline 应用；SBOM/assessment 的 effective verdict 是并列安全事实，暂不参与当前质量评估结论。
- 依赖 core artifact 共享类型、application 关键级、environment、mcenter namespace（空间策略）、flow event（审计）的公开接口。
- `EnsureQualityProfiles` 在服务初始化时幂等 seed / 回填四档系统档位；quality read cache 只在单请求内 memo 化只读档位/策略，不缓存评估结论。

## 扩展指引

- 新规则先定义：它属于 system profile、space policy 覆盖、env 门禁还是 waiver？不要把四者混在同一个新字段。
- 修改默认阈值/阻断语义必须更新测试与 README，并保持旧 API 字段兼容。
- 评估链只读原始事实与公开 Service；禁止直接写 evidence/finding/disposition 表。
