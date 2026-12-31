# 本地默认决策记录（用户授权自主决定）

日期：2026-12-31
授权：用户确认「本地都是开发测试环境，可以自己决定跑哪个流程」。以下为本次本地实施的默认决策与验收边界。

| 事项 | 本地决定 | 当前证据 / 边界 |
|---|---|---|
| OPA 策略 | OPA/Rego 为策略评估器；默认 monitor；`SHIPDECK_OPA_MODE=enforce` 只在需要验证阻断时显式启用 | OPA 1.23.3、Rego test 3/3、stage gate monitor 决策落账；不把默认切 enforce |
| 首个 enforce 策略 | 以 OPA `shipdeck.gate.decision` 的 `quality_blocked == true -> deny`、`quality_result != pass -> warn` 作为本地样例；enforce 仅用于测试演练 | 已可用；未把样例策略宣称为生产最终策略 |
| 正式 IaC 流程 | 约定 `iac_plan_normalizer` -> `iac_apply_guard` -> 实际 Terraform/OpenTofu apply；guard 必须作为 apply 的前置依赖 | guard Job 与 precheck API 已实现并测试；正式 pipeline 模板接线仍是后续平台工作 |
| Runner | 本地用 Docker Desktop Kubernetes，单任务临时 Job，projected SA token audience=shipdeck 600s；无 hostPath/hostNetwork/特权 | Job + egress 模板已 schema dry-run；未用 kubectl apply；平台 API 自动创建和真实 NetworkPolicy 执行未验证 |
| OIDC | 本地不引入 Dex；Kubernetes ServiceAccount OIDC issuer -> Vault JWT；持久 workload binding -> ShipDeck 短期 Runtime Token | 真实 MySQL/API 验证成功；云 STS 与生产 IdP 不在本地验收 |
| Provenance | 本地固定 dev key 使用 Vault Transit ed25519；predicateType = SLSA provenance v1；不是 cosign keyless | 签名验签与 verifier Job 已冒烟；cosign keyless 留生产 |
| 对象存储 | 用 dev 的 Kubernetes MinIO `shipdeck-minio`（facility 29000 / bucket shipdeck-reports）；test 的旧 dev-minio 因 secret metadata 缺失暂不用 | 上传 -> evidence -> report -> SBOM 索引已实测；smoke 对象残留 1 个未单独清 |
| E2E | 本地默认验收使用 MySQL API / MinIO / OPA / Vault / K8s OIDC 真实冒烟；不做完整浏览器 UI + 发版单自动 E2E | 本地默认方案整体验收通过；浏览器 E2E 未做 |

## 验收结论

- 本地默认方案整体验收：**通过**（`server/scripts/devsecops-local-check.sh` 全绿，另完成真实 API/MySQL/MinIO/OPA/Vault 冒烟）。
- 生产强制项（enforce 默认、pipeline 强制依赖、runner 平台 API、cosign keyless、浏览器 E2E）为**后续生产 backlog**，本轮不宣称已完成。
- 本次本地决策与边界明确后，本轮「按本地能跑通方案实施与整体验收」的 milestone 可视为完成；生产启用仍需新决策。
