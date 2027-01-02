# 应用制品（artifact） / Artifact Security

> 顶层领域模块，与 `mdeploy` / `mcenter` / `cmdb` / `flow` 同级。HTTP API 前缀仍为 `/api/devops-server/v1/artifact`，DB 表名不变。
> 顶层模块 `registry.go` 注册 core 与六个子域：`sbom`、`finding`、`assessment`、`evidence`、`policy`、`attestation`；每个领域模块都有 `interface.go`、`api/`、`impl/`。core `artifact/` 保留共享契约、模型与兼容 `artifact.Service`。


## 业务领域设计文档

各业务领域的核心概念、所有权、业务规则、API 与扩展约定写在模块自己的 README：

| 领域 | 设计文档 | 说明 |
|------|----------|------|
| Artifact Core | [artifact/README.md](./artifact/README.md) | 制品主数据、生命周期、留存与共享契约 |
| SBOM | [sbom/README.md](./sbom/README.md) | 组件主数据、artifact-component 关联、SBOM 安全视图 |
| Findings | [finding/README.md](./finding/README.md) | finding snapshot、first-seen、baseline、CVE 反查 |
| Assessment | [assessment/README.md](./assessment/README.md) | 安全团队人工评估标签（warn / not_affected） |
| Evidence | [evidence/README.md](./evidence/README.md) | 证据上报、查询、报告存储、plugin manifest |
| Policy | [policy/README.md](./policy/README.md) | quality profile / env settings / eval / waiver |
| Attestation | [attestation/README.md](./attestation/README.md) | provenance / signature 验证状态只读视图 |

修改业务概念、数据表、规则或 API 前，先更新对应模块的 README（业务设计基线），再更新代码。

> 设计见 [DESIGN.md](./DESIGN.md)

构建完成后登记「某应用服务在某环境下可用」的制品；部署时按环境 +（vm）目标架构选择，并钉 digest。

## API

前缀：`/api/devops-server/v1/artifact`

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/catalog` | 字典（含 evidence_kinds、eval_results、duration_windows） |
| GET | `/analytics` | 空间质量分析（须注册在 `/{id}` 之前） |
| GET/POST | `/` | 列表 / 创建补录（列表可筛 window/eval/missing/criticality/min_critical） |
| POST | `/register` | 幂等登记（开放 API Token） |
| GET/PUT/DELETE | `/{id}` | 详情 / 更新 / 删除 |
| POST | `/{id}/deprecate\|yank\|pin` | 状态 / 钉住 |
| GET/PUT | `/retention` | 环境清理策略 |
| POST | `/gc` | 清理（必带 `environment_id`） |
| POST | `/evidence/{kind}` | **上报证据**（九类：六项核心 + sbom/signature/misc；开放 API Token） |
| GET | `/{id}/evidence` | 证据聚合 |
| GET/POST | `/{id}/quality-eval` | 单制品质量门禁评估 |
| POST | `/quality-eval/batch` | 批量评估（列表/选版徽章，最多 50） |
| GET/PUT | `/quality-profiles` `/quality-profiles/{criticality}` | 按 criticality 的质量档位 |
| GET/PUT | `/quality-env-settings?environment_id=` | 环境 gate_enabled / on_fail |
| GET/PUT | `/space-quality-policy?namespace=` | 空间质量：inherit 沿用系统 / custom 加严 |

表：`mflow_app_artifacts`、`mflow_artifact_retention_policies`、九类证据表（含 sbom/signature/misc）、`mflow_artifact_quality_profiles`、`mflow_artifact_quality_env_settings`、`mflow_space_quality_policies`。

## 产品入口

- 研发 → **应用制品** → 详情 `?tab=evidence`（证据卡片 + 门禁结论）；列表 Hero → **质量分析**（独立页，不进侧栏，见 DESIGN §12.11）  
- 环境详情 → Tab「部署制品」→「质量门禁」/「清理策略」独立页  
- **系统设置 → 质量门禁**（平台四档基线）  
- **项目 → 交付配置** → 质量门禁卡 → `/project/:id/quality-policy/edit`（沿用 / 加严）  
- 服务表单：`criticality`（见 `flow/application`）  
- **CreateServiceDeploy**：有 `artifact_id` 时评估门禁；`on_fail=block` 且未通过 → BadRequest 拒绝  
- 删除制品 / 保留策略物理删除时清理关联证据；`POST /artifact/gc` 额外扫尾 **孤儿证据**（无制品引用的 digest / artifact_id）
- 示范插件：[`sbom`](../../../plugins/artifact_evidence/sbom/)、[`signature`](../../../plugins/artifact_evidence/signature/)（另有六项 Go + image_scan）
- 上报 / 登记：`RequiredAPI(ROLE_USER)`；handler **强制** token 当前 `namespace`；有 `artifact_id` 时校验归属并回填 digest
- 档位 `enabled=false` 或环境 `gate_enabled=false` / `on_fail=off` → 评估结果为 `off`（不阻断）
- 聚合 `Latest`：每 kind **优先最新 succeeded**（不依赖「最近 20 条任意状态」窗口）
- 评估解析：系统 Profile →（可选）空间 custom 覆盖 → 环境 on_fail
## 上报凭证（空间服务账号）

1. 在 mcenter 建低权限用户（建议命名 `artifact-reporter`），开启 API Token  
2. Token 存入空间 Secret（如 `devops_artifact_reporter`，metadata 可带 `server_url`）  
3. 流水线 Job 入参引用 Secret：`api_token` / `server_url`  
4. Job 调 `POST /artifact/evidence/{kind}` 与 `POST /artifact/register`（均开放 ROLE_API）  
5. 禁止把 Token 写进 Git；轮转走 Secret 轮转

示范插件：[`plugins/artifact_evidence`](../../../plugins/artifact_evidence/)
