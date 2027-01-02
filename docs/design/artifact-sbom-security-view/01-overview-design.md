# 制品 SBOM 安全视图：概要设计

日期：2027-01-02。范围：基于现有 `mflow_artifact_sbom_components` 做第一条可用切片，不接外部漏洞平台。

## 目标

- 制品详情已有「SBOM 组件」tab；升级为「SBOM 与安全结论」：列出组件（name/version/type/purl/supplier/hash），并给出组件级安全结论。
- 结论来自已有数据，不新增扫描器/漏洞库/事件回调：
  - 组件安全结论由**最新成功的 SCA / image_scan finding snapshot**按 package+installed_version 匹配；
  - 无任何已成功 snapshot → `unassessed`（未评估），不能用“无匹配”冒充安全；
  - 有 snapshot 但未匹配到该组件 → `no_known_finding`（当前扫描未发现）；
  - 匹配到 Critical/High → `vulnerable`；仅 Medium/Low/未知级别 → `attention`。
- SBOM 内容不可变绑定：
  - 继续保留底层 artifact digest + SBOM evidence digest；
  - `ReportEvidenceRequest` 增加可选 `sbom_sha256`，`SbomEvidence` 新增列；
  - 返回当前最新 SBOM evidence 的 `sbom_sha256` 与服务器生成的 `components_sha256`（规范化组件列表哈希）；
  - UI 显示 hash；缺失时显示「未绑定/未提供」并 warning，绝不假装已经防篡改。
- 设计保留但不实现：Dependency-Track URL / 外部项目 ID / 组件 ID / Webhook；只读本地事实即可部署。

## 非目标

- 不做外部平台接入、不保存漏洞事件状态机、不做自动重扫描、不做完整 SBOM 原文存储或校验下载；
- 不把 `no_known_finding` 叫作「安全」；
- 不改现有 `mflow_artifact_sbom_components` 表结构为外键/版本表；仍按 artifact 当前索引展示；
- 不为默认质量档位新增 SBOM 强制规则（用户另行决策）。

## 约束与不变量

- 只读查询，除已有索引的 upsert 外不写数据库；读取 snapshot 时不懒创建 snapshot（与 security-impact 查询一致）。
- `components_sha256` 是对当前展示组件列表的规范化内容摘要，不等于原始 SBOM 文件 hash；`sbom_sha256` 才代表上传方声明的原报告内容摘要。
- 只匹配最新的 SCA / image_scan snapshot；该结论是局部证据，warnings 中必须写明不能当作无漏洞证明。
