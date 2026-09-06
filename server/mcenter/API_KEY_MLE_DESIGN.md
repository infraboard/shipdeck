# API Key 应用层加密（Message-Level Encryption）设计

> 产品与安全契约正文。与 [AUTHZ_DESIGN.md](./AUTHZ_DESIGN.md)、[CREDENTIAL_SYNC_DESIGN.md](./CREDENTIAL_SYNC_DESIGN.md)、[flow/secret/DESIGN.md](../flow/secret/DESIGN.md) 交叉引用。  
> 目标页：`/project/{ns}/service-accounts/{sa}/api-keys`。

## 0. 一句话结论

在 **TLS 仍为必选底座** 的前提下，为 Service Account 的 **API Key 绑定一对客户端非对称密钥**：服务端只存公钥，用 **JWE 混合信封**（RSA-OAEP-256 包 CEK + AES-256-GCM 加密明文）把敏感字段密封后下发；客户端用本地私钥解密。这是金融/支付 API 广泛采用的 **Message-Level Encryption（MLE）**，用来在 **没有完整 mTLS 公共设施** 时，补一层「响应体可被中间人/网关/日志看到也不泄露明文」的防护。

**本方案不替代**：TLS、鉴权（Bearer API Key）、scopes、Secret AccessPolicy、at-rest 加密。

---

## 1. 行业需求与常见解法

### 1.1 为什么会有这类需求

| 场景 | 痛点 |
|------|------|
| TLS 在网关/Ingress/Sidecar 终止 | 后端到网关、或日志采集链路仍能看到明文 JSON |
| 合规要求「敏感字段端到端机密性」 | PCI / 金融监管常要求 payload 级加密，而不仅是 channel 加密 |
| mTLS 成本高 | 证书签发、轮换、吊销、设备绑定、中间件改造、排障成本远高于「注册一把公钥」 |
| 多跳中介（代理、BFF、审计探针） | 通道加密在每一跳被解开；应用层密文可跨跳保持 |

**结论**：行业并不用「纯 RSA 加密整包」或「把 API Key 字符串当对称密钥」；主流是 **TLS + 可选 MLE**，MLE 用 **混合加密 + 标准 JWE**。

### 1.2 行业对照

| 方案 | 代表 | 密钥模型 | 与本需求关系 |
|------|------|----------|--------------|
| **Message-Level Encryption (JWE)** | Visa MLE、Wise JWE、Method MLE、荷兰 ADR Encryption Module | 客户端上传公钥（响应加密）；服务端公钥加密请求（可选双向） | **首选对齐** |
| **字段级 / 信封加密** | AWS KMS envelope、Vault Transit、各类 FLE | DEK 加密数据，KEK 包装 DEK | 密码学形态一致；KEK 换成「挂在 API Key 上的客户端公钥」 |
| **mTLS** | 银行 Open Banking、内部 mesh | 双向证书认证 + 通道加密 | 认证+加密一体，但运维重；本方案刻意降级为「仅加密下发」 |
| **JWT/JWS 签名** | 多数 API | 防篡改、不防窃听 | 可与 JWE 组合；**P8 已做可选** `Accept-Signed: jws`（平台签 JWE） |
| **把 Bearer Token 当加密密钥** | 反模式 | Token 哈希存储后服务端无法加密；Token 泄露=加密全破 | **禁止** |

Visa / Wise 的关键点与本产品高度同构：

1. **鉴权凭证** 与 **加密密钥对** 分离（Key-ID / kid 关联）。
2. **响应加密**：服务端用 **客户端公钥** 加密；客户端私钥解密。
3. **请求加密**（可选）：客户端用 **服务端公钥** 加密；本期可不做。
4. 算法固定为 **RSA-OAEP-256 + A256GCM**（JWE Compact）。

---

## 2. 威胁模型（做什么 / 不做什么）

### 2.1 假设

- 客户端与服务端之间已有 **HTTPS（单向 TLS）**。
- 调用方持有合法 **API Key Bearer**，并通过 scopes / OpenAPI 鉴权。
- 攻击者可能：读取网关访问日志、抓 TLS 终止后的明文 HTTP、读错误的 debug dump、入侵只读到 DB 的旁路（但拿不到客户端私钥）。

### 2.2 防护目标

| 目标 | 是否覆盖 |
|------|----------|
| 响应中的敏感字段在 TLS 终止后仍为密文 | ✅ |
| 服务端/日志/代理无法还原敏感明文 | ✅（无私钥） |
| 未注册公钥的 Key 不能要求密封下发（或降级明文并告警） | ✅ |
| 替代客户端身份认证 | ❌ 仍靠 Bearer + scopes |
| 防重放 | ❌ 需另做 nonce/TTL（可选增强） |
| 防服务端被完全攻破后伪造密封包 | ❌ | 持有平台私钥即可签；完整性靠 TLS + 可选 JWS 防链路篡改 |
| 防网关/日志链路篡改密封包 | ✅（可选） | `Accept-Signed: jws` → 平台 RS256 签 JWE，客户端先验真 |
| 替代 at-rest Secret 加密 / AccessPolicy | ❌ |

### 2.3 与 mTLS 的定位

```text
                成本 ↑
mTLS ─────────── 认证 + 通道加密，证书体系完整
   │
MLE (本方案) ─── 仅「敏感下发」机密性，公钥注册即可
   │
TLS only ─────── 基线，必须保留
成本 ↓
```

**产品话术**：应用层加密是 **「轻量端到端密封」**，不是「穷人版 mTLS」。将来若建设证书基础设施，可叠加 mTLS，MLE 仍可保留给「跨多跳仍要保密」的字段。

---

## 3. 核心模型：绑定在 API Key 上的加密身份

### 3.1 三件套分离

| 物件 | 存哪 | 谁持有 | 用途 |
|------|------|--------|------|
| **Bearer Access Token** | `tokens.access_token_hash`（仅哈希） | 客户端 | 鉴权 |
| **Encryption Public Key (JWK)** | `tokens.extras` / 独立表 | 服务端 | 密封下发 |
| **Encryption Private Key** | **永不入库** | 仅客户端 | 解密 |

**禁止**：用 Bearer 明文派生对称密钥；服务端无法在「只存哈希」的前提下做对称加密，且 Token 轮换会破坏解密能力语义混乱。

### 3.2 数据模型扩展

挂在现有 `tokens`（`extras.kind=api_token`）上，避免再造一套身份：

```text
extras / 或 token_encryption_keys 表：
  enc_enabled: bool
  enc_kid: string              # 如 ek_<token_id>_<version>
  enc_alg: RSA-OAEP-256
  enc_enc: A256GCM
  enc_public_jwk: JSON         # 仅公钥；禁止私钥字段
  enc_fingerprint: string      # SHA-256(SPKI) 短展示
  enc_registered_at
  enc_rotated_at
  enc_status: none|active|pending_grace|revoked
  enc_prev_public_jwk?         # 可选：轮换宽限期内双钥可解（服务端选新钥加密）
```

Runtime Token（短时）**默认不支持**注册加密钥（生命周期太短、同步 Secret 已禁止）；若 Job 调试需要密封下发，走「关联长期 API Key 的 enc_kid」或独立一次性 ephemeral JWK（二期）。

### 3.3 生命周期

| 动作 | 行为 |
|------|------|
| 创建 API Key | 可选「启用应用层加密」→ 浏览器/CLI **本地生成** RSA-2048/3072（或 P-256 二期）→ **仅公钥**上传；私钥 PEM/JWK **一次下载**，文案对齐「与 access_token 同等敏感」 |
| 仅上传公钥 | 允许客户用 openssl/cfssl 自管密钥，提交 JWK + 校验算法 |
| 轮换加密钥 | 新公钥生效；旧公钥宽限 Δt（建议 24h，与 Token rotate grace 对齐）内服务端仍可用旧 kid 加密（若客户端声明 Accept kid）；默认用最新 kid |
| 轮换 Bearer | **不强制**轮换加密钥；两者独立；UI 提示「鉴权轮换 ≠ 加密钥轮换」 |
| 吊销 API Key | enc 状态 → revoked；拒绝再用该 kid 密封；历史密文无法服务端「代解密」 |
| 禁用 SA | 其下全部 Key + enc 失效 |

### 3.4 密钥生成责任（推荐默认）

**默认：客户端本地生成，服务端永不接触私钥。**

| 模式 | 说明 | 推荐 |
|------|------|------|
| A. 控制台 WebCrypto 生成 | 创建 Key 时前端生成，下载私钥，上传公钥 | 控制台用户 ✅ |
| B. CLI `devops key enc init` | 本地生成并 `PUT .../encryption_key` | CI/Agent ✅ |
| C. 服务端生成并下发私钥 | 实现简单但 **破坏威胁模型**（服务端曾见私钥） | ❌ 禁止 |

---

## 4. 密码学与报文协议

### 4.1 算法锁定（不可协商杂项）

| 项 | 值 | 说明 |
|----|-----|------|
| Key management | `RSA-OAEP-256` | 禁 `RSA1_5`（padding oracle） |
| Content encryption | `A256GCM` | AEAD，防篡改 |
| 序列化 | JWE Compact Serialization | 单字符串，易放 JSON 字段 |
| RSA 模长 | ≥ 2048（推荐 3072） | 与 Visa 等一致 |
| 曲线（二期） | `ECDH-ES+A256KW` + `A256GCM` | 性能更好；一期先 RSA 降低客户端兼容成本 |

**禁止**直接用 RSA 加密大包敏感 JSON（慢、易踩填充坑）；必须走 **信封**：随机 CEK → AES-GCM(payload) → RSA-OAEP(CEK)。

### 4.2 密封粒度：字段级优先

整包加密会破坏可观测性（无法按 status/name 排障）。本产品敏感下发以 **字段级 sealed envelope** 为主：

```json
{
  "id": "sec_123",
  "name": "db_password",
  "security_level": "l3",
  "value": null,
  "value_sealed": {
    "kid": "ek_42_v3",
    "jwe": "eyJhbGciOiJSU0EtT0FFUC0yNTYiLCJlbmMiOiJBMjU2R0NNIn0...."
  },
  "seal": {
    "alg": "RSA-OAEP-256",
    "enc": "A256GCM"
  }
}
```

明文兼容策略：

| 客户端声明 | 服务端行为 |
|------------|------------|
| 无加密头 + Key 未启用 enc | 现有行为（明文，受 TLS + 权限约束） |
| `Accept-Sealed: jwe` + Key 已注册公钥 | 敏感字段只出 `*_sealed`，`value` 为 null |
| `Accept-Sealed: jwe` + Key **未**注册公钥 | **409** `encryption_key_required`（或 400），不回退明文（防误配泄密） |
| Key 启用了「强制密封」策略 | 任何未声明密封的敏感读接口 **403** `sealed_required` |

### 4.3 HTTP 约定

```http
Authorization: Bearer <api_key>
Accept-Sealed: jwe
X-DevOps-Enc-Kid: ek_42_v3          # 可选；默认用 Key 当前 active kid
```

响应头（便于网关识别勿记录 body）：

```http
Content-Sealed: jwe
X-DevOps-Enc-Kid: ek_42_v3
Cache-Control: no-store
```

错误码（catalog 维护，前端不写死文案键值）：

| code | 含义 |
|------|------|
| `encryption_key_required` | 要求密封但未注册公钥 |
| `encryption_kid_unknown` | kid 无效或已吊销 |
| `encryption_kid_stale` | 超出宽限 |
| `sealed_required` | 该 Key 策略强制密封 |
| `seal_failed` | 服务端密封失败（不回落明文） |

### 4.4 JWE Protected Header

```json
{
  "alg": "RSA-OAEP-256",
  "enc": "A256GCM",
  "typ": "JWE",
  "cty": "application/json",
  "kid": "ek_42_v3",
  "iat": 1735689600,
  "token_id": "42"
}
```

`iat` + 可选短 TTL（如 5m）可在客户端拒绝过期信封（防日志重放读密文后再解密的窗口）；**不是**强防重放，只是降低「密文被归档后长期可解」的风险面。

明文 CEK 保护的内容建议为 JSON：`{"v":1,"type":"secret_value","data":"..."}`，便于多类型复用。

---

## 5. 产品内落地场景（价值序，已拍板）

### 首接（P0）— Secret 敏感读 OpenAPI

**选定**：`flow/secret` 中实际向调用方回显明文 `value` 的读路径（Describe/Reveal/Export 以代码为准），对 API Key 调用启用字段级密封。

不选 mdeploy 导出做首接：敏感面更窄、与凭证中心叙事弱，等 `SealIfRequested` 稳定后再复用即可。

```text
Client(Bearer+私钥) → API(鉴权+scopes+AccessPolicy) → 业务取明文
                         ↓
              Seal(public_jwk) → value_sealed
                         ↓
              Client Unseal(private_key)
```

### 随后（P2）— Agent / Job「密封投递」

- 控制面把 `value_sealed` 写入任务参数；
- Agent 本地配置与某 API Key 对应的私钥；
- Agent 解密后再注入进程环境。

与 [CREDENTIAL_SYNC_DESIGN.md](./CREDENTIAL_SYNC_DESIGN.md) 关系：**Secret 仍是注入副本**；密封是 **传输形态**，不改变 tokens 为鉴权真源。

### 随后（P5）— 双向 MLE（请求加密）✅

客户端用 **平台公钥**（`GET /secret/platform_encryption`）密封上传 `secret_value_sealed`；服务端持有平台私钥解开后走既有 at-rest `EncryptString`。与「API Key 客户端公钥」（响应加密）正交。Create/Update Secret 已 OpenAPI。

### 明确不在范围

- 用 MLE 保护「创建 API Key 时的 access_token 一次回显」→ 仍用一次性 Modal + ack（鸡生蛋）。
- 浏览器 Session 日常 UI 读 Secret → 权限 + 脱敏；MLE 面向 **机器客户端**。
- Namespace 默认强制全员密封 → 仅 Key 级 `force_sealed_sensitive`。
---

## 6. API 设计（挂在现有 Service Account API Key 下）

权限：沿用 `mcenter.service_account:manage`（注册/轮换公钥）；密封下发走各业务自己的 `RequiredPerm` + OpenAPI。

```text
GET    /namespace/{id}/service_accounts/{sa}/api_keys/{key_id}/encryption
PUT    /namespace/{id}/service_accounts/{sa}/api_keys/{key_id}/encryption
       body: { public_jwk, replace?: bool, ack_private_key_offline: true }
DELETE /namespace/{id}/service_accounts/{sa}/api_keys/{key_id}/encryption
POST   /namespace/{id}/service_accounts/{sa}/api_keys/{key_id}/encryption:rotate
POST   /namespace/{id}/service_accounts/{sa}/api_keys/{key_id}/encryption:test
       body: { plaintext: "ping" } → { jwe }   # 仅 echo，便于联调；限流
```

`APIKeyView` 增量：

```text
encryption: {
  enabled, kid, alg, enc, fingerprint, registered_at, status, forced_seal
}
```

创建 Key 请求增量：

```text
enable_encryption: bool           # 默认 false
encryption_public_jwk?: object    # 若已有公钥可一并提交
force_sealed_sensitive: bool      # 默认 false；true 则该 Key 读敏感必须 Accept-Sealed
```

控制台若选择「本地生成」，创建流程拆成：

1. `CreateAPIKey`（可先 `enable_encryption=false`）
2. 前端 WebCrypto 生成密钥对 → 下载私钥
3. `PUT .../encryption` 上传公钥并 `enable`

或单页向导原子完成（失败则 Key 已建、enc 未激活，可重试上传）。

---

## 7. 服务端实现要点

### 7.1 模块边界

```text
mcenter/token/encryption/     # JWK 校验、kid、状态机、Seal(plaintext, jwk) → jwe
flow/secret / mdeploy / ...   # 业务在「即将写响应敏感字段」处调用 SealIfRequested(ctx)
token/middleware              # 解析 Accept-Sealed、把 enc profile 注入 context
```

`SealIfRequested` 伪逻辑：

```text
if !WantsSealed(ctx) { return plaintext_field }
profile := EncryptionProfileFromToken(ctx)
if profile == nil { return ErrEncryptionKeyRequired }
jwe := Seal(payload, profile.PublicJWK, profile.Kid)
return sealed_field; clear plaintext
```

**失败不得降级明文。**

### 7.2 性能

- RSA-OAEP 仅包装 32 字节 CEK；大字段走 AES-GCM，可接受。
- 公钥可缓存在进程内（kid → JWK），吊销/轮换发事件失效。
- 不在热鉴权路径做密封；只在敏感读 handler。

### 7.3 审计

记录：`token_id / kid / route / sealed_bytes / success`；**禁止**记录 JWE 全文与任何明文。可并入 [CREDENTIAL_USAGE_DESIGN.md](./CREDENTIAL_USAGE_DESIGN.md) 的 recent 摘要字段 `sealed=true`。

### 7.4 Catalog

`GET /service_account/catalog`（或既有 namespace catalog）增加：

- `encryption_algs`、`encryption_encs`
- 错误码与强制密封策略文案
- 前端 OPTIONS **禁止**本地硬编码（见 backend-catalog skill）

---

## 8. 控制台 UX（api-keys 列表 / 详情）

对齐现有 Hero + 卡片列表规约。

### 列表

- 列或徽章：`加密: 未配置 | 已启用 | 强制密封`
- 筛选：已启用应用层加密

### 详情 / 向导

1. 区块 **应用层加密（MLE）**
2. 说明：私钥仅客户端保存；用于服务端下发敏感字段密封；**不能替代 mTLS 客户端认证**
3. 操作：生成并下载私钥、上传公钥、轮换、关闭、复制联调 curl
4. `encryption:test` 结果展示「解密后应等于 ping」的客户端步骤（文档链接）
5. disabled 按钮必须带原因（未 ack、算法不支持、Key 已吊销等）

### 创建页

- 开关默认关；打开后强制 ack：「私钥丢失不可找回；服务端不托管私钥」
- 与「同步为交付/运维密钥」并列，互不替代

---

## 9. 客户端约定

### 9.1 配置示例

```yaml
# devops-agent.yaml / ci env
api_url: https://devops.example.com
api_key: "****"                    # Bearer，鉴权
encryption:
  kid: ek_42_v3
  private_key_file: /etc/devops/ek_42_v3.pem
```

### 9.2 最小解密伪代码

```text
jwe = response.value_sealed.jwe
plaintext = JWE_Decrypt(jwe, load_private_key(private_key_file))
assert header.kid == configured.kid
obj = JSON_parse(plaintext)
use obj.data
```

提供官方：`Go` helper（Agent 同仓库）、文档级 `openssl`/`jose` CLI 示例；前端不内置长期私钥存储。

---

## 10. 价值优先交付（已拍板）

原则：**先打通「机器客户端读敏感 Secret 可密封」闭环**，再铺 Agent；不做横切片空转（只有注册公钥、没有业务密封 = 低价值）。

| 优先级 | 切片 | 范围 | 出口标准 | 为何优先 |
|--------|------|------|----------|----------|
| **P0** | 基础能力 | extras 模型 + PUT/GET/DELETE/rotate encryption + catalog + `token/encryption` Seal + `:test` | 可注册公钥；test 返回可解密 JWE | ✅ 已实现 |
| **P0** | 首个业务 | **Secret 明文回显类 OpenAPI**（`POST /secret/{id}/resolve`）接 `SealIfRequested` | `Accept-Sealed: jwe` 时 `secret_value` 空且仅有 `value_sealed`；未注册公钥 → 错误不降级 | ✅ 已实现 |
| **P0** | 控制台最小闭环 | API Key **详情页** MLE 区块：生成/上传公钥、下载私钥 ack、fingerprint、联调 curl、`:test` | 用户在 `/api-keys/:id` 可完成配置无需敲 API | ✅ 已实现 |
| **P1** | 产品化 | 列表徽章 / 筛选、`force_sealed_sensitive`、创建向导开关 | 列表可扫治理；强制密封 Key 拒绝非密封读 | ✅ 已实现 |
| **P2** | Agent 密封投递 | Agent 配私钥；任务参数/拉取结果走 `*_sealed` | 无 mTLS 下 Job 可解密封注入 | ✅ 已实现：`metadata.enc_api_key_id` 绑定 + WS/总线密封 + Agent `enc_private_key_file` |
| **P3** | 治理增强（价值优先子集） | API Key 列表加密筛选；Agent 注册上报 `x-agent-enc-ready`/`enc_kid` + 调度 fail-fast；Namespace **可选** `extras.force_sealed_sensitive`（默认关） | 列表可滤；绑定加密但未就绪的 Agent 拒绝密封调度；空间可一键强制敏感读密封 | ✅ 已实现 |
| **P4** | 残余洞 + 客户端 helper | API Key/Runtime 禁止 `preview-effective?mask_secret=false`；`encryption.UnsealString` / `LoadRSAPrivateKeyFile` | 机器调用方无法绕过 Secret resolve 拉明文生效配置；脚本可直接 Unseal | ✅ 已实现 |
| **P5** | 请求加密 MLE（最小闭环） | 平台 RSA 钥 + `GET /secret/platform_encryption`；Create/Update 接受 `secret_value_sealed`；Create/Update OpenAPI | 机器客户端可密封上传 Secret；与响应加密 API Key 公钥正交 | ✅ 已实现 |
| **P6** | 请求加密产品化 | `SealWithPublicJWK`；控制台提示；flow API `GetPlatformEncryption` | 脚本与控制台可发现双向 MLE 用法 | ✅ 已实现 |
| **P7** | 多字段 sealed preview | `preview-effective?mask_secret=false` + `Accept-Sealed: jwe` → `env_sealed` / `files_content_sealed` | API Key 可取生效配置密文，禁止明文 | ✅ 已实现 |
| **P8** | 可选 JWS 完整性 | `Accept-Signed: jws` → `value_jws`（平台 RS256 签 JWE）；`VerifyJWSWithPublicJWK` | 客户端可先验真再 Unseal；不替代 TLS | ✅ 已实现 |
| **P9** | 可选 ECDH-ES | API Key 公钥可为 EC P-256；`ECDH-ES+A256KW`+`A256GCM`；与 RSA 按密钥类型自动选择 | 性能敏感客户端可选用曲线；默认仍 RSA | ✅ 已实现 |
| **P10** | 控制台 EC 选项 | 详情/创建页可选 RSA 或 ECDH P-256；`mleCrypto.generateMleKeyPair(alg)` | 控制台即可配 ECDH，无需手搓 JWK | ✅ 已实现 |
| **延后** | 产品策略 | Namespace **默认开**强制密封 | 会打断存量 CI；保持 opt-in | 明确不默认开启 |

**明确不做（本期）**：为挂 MLE 而新造 mdeploy kubeconfig/registry「导出 API」（Secret resolve 已是密封取密真源）；Namespace 级**默认开启**强制密封（仅提供 opt-in）；服务端代持私钥。

---

## 11. 安全清单（实现时自检）

- [x] 服务端任何路径不落盘、不入日志私钥
- [x] JWK 上传校验：kty/alg/use=`enc`、拒私钥字段、拒弱模长（`ValidateAndNormalizePublicJWK`）
- [x] 禁 RSA1_5；算法白名单（仅 `RSA-OAEP-256` + `A256GCM`）
- [x] 密封失败不回落明文（`SealIfRequested` / `DecideSeal`）
- [x] `force_sealed` Key 拒绝非密封敏感读（含单测）
- [x] 吊销 Key / 删加密配置后 kid 不可用（`status=revoked` / enabled=false）
- [x] 与 Bearer 轮换解耦；文档写清
- [x] 前端生成密钥用 WebCrypto；下载文件 + 一次性 ack
- [x] 不把私钥同步进 `mflow_secrets`（控制台仅本地下载）
- [x] API Key OpenAPI 残余洞：`preview-effective` 禁止明文 `mask_secret=false`；允许 `Accept-Sealed: jwe` 字段密封

---

## 11.1 客户端 Unseal（响应加密 / Go）

```go
import "devops/server/mcenter/token/encryption"

priv, err := encryption.LoadRSAPrivateKeyFile("/path/to/ek_private.pem")
plain, err := encryption.UnsealString(resp.ValueSealed.JWE, priv)
```

Agent 侧已复用同一 helper（`enc_private_key_file`）。

## 11.2 客户端 Seal（请求加密 / Go）

```go
view, _ := // GET /api/devops-server/v1/secret/platform_encryption
sealed, _, err := encryption.SealWithPublicJWK(secretPlain, "secret_value", view.PublicJWK)
// POST /secret  body: { ..., "secret_value_sealed": { "kid": sealed.Kid, "jwe": sealed.JWE } }
```

平台私钥由服务端持有（`[mle_platform]` / `data/mle_platform_private.pem`），与 API Key 响应加密公钥正交。

## 11.3 可选 JWS 完整性（响应加密）

```http
Accept-Sealed: jwe
Accept-Signed: jws
```

响应含 `value_sealed.jwe` 与 `value_jws`。客户端：

```go
view, _ := // GET /secret/platform_encryption
payload, err := encryption.VerifyJWSWithPublicJWK(resp.ValueJWS, view.PublicJWK) // == jwe bytes
plain, err := encryption.UnsealString(string(payload), clientPriv)
```

防网关/日志链路篡改密封包；**不**防服务端被完全攻破后伪造（持有平台私钥即可签）。

---

## 12. 决策摘要（已拍板）

| 决策 | 选择 | 理由 |
|------|------|------|
| 标准 | JWE Compact + **RSA-OAEP-256** + **A256GCM** | 对齐 Visa/Wise MLE；Go/`jose` 成熟；脚本党可用 openssl+jose CLI |
| 曲线算法 | **可选 ECDH-ES+A256KW（P-256）**；默认 RSA | 按注册公钥类型自动选择；平台请求加密/JWS 仍用 RSA |
| 绑定对象 | **API Key**（非 SA 一把钥） | 轮换/吊销/scopes 粒度细 |
| 公钥共享 | **禁止**跨 Key 共用同一 kid；kid 绑定 `token_id` | 吊销语义清晰，避免误留后门 |
| 粒度 | 字段级 `value_sealed` | 可观测与安全平衡 |
| 私钥托管 | 客户端本地生成；**禁止**服务端下发私钥 | 威胁模型成立的前提 |
| 鉴权关系 | Bearer 与加密钥**独立**轮换 | 兼容现有 hash-only Token |
| 与 mTLS | 互补，不替代 | 匹配现状 |
| 默认开关 | `enable_encryption=false` | 不破坏现有 CI |
| 强制密封 | Key 级 `force_sealed_sensitive` + Namespace **可选** `extras.force_sealed_sensitive`（默认关） | 行业 MLE 按调用方选择；空间级仅 opt-in，避免默认打断存量 CI |
| 首接业务 | **Secret 敏感读**（非 mdeploy） | 敏感下发主路径；与 CREDENTIAL_SYNC / secret 域一致 |
| 控制台 | 详情 P0，列表徽章 P1 | 先能配通，再治理可视化 |

---

## 13. 评审结论

开放问题已按「行业 MLE 惯例 + 当前凭证/Secret 架构价值」关闭，见 §10 / §12。

**价值优先交付（P0–P10）已完成**：含双向 MLE、密封预览、JWS、ECDH-ES 与控制台算法选择。

**明确不默认开启**：Namespace 级强制密封（仅 Key / 空间 opt-in）。

---

## 14. 联调速查

前缀：`/api/devops-server/v1`。鉴权：`Authorization: Bearer <api_key>`（须含 `flow.secret:manage` 等对应 scope）。

### 14.0 控制台文档入口

前端静态页（多语言示例）：开发环境打开

`http://localhost:5173/docs/api-key-mle.html`

（API Key 详情 MLE 区块「使用指南」同链。）设计契约与速查见本文 §10–§14。

1. 打开项目 → 服务账号 → API Key 详情 → **应用层加密**
2. 选算法（RSA 默认 / ECDH P-256）→ 勾选私钥 ack → **生成并启用**（自动下载 PEM）
3. 可选勾选 **强制密封**；空间级强制在项目「凭证」Tab（默认关）

### 14.2 响应加密：密封取密

```http
POST /secret/{id}/resolve
Accept-Sealed: jwe
Accept-Signed: jws
Content-Type: application/json

{}
```

- `secret_value` 为空；读 `value_sealed.jwe`
- 若带 `Accept-Signed: jws`，先验 `value_jws`（平台公钥见 14.3）再 Unseal

```go
priv, _ := encryption.LoadPrivateKeyFile("/path/ek_private.pem")
plain, err := encryption.UnsealString(resp.ValueSealed.JWE, priv)
```

### 14.3 请求加密：密封上传

```http
GET /secret/platform_encryption
```

```go
view, _ := // platform_encryption
sealed, _, _ := encryption.SealWithPublicJWK(plain, "secret_value", view.PublicJWK)
// POST /secret  body 带 secret_value_sealed: { kid, jwe }，勿同时传 secret_value
```

### 14.4 Agent 密封投递

1. Agent 绑定 `metadata.enc_api_key_id` = 加密 API Key Id
2. Agent 配置 `enc_private_key_file`（及可选 `enc_kid`）后重连（上报 `x-agent-enc-ready`）
3. 调度时敏感入参走 `InputParamsSealed`；未就绪则 fail-fast

### 14.5 生效配置多字段密封

```http
GET /deploy_config/preview-effective?deploy_unit_id=...&mask_secret=false
Accept-Sealed: jwe
```

敏感字段在 `env_sealed` / `files_content_sealed`；无 Accept-Sealed 时 API Key 禁止明文解开。

### 14.6 ECDH 注意

- 控制台选 **ECDH-ES P-256** 时，Agent/脚本必须用 **同一 EC 私钥** PEM
- 平台请求加密与 `value_jws` 验签仍用 **RSA 平台钥**（`GET /secret/platform_encryption`）
