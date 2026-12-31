# 核心功能本地验证整体 Review

日期：2026-12-31
触发：用户询问「核心功能是否都本地验证通过了」。

## 结论

**不是「全部本地验证通过」。** 本地默认方案可以跑通，且全量自动化检查为绿；但核心功能中只有一部分完成了真实环境端到端验证，另一部分是单测 / SQLite / stub，有些还没有接成完整流程。

此前「本地默认方案验收通过」表示**已选的本地技术栈和演示链路可运行**，不等同于所有核心功能 E2E 通过。

## 重新执行的验证

`./server/scripts/devsecops-local-check.sh`（本轮重跑，exit 0）：

- `go test ./...`：PASS
- `go vet ./...`：PASS
- 6 个插件模块测试：PASS
- OPA Rego tests：PASS（3/3）
- Vault Transit provenance smoke：signed=true / verified=true / tampered=false
- web type-check / build-only：PASS

该脚本不覆盖真实 server/API/MySQL/MinIO/发版流程；那些依赖前面轮次的实机冒烟记录。

## 本地已有验证的方式（真机冒烟 / 自动化测试）

| 能力 | 证据 |
|---|---|
| PluginEvidence + manifest/schema/metrics 校验 | 真实 MySQL：注册 6 条 manifest；未知 metric / 类型错误 400；合法 SBOM plugin evidence 200 |
| SBOM 组件索引 | 真实 dev 环境 MinIO：upload-url -> PUT 200 -> evidence -> report presign GET 200 -> SBOM query 1 |
| 质量门禁例外 pending/approve | SQLite 单测（pending inactive、自批拒绝、批准生效、active_only）；MySQL 迁移后 active_only 列表 200；**未做双用户真实 API 审批 E2E** |
| OIDC -> Vault JWT | 真实 Kubernetes SA token：Vault 登录 200，lease 900s，允许路径 200，禁止路径 403 |
| OIDC -> ShipDeck Runtime Token | 真实 MySQL/API：持久 binding 创建后 exchange 200；用 token 调允许接口 200；越权 403；删除 binding 后 exchange 403 |
| OPA Rego 规则 | OPA 1.23.3；`opa test` 3/3；真实 OPA HTTP 决策 deny/allow 已验证 |
| OPA enforce 阶段门禁 | 真机 E2E：临时 test 环境发版单 + `SHIPDECK_OPA_MODE=enforce` + 临时将 test 环境 on_fail 切 block → BindArtifacts 返回 400 且含 `blocked by policy: quality gate blocked the stage binding`；DB 最新 `PolicyDecision(engine=opa, action=apprelease.stage.gate, result=deny, rule_id=gate.quality_blocked)`；随后还原 on_fail=warn、关闭临时发版单、删除临时制品 |
| Provenance 密码学验签 | 真实 Vault Transit Ed25519：签名、验签、篡改 false；verifier Job DRY_RUN 输出 verified=true |
| Finding Normalizer → snapshot → baseline | 真机 server + MySQL：`go run finding_normalizer`（dry_run=false）上报 plugin evidence → CreateFindingBaseline → snapshot succeeded、JSON_LENGTH(findings)=1 → baseline entries=1（HIGH，有 fingerprint）；随后 revoke baseline、删除临时制品清理完成 |
| Provenance verifier → gate | 真实 Vault 签名 + `provenance_verifier`（dry_run=false）上报 plugin evidence；临时仅含 provenance plugin rule 的 low 质量档位 → EvaluateQuality pass、blocked=false、plugin kind_result passed=true；随后恢复档位、删除临时制品 |
| Chrome 基础 UI | 真实 headless Chrome（独立 profile）UI 登录 → 制品列表（SBOM/插件契约入口）→ 点击进全局 SBOM 搜索（显示 openssl）→ 插件契约页（显示 sbom/provenance）→ OIDC workload 绑定页 → 制品详情直开 `?tab=sbom`。发现并修复深链未加载 SBOM 的 bug，修后显示 1/1 组件与 openssl |

## 仅部分验证 / 尚未 E2E

| 能力 | 已做 | 未做 |
|---|---|---|
| OPA stage gate | 已补真实 ApplicationRelease + OPA enforce E2E（见上） | 真正部署执行 / 生产策略 / 默认 enforce 未做 |
| Finding Normalizer / snapshot / baseline | 真机 `go run` 插件 → API → MySQL snapshot/baseline 已跑通（见上）；SQLite stale 防护测试 | 真实 Job 容器化运行、真实 gate 评估 E2E 未做 |
| IaC apply gate | precheck API + guard Job 单测；plan digest / blocked 判断代码 | 真正 pipeline 把 guard 作为 apply 强制前置；真实 Terraform/OpenTofu plan 扫描 E2E |
| Provenance 接入 | 已补真实 Vault 签名 → verifier POST evidence → gate eval E2E（见上）；临时规则 | 默认质量策略仍未要求 provenance；cosign keyless 未做 |
| Runner / egress | K8s Job + egress YAML schema dry-run | 平台 API 自动创建 Job；NetworkPolicy 真实执行；Job 容器 E2E |
| UI | 已补 Chrome 基础 UI 回归（5 个新页面 + 登录 + SBOM 深链；发现并修复 1 个深链加载 bug） | 旧页面全面浏览器回归、所有交互按钮 click-through 未做 |
| 合规证据包 / DAST 默认轨等早期 P1/P2/P3 | 阶段单测 / handler 测试 / 全量 build | 真实发版单 / 浏览器 E2E |
| 发版整体流程 / 发布审批 / 回滚 | 依赖已有代码与测试 | 这次 DevSecOps 新能力的真实完整发版 E2E |

## 明确未实现 / 不能声称

- cosign keyless、云 STS / 生产 IdP；
- 完整浏览器和 Job 容器 E2E；
- 插件 Job 导入平台 job catalog / 正式 pipeline template；
- OPA enforce 默认；
- 生产审计告警和密钥轮换。

## Overall review 结果

**Conditional / partial：本地可运行的默认栈通过；核心功能并非全部本地验证通过。**
以下是上一节「未做」项完成并留痕后，才可升级为 fully verified：真实发版 E2E、IaC pipeline 强制、runner 平台 API、finding / provenance 真实 Job 链路、浏览器 E2E。

---

## 补验结果（2026-12-31，后续三轮）

四项优先本地 E2E 已全部补齐：

1. **OPA enforce 阶段门禁**：真实 ApplicationRelease + `SHIPDECK_OPA_MODE=enforce`，`bind-artifacts` 400，message 含
   `blocked by policy: quality gate blocked the stage binding`；PolicyDecision engine=opa / action=apprelease.stage.gate / result=deny。
2. **Finding Normalizer**：真实 server/MySQL + `finding_normalizer`（dry_run=false）→ plugin evidence → CreateFindingBaseline
   → snapshot succeeded / findings=1 / baseline entries=1（HIGH + fingerprint）；revoke/delete 清理完成。
3. **Provenance evidence→gate**：真实 Vault Transit 签名 + `provenance_verifier` non-dry-run → verified plugin evidence；
   临时 low profile 只含 provenance rule → quality-eval pass / plugin passed=true。
4. **Chrome 浏览器基础 UI**：真实 headless Chrome 登录 + 制品列表 + SBOM 全局搜索 + 插件契约 + OIDC workload binding + 制品详情
   `?tab=sbom`；发现并修复深链加载 bug，修后显示 1/1 组件和 openssl。

更新后的结论：**四项优先补验均本地通过；其他 production backlog（IaC pipeline 强制、runner 平台 Job/NetworkPolicy、cosign keyless、云 STS、旧页面全量浏览器回归）仍未完成，不能宣称「全部核心功能本地验证通过」。**
