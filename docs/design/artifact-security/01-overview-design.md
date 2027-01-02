# 制品安全（Artifact Security）架构重构：概要设计

日期：2027-01-02。状态：**已实施并通过 P1–P6 分阶段 review**；随后提升为 `server/artifact` 顶层领域模块（见 review.md P7）。

## 1. 结论先行

制品安全是平台一级能力；核心锚点是 artifact digest，覆盖代码 → 构建 → 制品 → 部署 → 运行的全过程。
当前 `server/artifact` 已经同时承载 Artifact、Evidence、SBOM、Findings、Assessment、Quality/Policy 等多个
子域，继续膨胀会变成一个大 Service。建议做**模块化单体的边界重构**，不是重写，也不是立即拆微服务：

- 把 **Artifact Security** 作为 capability；
- 把 Artifact / SBOM / Findings / Assessment / Attestation / Policy 等划为**同级的 bounded context / 一级业务对象**；
- 保持 `/artifact/...` HTTP API、表名、前端路由、既有数据兼容；
- 先做 SBOM 子域作为第一个切分样例，逐个迁移，每个阶段可独立验证/回滚；
- 运行时 Exposure 继续由 mdeploy 拥有，制品安全通过 digest 组 contract/read model，不搬数据所有权。

## 2. 为什么现在需要重构

当前 [server/artifact](/Users/yumaojun/Projects/infraboard/shipdeck/server/artifact)：

- 约 50 个文件，根包约 6.4k 行，impl 约 5.6k 行，api 约 2.2k 行；
- `artifact.Service` 有 47 个方法；
- 一个 service 同时处理制品生命周期、证据上报、SBOM 索引/安全视图、finding snapshot/baseline、人工评估、
  quality profile/eval/waiver、security-impact、IaC、provenance、signature 等；
- `artifact` 根包还依赖 `flow/application`、`flow/task` 等领域，边界已经比较混合；
- 运行态 `artifact_exposure` 在 mdeploy 域，但 API/UI 挂在 `/artifact/...` 下，说明「制品安全」是一个跨域产品入口。

继续把所有安全能力加到 `artifact.Service`/`artifact` 包里，会出现：
- 无法独立演进某类证据/安全模型；
- 子域间 import 关系和事务边界不清；
- API、规则、数据所有权继续混在一起；
- 做 provenance/签名/透明日志/门禁强制时改一处牵动全局。

## 3. 目标能力与非目标

### 目标

1. 建立 Artifact Security 的 context map、术语、所有权和依赖规则；
2. 每个一级子域有独立聚合/模型/接口，可独立测试、演进；
3. 保留现有 API 响应、DB 数据与 UI（先兼容迁移）；
4. 使「从代码到生产的制品安全」可以按子域补全：SBOM、Finding/Assessment、Attestation、Policy/Gate、Exposure。
5. 用第一条真实切片（SBOM）证明拆分不会破坏行为。

### 非目标

- 本轮不改微服务、不引入消息队列作为核心依赖；
- 不改变制品 digest 锚点；不让一个 subdomain 成为新的万能 service；
- 不把代码仓库、CI runner/OIDC、Secretless CI、mdeploy 发布状态机并入 artifact 域；
- 不把运行时 exposure 的存储搬到 artifact（数据所有权仍归 mdeploy）；
- 不要求第一次重构就重命名全部表/包。

## 4. 统一语言（核心）

| 词 | 定义 | 归属 |
|---|---|---|
| Artifact | artifact id + digest + repository/name/tag/lifecycle；唯一制品身份锚点 | Artifact core |
| Evidence | 某一类扫描/测试/证明上报的原始信封和报告文件（多 kind） | Evidence |
| SBOM / Component Inventory | 某 digest 的组件清单；组件主数据 + artifact↔component 关联 + SBOM hash | SBOM |
| Finding | 某制品当前扫描 snapshot 中归一化的 CVE/漏洞/规则命中；含 first-seen、baseline | Findings |
| Assessment | 安全团队对具体 finding 的人工安全评估（warn / not_affected），有审批/过期 | Assessment |
| Attestation | 可验证来源与签名：provenance、signature，未来透明日志 | Attestation |
| Policy / Gate | 基于子域事实形成的质量/发布门禁判定与豁免 | Policy & Gate |
| Exposure | 以 digest 为入口，查部署单元/环境/实例/入口的运行时只读模型 | mdeploy（跨域 read model） |
| Artifact Security View | 面向用户/API 的聚合视图（不拥有持久数据） | Query / Facade |

## 5. 使用场景（验证四个问题）

- **成分可查**：digest → SBOM → 组件 → 哪些 artifact/部署/实例；
- **来源可验/完整性可证**：digest → provenance/signature/透明日志 → attestation 验证状态；
- **凭据可最小化**：制品安全消费 workload identity 的结果，不拥有 OIDC/STS 签发；
- **避免一刀切**：原始 finding 是事实，安全团队 Assessment 是人工输入，Policy Gate 用 effective verdict 决策；
- **告警/漏洞事件**（后续）：外部 signal 仍走跨域 integration，不直接写 SBOM/Attestation 聚合。

## 6. 待确认的推荐决策

1. capability 名称采用 **Artifact Security**（而非把所有东西叫 DevSecOps）；`devsecops` 仍是更宽的产品/方案域。
2. 先抽 **SBOM** 子域：边界最清晰、已有组件/哈希/安全视图数据。
3. 长期保持模块化单体；何时微服务化仅根据部署/团队边界评估。
4. Exposure 不搬，留在 mdeploy，作为只读端口被 Artifact Security API 聚合。
5. 不把旧 `artifact.Service` 一次性拆除；先做 facade/dulegation，再收缩，兼容期为强制要求。

## 7. 成功标准

- 依赖守门测试通过：子域之间无反向 import、无跨域 impl import；
- 现有 API 行为/响应兼容测试全通过（至少现有单测 + smoke）；
- SBOM 主数据/关联/hash 成为一等对象，可独立查询；
- 后续能独立增加 Finding、Assessment、Attestation、Policy 能力，而不改 Artifact core；
- 设计文档与实际包/表所有权一致。
