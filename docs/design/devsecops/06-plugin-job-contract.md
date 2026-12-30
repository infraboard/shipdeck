# DevSecOps 外部能力接入：Job 插件契约（架构决策）

状态：ACCEPTED（用户 2026-12-31 明确要求）
决策：**外部能力优先用 Job 插件接入；ShipDeck 核心只保留契约、事实与决策，不把扫描器 / 策略语言 / 签名 / 身份提供方嵌入进程。**

## 为什么

- 扫描器、规则库、SBOM 解析、cosign、OPA/Kyverno 的版本节奏和 ShipDeck 不同；嵌入进程后升级、依赖冲突、资源占用和回滚都被核心发布绑定。
- 新增一种扫描器不应改 Go 枚举、表、summary、门禁 switch 然后再发一版核心。扩展性应来自契约，不来自核心分支增长。
- 插件在独立 Job 中运行，可以单独设置镜像、资源、超时、网络、重试和隔离等级。
- ShipDeck 的差异在领域数据：制品 / digest / 服务 / 环境 / baseline / waiver / 审批 / 审计。这些仍是核心资产。

## 分层

### ShipDeck 核心（长期进程）

- 身份、权限、执行审批、审计；
- Artifact / Evidence 账本、Finding / baseline / waiver、证据引用；
- 质量门禁与 gate 决策（确定性、可复算）；
- 插件 manifest、运行记录、证据 schema 注册；
- UI、合规证据包、策略/决策查询。

### Job 插件（独立容器 / Job）

- 真实扫描器、SBOM 生成与解析、IaC plan 扫描、DAST；
- provenance 生成、cosign 签名 / 验签、外部漏洞情报同步；
- Policy bundle 拉取与校验（policy evaluation 可以是独立评估服务，不在核心进程内嵌 SDK）；
- 只输出结果，**不直接写核心数据库**，不决定最终放行。

### 同步薄适配器（仅在请求关键路径）

- OIDC / 云 STS 换短期凭据、Secret 解析等必须同步、低延迟的能力；
- 用可替换接口或独立 credential broker，不塞进 artifact / 策略领域逻辑；
- 不自建身份提供方、不自己在核心进程里实现密码学验签。

## 插件契约（v1 草案）

**Manifest**（插件自身声明，随插件镜像 / JSON 发布）：

```json
{
  "name": "checkov-iac",
  "plugin_version": "1.0.0",
  "outputs": [{"kind": "iac_plan", "schema": "devsecops/iac_plan@v1"}],
  "metrics": ["critical", "high", "findings_count"],
  "inputs": ["digest", "repo_url", "commit", "config_ref"],
  "scopes": ["artifact.evidence:write", "artifact.report:upload"],
  "timeout_seconds": 600
}
```

**Job input**：`job_id`、制品 / 服务 / 环境上下文、digest、仓库 / 配置引用、本次 scoped token、幂等键。凭证由调度器注入，日志脱敏；不传长期 Secret。

**Job output**：

- 通过 `POST /artifact/evidence/{kind}` 上报摘要和 metrics；或上传通用插件结果 JSON；
- 原始报告传对象存储，只回 `raw_ref`；
- 返回 `plugin / plugin_version / schema / status / metrics / findings_ref / report_refs / idempotency_key`；
- 失败可重试，重试必须幂等；插件不可绕过核心授权或直接改其他领域的数据。

**核心校验**：只接受已注册 schema；metrics 与 schema 对齐；status 为 succeeded 才能作为成功证据；不信任插件给的"最终放行"字段。

## 通用证据的方向

- 共享契约用**通用 `PluginEvidence`**：`plugin / plugin_version / schema / status / summary / metrics(object) / findings_ref / report_refs / input_digest / idempotency_key`。
- 核心六项原生证据（unit / coverage / code_quality / sast / sca / image_scan）保持现有强类型；新增第三方工具**不再默认新增核心 `evidence kind`**。
- 门禁规则应对声明式 metrics 字段求阈值，而不是每接一个扫描器就加 Go switch 分支。
- 当前 P2b `iac_plan`、P3b `provenance` 等类型是过渡期类型；后续迁移到通用插件证据 schema，不继续扩张。
- 迁移完成前保留兼容读取；新插件默认走通用证据。

## 现有自研的去留

| 现有 | 处置 |
|------|------|
| `artifact/finding.go` 的 SAST/SCA/image 报告解析（按评测宽）、`sbom_component.go` 报告解析 | 长期迁到插件；核心只接受归一化 findings / components；过渡期保留 |
| `provenance` evidence / `signature` evidence 结构 | 保留核心证据模型；生成和验签由 cosign/in-toto Job 完成 |
| `PolicyBundle` / `PolicyDecision` / `expr` 引擎 | 契约和决策记录可保留；expr 冻结为内部小规则原型，不再扩成通用策略平台；正式策略引擎外置（OPA/Rego 服务） |
| 质量门禁、baseline、waiver、first_seen、gate snapshot、合规证据包 | 核心自研，保留 |
| OIDC / 云凭证 | 外部 IdP / STS + 薄适配器；不自建 |
| runner 隔离 | Kubernetes Job 或现有 CI runner 设施 + NetworkPolicy；核心下发 Job spec，不自研调度器 |

## 实施顺序（替代之前"把更多能力放核心"的路线）

1. 冻结新增核心 evidence kind 的趋势；补 `PluginManifest` / `PluginEvidence` 契约与 schema 注册。
2. 把一个已有解析器（优先 SBOM 或 SAST）迁成 Job 插件输出，验证通用证据通路；核心旧解析保留兼容。
3. 将 `expr` 策略原型外置到独立评估服务（OPA/Rego 为首选），核心只保存策略版本与决策日志。
4. provenance / signature / IaC / DAST / runner 都按 Job 插件接入；不再做进程内 SDK 集成。
5. 用真实 MySQL / MinIO / 浏览器做插件链路冒烟；通过后再更新整体 review。

## 非目标

- 不新造插件运行时；优先用现有 Kubernetes Job / Agent / 仓库插件镜像机制。
- 不让插件成为事实源；最终决策和审计只在 ShipDeck。
- 不为每个工具在核心增加一个 Go struct / 表 / switch 分支。
