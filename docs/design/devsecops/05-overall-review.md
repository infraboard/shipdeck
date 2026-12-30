# DevSecOps 整体完成度 Review（阶段性 gap review）

> 这不是最终通过结论。当前仍有必须完成 / 必须明确取舍的事项，**不能宣称「全部完成」**。

## 证据范围

- 设计：`01-overview-design.md`、`02-detailed-design.md`、`03-implementation-plan.md`
- 阶段 review：`review.md` 中 P1a–P1e、P2a–P2c、P3a–P3c
- 自动化：最近一次全量 `go test ./...`、`go vet`、前端 `type-check` / `build-only` 均通过
- 尚未执行：真实 MySQL / MinIO / 浏览器 / 发版单的端到端冒烟

## 已落地

| 层 | 已实现 |
|----|--------|
| 第一层 | 质量门禁例外（P1a）、Finding 指纹 / baseline（P1b）、image_scan 扩展（P1c）、首次发现时间（P1e） |
| 质量决策 | 阶段 gate_snapshot 保存完整 quality_eval、profile 更新时间、证据引用（P1d） |
| DAST | high + 已配 DAST 位置 → security 轨必选；预发 high / critical + 已配位置 → required pre security 轨（P2a） |
| IaC | iac_plan evidence 类型与 critical / high 门禁计数（P2b）；无默认规则 |
| 策略入口 | PolicyBundle / expr 规则 / active 版本 / 评估 / 决策日志与查询（P2c）；未接现有门禁 |
| 供应链 | provenance 证据类型和 verified 门禁（P3b）；SBOM 组件索引与反查（P3a） |
| 合规 | 按发版导出 JSON 证据包（P3c） |

## 对照验收标准

| 验收标准 | 状态 |
|----------|------|
| 观察 / 告警模式不阻断，风险可见 | 已有能力，默认 `on_fail=warn` 保持 |
| 增量阻断 + baseline + 例外 owner / 到期 | 已实现；例外独立审批流已补（pending → 另一名空间管理员 approve，禁止自批） |
| 全链路追溯（commit → digest → evidence → provenance → signature → release） | 已有大部分引用；**真实 provenance 签名 / 验签未实现**，只做了结构化证据 + verified 指标 |
| 策略可 Git 评审、可回滚、决策可见策略版本和规则 | 已有策略包版本 / digest / 决策日志；**OPA / Rego / Git 导入和现有门禁接入未实现** |
| 高安全档缺失 provenance / 签名 fail closed | **未实现** |
| AI / 脚本与人类同权限规则 | 沿用现有授权 / 审批 / 审计，未改 |

## 未完成 / 不能声称为完成

1. **OPA / Rego / Kyverno**：仅 `expr` 规则引擎，且没有接质量 / 发布门禁；无 Git 策略导入 / 评审 / 回滚。
2. **OIDC / 短时云凭证**：未实现 OIDC issuer / 云 STS；现有 Runtime Token 手工签发不是 OIDC 工作负载身份。
3. **临时隔离 runner / 出站白名单**：未实现，仍依赖现有 Agent / 集群设施。
4. **IaC 真正扫描与 plan→apply 门禁**：只有 evidence kind 和门禁接线，无 Terraform / OpenTofu 扫描器插件、无 plan JSON 解析、无 pipeline apply 前置约束。
5. **provenance 密码学验签**：没有实际 attestation 生成、签名、验签逻辑；当前只是模型与 verified 字段。
6. ~~**例外审批流**~~：P1f 已补 pending / approve / 禁止自批 / UI 待审批列表。
7. **真实环境验证**：上述新功能的主要验证是单元 / SQLite / handler stub 和全量编译测试，尚未跑 MySQL + MinIO + 浏览器真实链。
8. **UI**：SBOM 组件查询、策略包 / 决策、基线管理多数是 API 级，未做完整页面。

## 结论

当前实现适合作为 **P1 增量门禁 + 供应链可见性** 的试点基础，但**不是四层 DevSecOps 的完整落地**。
在完成上述未完成项之前，不能以「全部完成」或「高安全 / 合规」对外表述。

下一步优先级建议：

1. 选一个策略引擎（OPA / Rego 为主）并接一个真实门禁，明确 monitor / warn / enforce；
2. IaC 扫描器（Terraform / OpenTofu）+ plan→apply 强约束；
3. 明确 OIDC / runner 的外部设施后，再做工作负载身份与隔离；
4. 补真实环境冒烟与页面入口。

## 2026-12-31 真实 MySQL 冒烟更新

- 已实际启动 server 验证 MySQL AutoMigrate：发现并修复 `mflow_artifact_sbom_components.purl` 索引超 3072 bytes（改为前缀 512）。
- 发现并修复 raw SQL 使用 MySQL 保留字 `schema` 的问题（相关查询加反引号）。
- 已验证登录、plugin manifest 注册 / 查询、plugin evidence 的 metric 白名单 / 类型拒绝路径。
- 仍未验证：MinIO 上传、浏览器 UI、真实 Job 容器端到端；MySQL 之外的其余真实环境缺口仍在，整体 review 仍不通过。
- 2026-12-31 补 P1f：质量门禁例外改为 pending → 另一名空间管理员 approve，禁止自批；MySQL 重启迁移通过，waiver list active_only 接口 200。
