# Review

## 概要 / 详细设计

- 对齐用户要求：基于现有 `mflow_artifact_sbom_components`，在制品详情 tab 展示组件及安全结论；
  设计保留外部平台接入位，但不做 webhook；SBOM 内容 hash 与 digest 绑定。
- 关键口径：`no_known_finding` ≠ 安全，`unassessed` 不给“安全”结论；`sbom_sha256` 是原报告声明 hash，
  `components_sha256` 是平台当前组件索引 hash，两者不混称。
- 结论：设计通过，进入实施。
