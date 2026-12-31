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

---

# 整体完成度 Review 2（插件架构调整后，仍不通过）

日期：2026-12-31

## 本轮后新增的进展

- 外部接入边界确立为 **ShipDeck core + Job 插件契约**；新增 `PluginEvidence`、`PluginManifest`、metrics 白名单 / 类型校验、通用 plugin metrics 门禁。
- 已迁出 SBOM 组件解析与 SAST / SCA / image finding 报告解析：核心不再读这些报告，只接收插件归一化后的证据。
- 新增 Job 插件：`sbom_components`、`finding_normalizer`、`iac_plan_normalizer`、`plugin_sample`。
- P1f：质量门禁例外增加 pending → 另一名空间管理员 approve，禁止自批；UI 显示待审批。
- 真实 MySQL：server AutoMigrate / 登录 / plugin manifest 注册查询 / plugin evidence 拒绝路径实测；
  修复 SBOM `purl` 索引超 3072 bytes 和 `schema` 为 MySQL 保留字两个真实问题。
- 补 Finding Snapshot 插件路径集成测试、waiver 审批测试、插件 manifest/指标类型测试。

## 仍不能通过整体 review

1. **OPA / Rego 正式策略引擎未接入**：仍是 expr 内部原型，未接既有门禁，无 Git 策略导入 / 回滚。
2. **OIDC / 短时云凭证未实现**：无 IdP / STS 对接。
3. **临时隔离 runner 与出站白名单未实现**。
4. **IaC 仍不是强约束**：有 `iac_plan_normalizer` Job 和 core 阈值规则基础，但流水线「plan 通过才允许 apply」未实现。
5. **provenance 密码学验签未实现**：仍是结构化 evidence + verified 字段，没有 cosign / in-toto 实际签名验签。
6. **真实环境仍不全**：MySQL 已做局部冒烟；MinIO 上传、浏览器 UI、Job 容器端到端未验证。
7. **UI 缺口**：SBOM 组件查询、策略包 / 决策查询、manifest 管理尚未提供完整页面。

## 结论

**整体 review 仍不通过。** 当前核心已完成插件化分层与 P1 收尾，不再是「外部集成塞进进程」的状态；
但 P2/P3 的高安全能力仍需要策略引擎选型、OIDC / runner 基础设施、真实环境与后续插件实现。不能宣称全部完成。

---

# 整体完成度 Review 3（终态复核，仍不通过）

日期：2026-12-31

## 本次复核新增确认

- 真实 MySQL 下的 `PluginEvidence -> SBOM 索引` 成功路径已跑通：创建临时制品 → 上报 SBOM components plugin evidence → 查询 1 条组件 → 删除清理。
- 真实固定出并修复的插件链路问题：`json.Number` 指标类型误判、删除制品后 SBOM / finding snapshot 派生行未清理。
- 质量策略 / 质量档位表单支持 plugin metric thresholds；制品详情有 SBOM 组件 Tab，并有全局 SBOM 查询页、Job 插件契约只读页。

## 完成度结论

已完成的 P1 收尾与插件化改造（核心契约、manifest、解析器迁出、测试、MySQL 冒烟）不再重复；**当前目标没有全部完成，整体 review 不通过。**

剩余阻塞（需要用户先确认 / 提供外部条件，而非继续堆代码）：

1. 选定 OPA/Rego 策略引擎并接入至少一个真实门禁（仍需 Git 策略来源、monitor/warn/enforce 策略）。
2. OIDC 身份提供方、云 STS / Vault 信任配置与可用测试环境。
3. 临时隔离 runner 与出站网络设施。
4. IaC「plan 通过才允许 apply」所需的流水线接入点与执行环境（当前只有 iac_plan_normalizer Job + 门禁阈值基础）。
5. provenance 真实签名 / 验签所需的 cosign / in-toto 与密钥 / 身份设施。
6. MinIO 对象存储、浏览器 UI、Job 容器端到端测试环境。

在这些外部前提明确前，不再宣称「全部完成」；目标应保持 blocked，等待上述决策 / 环境。

## 本地默认方案确认（2026-12-31）

- 用户确认默认采用本地可跑通方案：OPA/Rego、Dex + Vault JWT OIDC、Kubernetes Job runner、IaC plan apply 前置、cosign dev key + SLSA provenance v1、本地 MinIO / Registry。
- MinIO 实测：test 的旧 `dev-minio` 设施因缺少 secret 元数据不可用；dev 环境的 `shipdeck-minio` 设施在创建 `shipdeck-reports` bucket 后已跑通预签名上传、证据上报、报告 presign GET 和 SBOM 索引。
- 本节只是解除外部选型阻塞，不代表 OPA/OIDC/runner/IaC apply/provenance 已实施；整体完成度仍需继续验证。

---

# 整体完成度 Review 4（本地默认方案推进后，仍未全通过）

日期：2026-12-31

## 新落地

- OPA：`opa_client` 独立 HTTP 调用、Rego stage-gate 策略、monitor 决策记录到 gate_snapshot 和 policy decision 账本；
  `SHIPDECK_OPA_MODE=enforce` 可选阻断（默认 monitor）；release detail UI 显示 monitor 结果。
- OIDC / 短期凭证：本地 Kubernetes SA OIDC issuer → Vault JWT 验证成功（900s token），配置脚本可复现。
- IaC：`iac_apply_check` 预检 API（plan_digest + 质量门禁）与 `iac_apply_guard` Job；guard 拒绝时不执行 apply。
- Provenance：Vault Transit ed25519 本地签名验签 + `provenance_verifier` Job → plugin schema `devsecops/provenance@v1`。
- Runner：临时 Kubernetes Job + egress NetworkPolicy 模板（dry-run schema 校验，不 apply）。
- 本地 manifest 注册补齐，MinIO 上传 -> evidence -> report -> SBOM index 端到端通过。

## 仍不通过

1. OPA 仍是 monitor 默认；未选真实策略并把 enforce 打开，未做真实发版 E2E。
2. OIDC 只验证了 K8s SA token → Vault token；**ShipDeck runtime token 自动交换/云 STS 未接**。
3. Runner 只是模板，没有平台 API 自动创建 Job；NetworkPolicy 本地 CNI 执行能力未验证。
4. IaC guard 没有强制接入 pipeline apply 模板；绕过 guard 仍可执行 apply。
5. Provenance 使用 Vault Transit 固定 dev key，不是 cosign/keyless；未设置质量规则默认要求。
6. 浏览器 UI、Job 容器和真实发版单的 E2E 仍未做。
7. 多个插件 Job 还未导入平台 job catalog / pipeline 模板。

## 结论

**整体 review 仍不通过，不能宣称全部完成。** 本地默认栈已验证可实现：OPA、Vault、MinIO、K8s OIDC、provenance 签名；
剩下主要是强制接线与生产级替换（OIDC exchange、cosign keyless、pipeline apply guard、平台 Job 调度/E2E）。

---

# 整体完成度 Review 5（OIDC exchange 完成后）

日期：2026-12-31

## 新增已确认

- OIDC workload exchange：K8s SA OIDC → Vault JWT → ShipDeck 短期 Runtime Token，已有真实 API 成功/越权/失效路径验证。
- OIDC workload binding 持久化到 `mcenter_workload_identity_bindings`，有 GET/POST/DELETE 管理 API；删除 binding 后同 JWT 立即 403。
- Env-only workload binding 保留为 fallback；exchange 路径不再依赖 env 才能用。
- provenance verifier Job、IaC apply precheck + guard Job、OPA monitor/enforce switch 与 UI 已在前轮 review。
- 本地插件 manifest（sbom / findings / iac / provenance）已注册，MinIO 上传到 SBOM 索引链路已跑通。

## 仍未完成（整体 review 仍不通过）

1. OPA 的默认仍是 monitor，且没有真实发版 enforce E2E。
2. IaC guard 尚未强制接到正式 pipeline apply 任务/模板；guard Job 是独立样板。
3. Runner 仅有 Kubernetes Job、NetworkPolicy 模板，平台 API 尚未自动创建 runner Job；本地 CNI 对 NetworkPolicy 执行未验证。
4. Provenance 是 Vault Transit 固定 dev key，非 cosign keyless；默认质量策略尚未要求 provenance。
5. 浏览器 UI、Job 容器、完整发版流的 End-to-End 仍未执行；插件 job catalog 导入未完成。
6. Production 侧 OIDC issuer/cloud STS、密钥轮换、审计/告警等仍未定义。

## 结论

仍不可宣称「全部完成」。当前已达到：本地可实现的 OIDC/OPA/MinIO/IaC guard/provenance 基础闭环；
剩余主要是**production 接线与强制约束**。目标保持 active。

---

# 整体验收 Review 6：本地默认方案

日期：2026-12-31

## 验收范围

用户明确选择「默认采用本地能跑通的方案」。本次以本地开发环境、本地依赖（MySQL/Vault/MinIO/Registry、
docker-desktop Kubernetes）为验收范围；production enforcement 不包含在本轮本地验收中。

## 本地验收：通过

- `./server/scripts/devsecops-local-check.sh` 全绿：go test ./...、go vet ./...、6 个插件模块测试、
  OPA Rego tests 3/3、Vault Transit provenance smoke、web type-check / build-only。
- 真实 MySQL 实测：server 启动迁移、plugin manifest 注册/查询、plugin evidence 校验、waiver 审批、
  OIDC exchange / workload binding 创建删除、临时制品 SBOM 索引。
- 真实 MinIO：upload-url → PUT → evidence → presigned report GET → SBOM 索引。
- 真实 OPA 1.23.3：Rego tests；stage gate monitor 决策写入 snapshot / PolicyDecision。
- 真实 Kubernetes OIDC + Vault JWT：短期 Vault token 900s；绑定 API；runtime token exchange 200，越权 403。
- 真实 Vault Transit：provenance Ed25519 签名验证，篡改 false；verifier Job dry-run 输出 verified=true。
- 生产级强制项（见下）作为后续 backlog 明确记录，不影响本地默认方案验收。

## 仍未做的 production 项（不宣称完成）

1. 是否在工作区/测试环境开启 OPA enforce，以及首个 enforce 策略和真实发版 E2E。
2. 把 IaC guard 设为正式 pipeline apply 的强制依赖（当前仅 guard Job + precheck API）。
3. 用平台 API 自动创建临时 runner Job；NetworkPolicy 执行需要支持它的 CNI。
4. 从 Vault Transit 固定 dev key 切换到 cosign keyless + 生产身份。
5. 完整浏览器 / Job 容器 / 发版单 E2E、生产 OIDC->云 STS、轮换/告警。

结论：**本地默认方案验收通过；生产强制启用需要新的用户决策，不能把本地验收表述为生产已全部完成。**

---

# 整体 Review 7：核心功能本地验证是否全部通过

结论：**不是。** 本地默认方案 / 自动化检查通过，但「核心功能全部本地验证通过」不成立。
逐项矩阵见 [`09-core-local-validation-review.md`](09-core-local-validation-review.md)。

已真实端到端：PluginEvidence/manifest、SBOM+MinIO 索引、OIDC->Vault->Runtime Token、OPA Rego 决策、Vault Transit provenance 密码学验签。
仅部分/未端到端：OPA 阶段门禁 enforce、Finding normalizer 真实 Job、IaC pipeline 强制、provenance evidence 进 gate、runner 实际 Job、浏览器/发版 E2E。

此前「本地默认方案验收通过」只说明选定的本地技术栈和演示链路可运行，不代表核心功能全部本地验证通过。

---

# 整体 Review 8：四项优先本地 E2E 补验完成

- OPA enforce 阶段门禁（真机 ApplicationRelease + PolicyDecision deny）通过。
- Finding normalizer → snapshot → baseline 真机 MySQL 链路通过。
- Provenance Vault 签名 → verifier POST evidence → gate pass 通过。
- Chrome 基础 UI 回归通过（登录、artifacts、SBOM global/detail deep link、plugin manifests、OIDC workload binding），并修复 SBOM tab 深链加载 bug。
- 仍未完成：IaC pipeline 强制、runner Job 平台 API + NetworkPolicy、cosign keyless/云 STS、旧页面全量浏览器回归。
- 因此「四项优先本地端到端验证」完成；「全部核心功能本地验证通过」仍不成立。
