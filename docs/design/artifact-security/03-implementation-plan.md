# 实施计划（待设计确认后执行）

原则：小步、可回滚、每阶段一个 review + `go test ./...`/`go vet ./...`；不改 HTTP 路径/响应字段。

## P0 设计冻结与依赖守门（待做）

- 交付：本目录 01/02/03，自评审通过；用户 review 后进入 P1。
- 建立 import 依赖守门测试 / 目录规则（未迁移前先记录现有依赖）。
- 不动表、不动 API。
- 回退：仅文档；无代码变更。

## P1 抽 SBOM 子域（首个切片）

- 将 SBOM 领域类型/接口/impl 收拢为子域服务：`QueryComponents`、`QueryArtifactSBOMSecurity`、
  component index；Evidence→SBOM 索引由应用层调用，不反向依赖 Finding/Assessment/Policy。
- `artifact.Service` 保留旧方法为 facade/delegate；API 路径不变，手写测试继续过。
- 依赖守门断言：sbom 不 import finding/assessment/policy/quality impl；无循环。
- 验证：`go test ./server/artifact/...`、`go test ./...`、`go vet ./...`；真实 API 查 SBOM security 同前。
- 回退：恢复旧 facade/file split，同表未变。

## P2 SBOM 规范化 / 多对多（独立可回滚）

- 新表 component master + links；backfill 旧 `mflow_artifact_sbom_components`；按 canonical purl identity 去重；
  同一 artifact 去重；`replaceSBOMComponents` 改写。
- 保留旧表为 read compatibility；API 响应 `SBOMComponentHit`/security view 字段保持。
- 测试：datavase-fixture SQLite 多 artifact link、purl 区分、重复输入、hash identity、旧数据兼容；真实 MySQL smoke。
- 回退：切回旧表读取/旧写路径；新表保留待修。

## P3 抽 Assessment 子域

- `sbom_disposition.go` → `artifact/assessment` 子域；其 approval/expiry/owner 生命周期离开根 Service。
- 读模型在 query 中挂 disposition/effective verdict；API 不变；不改 finding 事实。
- 验证：现有 `TestSBOMDispositionLifecycleAndEffectiveVerdict` + API smoke（create/approve/revoke）。

## P4 抽 Findings 子域

- finding snapshot / baseline / first_seen / security-lookup 独立；artifact core 不再承载 CVE 语义。
- 测试 finding SQLite 与 security-impact API；`CVE → digest → exposure` 链路不变。

## P5 Attestation / Evidence / Policy 子域

- 先把 attestation（provenance/signature，后续透明日志）从 generic evidence 中独立；
  再抽 Policy/Gate（quality profile/eval/waiver）。
- 只迁移所有权与接口，不改变默认阈值/门禁策略；真实 E2E 不变。
- 验证：既有 quality/eval/waiver/attestation tests、go test all。

## P6 收缩 facade + 整体评审

- 所有外部调用走子域 service；旧 `artifact.Service` 逐步删减/删除。
- 依赖守门全通过；文档、README、context map 与 code 对齐。
- `go test ./...`、`go vet ./...`、web type-check/build；真实 API smoke。
- 最终 review 对照：API/表兼容、循环依赖、隐藏所有权、文档同步。

## 进度

- P0 设计冻结：设计文档已提交（`34887fd`），Review 记录中。
- P1 SBOM 子域抽取：**完成**（见 review.md P1）。旧 `artifact.Service` SBOM 方法暂为 facade wrapper。
- P2 SBOM 规范化：**完成**（见 review.md P2）。
- P3 Assessment 子域：**完成**（见 review.md P3）。
- P4 Findings：**完成**（P4a 查询 + P4b snapshot/baseline/first_seen/apply）。
- P5 Evidence/Attestation/Policy：**完成**（P5a-c Policy、P5d Evidence、P5e Attestation read subdomain；Attestation 全量类型迁移归 P6 整理）。
- P6 整体 review + 架构守门：**完成**。旧 Service facade 保留兼容（不删）；技术债见 review.md P6。

- P7 后续：artifact 提升为 `server/artifact` 顶层领域模块（与 mdeploy 同级）；见 review.md P7。

- P8 完成：各子域按 mcube 组件规范补齐 interface.go / api / impl；IoC 组件名 artifact_<domain>。

- P9 文档：各领域 README 业务设计基线已补齐，顶层 README 增加领域文档索引。

- P10 注释 review：六个子域新增导出声明的中文 Go doc 补齐，并新增 AST 守门测试。
