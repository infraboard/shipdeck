# 凭证颁发与 Secret 联动设计

> 产品与安全契约正文。与 [AUTHZ_DESIGN.md](./AUTHZ_DESIGN.md) §7.4、[flow/secret/DESIGN.md](../flow/secret/DESIGN.md) 交叉引用。

## 1. 结论

**防泄露的主路径不是「颁发即 Secret」**，而是：

1. **鉴权真源**永远在 `tokens`：API Key / Runtime Token **只存哈希**，明文仅创建/轮换/签发时回显一次。
2. **注入副本**按需产生：用户显式确认后，把**同一份明文**写入 `mflow_secrets`（`secret_kind=token`），供 SecretRef 注入。
3. Secret **不是**鉴权真源；吊销/轮换以 Token 为准，再同步到关联 Secret。

| 凭证 | 存哪 | 何时用 | 能否注入 |
|------|------|--------|----------|
| **API Key** | `tokens` `kind=api_token` | 长期 CI / 外部系统调开放 API | **默认否**；经「同步交付/运维密钥」且 AccessPolicy 授权后可注入 |
| **Runtime Token** | `tokens` `kind=runtime_token` | 单次 Job/Pipeline，TTL≤60m | 可写入任务入参；**永不**同步为长期 Secret |
| **Secret `kind=token`** | `mflow_secrets` | SecretRef 注入 | 是（受 domain + AccessPolicy） |

```text
CreateOrRotate → 明文一次回显
       ├─→ tokens（哈希）→ OpenAPI 中间件
       ├─→ opt-in delivery → mflow_secrets(domain=delivery)
       └─→ opt-in ops      → mflow_secrets(domain=ops)
```

## 2. 可选同步契约

| 动作 | 行为 |
|------|------|
| **创建 API Key** | `sync_to_secret` / `sync_to_ops_secret` 默认均关；各自须 ack；缺同空间 `flow.secret:manage` → **整单 403** |
| **轮换 API Key** | 已有 `linked_*_secret_id` → 更新对应 Secret 明文（升版本）；失败告警，Key 仍生效 |
| **吊销 API Key** | 关联交付/运维 Secret → `inactive`（不删行）；删 SA 吊销全部 Key 时同样联动 |
| **签发 Runtime Token** | **永不**同步为 Secret |

### 同步目标

| 开关 | domain | 命名 | 用途 |
|------|--------|------|------|
| `sync_to_secret` + `sync_ack` | `delivery` | `sa_{sa}_key_{key}` | Job / 流水线插件 |
| `sync_to_ops_secret` + `sync_ops_ack` | `ops` | `sa_{sa}_key_{key}_ops` | 部署配置 / 设施 / 模板 |

共用：`secret_kind=token`、`security_level=l3` + 空白名单、`owner_service_account_id` = 该 Key 所属 SA。  
metadata：`credential_kind=api_key`、`token_id`、`sa_id`、`scopes`、`synced_at`、`source=api_key_sync`、`sync_domain`。  
labels：`kind=token`、`source=api_key_sync`、`domain`。

两开关可同时开启（两份密文副本，一对多关联）。**默认同步仍关闭**，避免随手创建即进 Agent / 配置面。

### 关联

- Token Extras：`linked_secret_id/name`（交付）、`linked_ops_secret_id/name`（运维）
- Secret metadata：`token_id` / `sa_id` / `sync_domain` 反向指向
- 轮换不换 Secret id，只升 version

### API 字段

```text
CreateAPIKey
  + sync_to_secret: bool      # 默认 false
  + sync_ack: bool            # sync_to_secret 时必须 true
  + sync_to_ops_secret: bool  # 默认 false
  + sync_ops_ack: bool        # sync_to_ops_secret 时必须 true

Create / Rotate 响应
  access_token
  linked_secret_id / linked_secret_name
  linked_ops_secret_id / linked_ops_secret_name
  linked_secret_warning       # 任一同步失败时非空；Key 已生效
```

## 3. UX

- **创建页**：交付 / 运维两个独立开关 + 各自风险确认 + 名称预览
- **Key 列表 / 详情**：联动列展示交付与运维；轮换/吊销文案覆盖两者
- **Secret 详情**：来源条标注域（delivery→授权 Job；ops→授权设施/配置）
- **Job 调试**：临时调用用 Runtime；长期脚本用联动交付密钥 + 白名单

## 4. 安全与审计

| 规则 | 说明 |
|------|------|
| 明文边界 | 仅内存 + 一次 HTTP 响应；Event/日志脱敏 |
| 默认同步关 | 防「随手创建即进 Agent / 配置」 |
| L3 + 空 allowlist | 同步后必须显式授权目标资源 |
| Runtime 不同步 | 短时票不落长期 Secret |
| 吊销联动 inactive | 防吊销 Key 后 Secret 仍可注入旧明文 |
| Event | `api_key.synced_secret` / `api_key.sync_failed`（带 `sync_domain`） |

## 5. 明确不做

- 不以 Secret 替代 `tokens` 表
- 不同步 Runtime Token
- **不默认**同步到任一 domain（须显式开关）
- 不用 Secret 明文做平台 Bearer
- 不在无确认时自动把 Key 写入 Agent 环境变量

## 6. 验收

- 默认同步关：库内仅有 token 哈希，无新 Secret
- 仅开交付：`domain=delivery` + token + L3 + owner
- 仅开运维：`domain=ops` + 名称 `_ops` 后缀
- 双开：两行 Secret，extras 各有关联
- 轮换：Bearer 宽限期不变；两域 Secret 新版本可注入新明文
- 吊销：Bearer 立即失效；两域 Secret inactive
- Runtime Token 路径零 Secret 写入

## 7. 实现入口

| 层 | 位置 |
|----|------|
| 服务 | `serviceaccount/impl`（`CreateAPIKey` / `RotateAPIKey` / `RevokeAPIKey` + `sync_secret.go`） |
| 鉴权 | `namespace/api/service_account.go`（任一 sync 前校验 `flow.secret:manage`） |
| Token | `extras.linked_secret_*` / `linked_ops_secret_*` |
| 前端 | Form / List / Detail；`SecretDetailPage` 来源条 |
