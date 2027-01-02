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
