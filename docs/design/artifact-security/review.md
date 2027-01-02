# Review

## 阶段 Review：概要设计（01）

- 目标：把制品安全视为一级 capability，以 digest 为锚点覆盖代码→生产；不是给 `artifact.Service` 继续加方法。
- 边界：Artifact Security 不拥有 CI/OIDC/部署状态机；Exposure 归 mdeploy。
- 判断：当前 artifact 子域明显过宽（47 服务方法、多套聚合/生命周期），需要模块化单体边界重构。
- 结论：概要设计通过，进入详细设计。

## 阶段 Review：详细设计（02）

- 子域清单：Artifact core / Evidence / SBOM / Findings / Assessment / Attestation / Policy & Gate / Exposure。
- 硬约束：子域单向依赖、跨域走接口、不 import 他域 impl、API facade 不改路径、Exposure 留在 mdeploy。
- 数据：SBOM component master+link 的规范化列为独立阶段；不把组件 name+version 当全局唯一身份（需 purl/type 等）。
- 推荐默认：先抽 SBOM，再 Assessment/Findings，最后 Attestation/Policy；不拆微服务。
- 结论：详细设计通过，进入实施计划。**当前尚未改任何实现代码，等用户确认设计后开始 P0/P1。**

## P1 实施 Review：SBOM 子域抽取

- 新增 `server/flow/artifact/sbom` 子域包（`Service` + 无状态 `ServiceImpl` + `NewService()`）：
  - `IndexArtifactSBOM`
  - `QuerySBOMComponents`
  - `QueryArtifactSBOMSecurity`
- 原 `artifact/impl` 的 SBOM 实现移入子域；`artifact/impl/sbom_facade.go` 为旧 `artifact.Service` 保留同名 facade wrapper，
  API 路径/响应/旧调用方暂不变（兼容过渡）。
- `IndexArtifactSBOM` 不再调用 `ArtifactServiceImpl.DescribeArtifact`，直接按 namespace+id 读 artifact 并返回原有 NotFound/BadRequest。
- 依赖方向：`artifact/sbom` → `artifact` value types + datasource；**不 import** `artifact/impl`、`artifact/api`、`mdeploy`、`flow/event`。
  新增 `TestSubdomainImportBoundary` 依赖守门测试。
- 验证：`go test ./server/flow/artifact/...` PASS（含原 SBOM 组件/SBOM 安全/评估测试经 facade）。
  `go list` 验证根 `artifact` 包 imports 中无 `flow/artifact/sbom`。
- 偏差：未把 `IndexArtifactSBOM`/`QuerySBOMComponents` 从旧 `artifact.Service` 接口删除（过渡期 facade 必须保留），
  未改 HTTP handler；属于计划的“子域实现切片”，不是最终接口收缩。下一步按计划处理 SBOM 规范化/SBOM 相关接口迁移。
